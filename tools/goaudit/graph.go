// Whole-program typed call graph, multi-source BFS reachability, interprocedural capability
// propagation, and structural AST metrics — inspired by codegraph_go.go and upgraded with
// go/types resolution, interface implementation checks, and compiler-backed inspection.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"slices"
	"strings"
)

// callEdge is one directed call-graph edge from a caller body to a resolved callee body.
type callEdge struct {
	call      *ast.CallExpr
	from      fnBody
	to        fnBody
	inLoop    bool
	isGo      bool
	isDynamic bool
}

// callGraph holds resolved interprocedural structure, reachability, and transitive facts.
type callGraph struct {
	u         *unit
	resolved  *calls
	bodies    []fnBody
	bodySet   map[fnBody]bool
	out       map[fnBody][]callEdge
	in        map[fnBody][]callEdge
	fanIn     map[fnBody]int
	fanOut    map[fnBody]int
	goTargets map[*ast.GoStmt][]fnBody

	// Call-graph coverage ("graph-blindspots").
	resolvedCalls int
	dynamicCalls  int
	externalCalls int
	unresolved    int

	// Entrypoint, handler, and context-parameter classifications.
	isHandler   map[fnBody]bool
	isEntry     map[fnBody]bool
	hasCtxParam map[fnBody]bool

	// Multi-source BFS hop distances (-1 if absent / unreachable).
	handlerDist            map[fnBody]int
	entryDist              map[fnBody]int
	handlerUnrecoveredDist map[fnBody]int // reachable from a handler without crossing any recover()

	// Direct per-body capabilities.
	directIO          map[fnBody]bool
	directSQL         map[fnBody]bool
	directExit        map[fnBody]bool
	directSleep       map[fnBody]bool
	directDefaultHTTP map[fnBody]bool
	directEnvRead     map[fnBody]bool
	hasRecover        map[fnBody]bool
	directPanic       map[fnBody]bool
	directWGDone      map[fnBody]bool
	directRowsErr     map[fnBody]bool
	returnsError      map[fnBody]bool

	// Fixed-point transitive capabilities.
	doesIO        map[fnBody]bool
	doesSQL       map[fnBody]bool
	callsWGDone   map[fnBody]bool
	checksRowsErr map[fnBody]bool
	canPanic      map[fnBody]bool
	errChainDepth map[fnBody]int // longest error-returning callee chain (0 = leaf)
}

var (
	directIOCalls = []string{
		"os.Open", "os.OpenFile", "os.Create", "os.CreateTemp", "os.ReadFile", "os.WriteFile",
		"os.ReadDir", "os.Remove", "os.RemoveAll", "os.Rename", "os.Mkdir", "os.MkdirAll", "os.Stat",
		"net.Dial", "net.DialTimeout", "net.Listen", "net.Dialer.DialContext", "tls.Dial",
		"http.Get", "http.Post", "http.PostForm", "http.Head", "http.Client.Do", "http.Client.Get",
		"http.Client.Post", "http.DefaultClient.Do",
		"exec.Command", "exec.CommandContext", "exec.Cmd.Run", "exec.Cmd.Output", "exec.Cmd.CombinedOutput", "exec.Cmd.Start",
	}
	directSQLCalls = []string{
		"sql.DB.Query", "sql.DB.QueryContext", "sql.DB.QueryRow", "sql.DB.QueryRowContext",
		"sql.DB.Exec", "sql.DB.ExecContext", "sql.DB.Prepare", "sql.DB.PrepareContext",
		"sql.Tx.Query", "sql.Tx.QueryContext", "sql.Tx.QueryRow", "sql.Tx.QueryRowContext",
		"sql.Tx.Exec", "sql.Tx.ExecContext", "sql.Stmt.Query", "sql.Stmt.QueryContext",
		"sql.Stmt.Exec", "sql.Stmt.ExecContext", "sql.Conn.QueryContext", "sql.Conn.ExecContext",
		"rt.Query",
	}
	exitCalls = []string{
		"os.Exit", "log.Fatal", "log.Fatalf", "log.Fatalln",
		"log.Logger.Fatal", "log.Logger.Fatalf", "log.Logger.Fatalln",
		"log.Panic", "log.Panicf", "log.Panicln",
	}
	defaultHTTPClientCalls = []string{
		"http.Get", "http.Post", "http.PostForm", "http.Head", "http.DefaultClient.Do",
	}
	envReadCalls = []string{
		"os.Getenv", "os.LookupEnv", "os.Environ",
	}
)

// buildCallGraph constructs the resolved interprocedural graph and computes reachability
// and transitive summaries in a single linear pass plus small fixed-point iterations.
func (u *unit) buildCallGraph() *callGraph {
	res := u.follow()
	cg := &callGraph{
		u:                 u,
		resolved:          res,
		bodySet:           map[fnBody]bool{},
		out:               map[fnBody][]callEdge{},
		in:                map[fnBody][]callEdge{},
		fanIn:             map[fnBody]int{},
		fanOut:            map[fnBody]int{},
		goTargets:         map[*ast.GoStmt][]fnBody{},
		isHandler:         map[fnBody]bool{},
		isEntry:           map[fnBody]bool{},
		hasCtxParam:       map[fnBody]bool{},
		directIO:          map[fnBody]bool{},
		directSQL:         map[fnBody]bool{},
		directExit:        map[fnBody]bool{},
		directSleep:       map[fnBody]bool{},
		directDefaultHTTP: map[fnBody]bool{},
		directEnvRead:     map[fnBody]bool{},
		hasRecover:        map[fnBody]bool{},
		directPanic:       map[fnBody]bool{},
		directWGDone:      map[fnBody]bool{},
		directRowsErr:     map[fnBody]bool{},
		returnsError:      map[fnBody]bool{},
		doesIO:            map[fnBody]bool{},
		doesSQL:           map[fnBody]bool{},
		callsWGDone:       map[fnBody]bool{},
		checksRowsErr:     map[fnBody]bool{},
		canPanic:          map[fnBody]bool{},
		errChainDepth:     map[fnBody]int{},
	}

	// 1. Collect all function declarations and function literals with bodies.
	for _, file := range u.files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch f := n.(type) {
			case *ast.FuncDecl:
				if f.Body != nil {
					cg.registerBody(f, f.Name.Name, f.Type)
				}
			case *ast.FuncLit:
				if f.Body != nil {
					cg.registerBody(f, "", f.Type)
				}
			}
			return true
		})
	}

	// 2. Scan each body's direct calls, go statements, panics, recovers, and handler registrations.
	for _, b := range cg.bodies {
		cg.scanBody(b)
	}

	// 3. Multi-source BFS reachability from handlers and entrypoints.
	cg.handlerDist = cg.reachFrom(cg.isHandler, 8, nil)
	cg.entryDist = cg.reachFrom(cg.isEntry, 8, nil)
	cg.handlerUnrecoveredDist = cg.reachFrom(cg.isHandler, 8, cg.hasRecover)

	// 4. Transitive fixed-point propagation over resolved call edges.
	for _, b := range cg.bodies {
		cg.doesIO[b] = cg.directIO[b] || cg.directSQL[b]
		cg.doesSQL[b] = cg.directSQL[b]
		cg.callsWGDone[b] = cg.directWGDone[b]
		cg.checksRowsErr[b] = cg.directRowsErr[b]
		cg.canPanic[b] = cg.directPanic[b]
	}
	for changed := true; changed; {
		changed = false
		for _, b := range cg.bodies {
			for _, e := range cg.out[b] {
				if e.isGo {
					continue // goroutine runs asynchronously, not synchronously inside caller
				}
				if cg.doesIO[e.to] && !cg.doesIO[b] {
					cg.doesIO[b], changed = true, true
				}
				if cg.doesSQL[e.to] && !cg.doesSQL[b] {
					cg.doesSQL[b], changed = true, true
				}
				if cg.callsWGDone[e.to] && !cg.callsWGDone[b] {
					cg.callsWGDone[b], changed = true, true
				}
				if cg.checksRowsErr[e.to] && !cg.checksRowsErr[b] {
					cg.checksRowsErr[b], changed = true, true
				}
				if cg.canPanic[e.to] && !cg.hasRecover[b] && !cg.canPanic[b] {
					cg.canPanic[b], changed = true, true
				}
				if cg.returnsError[b] && cg.returnsError[e.to] && e.to != b {
					nextDepth := min(cg.errChainDepth[e.to]+1, 32)
					if nextDepth > cg.errChainDepth[b] {
						cg.errChainDepth[b], changed = nextDepth, true
					}
				}
			}
		}
	}

	return cg
}

func (cg *callGraph) registerBody(b fnBody, name string, ft *ast.FuncType) {
	cg.bodies = append(cg.bodies, b)
	cg.bodySet[b] = true
	if name == "main" || name == "init" {
		cg.isEntry[b] = true
	}
	if name == "ServeHTTP" && isHTTPHandlerType(cg.u, ft) {
		cg.isHandler[b] = true
		cg.isEntry[b] = true
	}
	if isHTTPHandlerType(cg.u, ft) {
		cg.isHandler[b] = true
		cg.isEntry[b] = true
	}
	if ft.Params != nil {
		for _, field := range ft.Params.List {
			if isContextType(cg.u.typeOf(field.Type)) {
				cg.hasCtxParam[b] = true
				break
			}
		}
	}
	if ft.Results != nil {
		for _, field := range ft.Results.List {
			if isError(cg.u.typeOf(field.Type)) {
				cg.returnsError[b] = true
				break
			}
		}
	}
}

func (cg *callGraph) scanBody(b fnBody) {
	var body *ast.BlockStmt
	switch x := b.(type) {
	case *ast.FuncDecl:
		body = x.Body
	case *ast.FuncLit:
		body = x.Body
	}
	if body == nil {
		return
	}
	u := cg.u
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if _, lit := n.(*ast.FuncLit); lit {
			return false // scanned under its own fnBody
		}
		switch x := n.(type) {
		case *ast.DeferStmt:
			// In Go, `recover()` only catches panics in the enclosing function when invoked
			// directly inside a deferred call (`defer func() { recover() }()` or `defer catch()`).
			if lit, isLit := ast.Unparen(x.Call.Fun).(*ast.FuncLit); isLit && lit.Body != nil {
				if contains(lit.Body, func(m ast.Node) bool {
					if _, nested := m.(*ast.FuncLit); nested {
						return false
					}
					c, ok := m.(*ast.CallExpr)
					return ok && u.named(c, "recover")
				}) {
					cg.hasRecover[b] = true
				}
			}
			return true
		case *ast.GoStmt:
			targets := cg.resolved.targets[x.Call]
			if len(targets) == 0 {
				targets = u.functionsIn(x.Call.Fun, cg.resolved.held)
			}
			cg.goTargets[x] = targets
			inLoop := u.inLoop(x)
			dyn := cg.isDynamicCall(x.Call)
			for _, to := range targets {
				e := callEdge{call: x.Call, from: b, to: to, inLoop: inLoop, isGo: true, isDynamic: dyn}
				cg.out[b] = append(cg.out[b], e)
				cg.in[to] = append(cg.in[to], e)
				cg.fanOut[b]++
				cg.fanIn[to]++
			}
			return true
		case *ast.TypeAssertExpr:
			if x.Type != nil {
				p, ok := u.parent[x].(*ast.AssignStmt)
				if !ok || len(p.Lhs) != 2 {
					cg.directPanic[b] = true
				}
			}
		case *ast.CallExpr:
			if u.info.Types[x.Fun].IsType() {
				return true
			}
			// Mark functions registered into HTTP muxes as handlers.
			if u.named(x, "http.HandleFunc", "http.ServeMux.HandleFunc") && len(x.Args) >= 2 {
				for _, hf := range u.functionsIn(x.Args[1], cg.resolved.held) {
					cg.isHandler[hf] = true
					cg.isEntry[hf] = true
				}
			}
			if u.named(x, "recover") {
				cg.hasRecover[b] = true
			}
			if u.named(x, "panic") {
				cg.directPanic[b] = true
			}
			if u.named(x, directIOCalls...) {
				cg.directIO[b] = true
			}
			if u.named(x, directSQLCalls...) {
				cg.directSQL[b] = true
				cg.directIO[b] = true
			}
			if u.named(x, exitCalls...) {
				cg.directExit[b] = true
			}
			if u.named(x, "time.Sleep") {
				cg.directSleep[b] = true
			}
			if u.named(x, defaultHTTPClientCalls...) {
				cg.directDefaultHTTP[b] = true
			}
			if u.named(x, envReadCalls...) {
				cg.directEnvRead[b] = true
			}
			if u.named(x, "sync.WaitGroup.Done") {
				cg.directWGDone[b] = true
			}
			if u.named(x, "sql.Rows.Err") {
				cg.directRowsErr[b] = true
			}

			// Skip recording edges twice for the direct call of a `go` statement (recorded above).
			if g, isGo := u.parent[x].(*ast.GoStmt); isGo && g.Call == x {
				return true
			}

			dyn := cg.isDynamicCall(x)
			if dyn {
				cg.dynamicCalls++
			}
			targets := cg.resolved.targets[x]
			if len(targets) > 0 {
				cg.resolvedCalls++
				inLoop := u.inLoop(x)
				for _, to := range targets {
					e := callEdge{call: x, from: b, to: to, inLoop: inLoop, isDynamic: dyn}
					cg.out[b] = append(cg.out[b], e)
					cg.in[to] = append(cg.in[to], e)
					cg.fanOut[b]++
					cg.fanIn[to]++
				}
			} else if isExternalCallee(u, x) {
				cg.externalCalls++
			} else if dyn {
				cg.unresolved++
			}
		}
		return true
	})
}

// reachFrom runs multi-source BFS over synchronous call edges up to maxDepth hops.
// If stopAt is non-nil, paths do not traverse THROUGH nodes in stopAt (used for
// unrecovered-handler reachability: once a frame has recover(), panics below it are caught).
func (cg *callGraph) reachFrom(roots map[fnBody]bool, maxDepth int, stopAt map[fnBody]bool) map[fnBody]int {
	dist := map[fnBody]int{}
	var frontier []fnBody
	for b := range roots {
		if stopAt != nil && stopAt[b] {
			continue
		}
		dist[b] = 0
		frontier = append(frontier, b)
	}
	for d := 0; d < maxDepth && len(frontier) > 0; d++ {
		var next []fnBody
		for _, u := range frontier {
			for _, e := range cg.out[u] {
				if e.isGo {
					continue
				}
				if stopAt != nil && stopAt[e.to] {
					continue
				}
				if _, seen := dist[e.to]; seen {
					continue
				}
				dist[e.to] = d + 1
				next = append(next, e.to)
			}
		}
		frontier = next
	}
	return dist
}

// isDynamicCall reports calls dispatched through an interface method or a function variable.
func (cg *callGraph) isDynamicCall(c *ast.CallExpr) bool {
	u := cg.u
	if u.info.Types[c.Fun].IsType() {
		return false
	}
	switch fun := ast.Unparen(c.Fun).(type) {
	case *ast.SelectorExpr:
		if sel := u.info.Selections[fun]; sel != nil {
			if _, isIface := sel.Recv().Underlying().(*types.Interface); isIface {
				return true
			}
			if _, isField := sel.Obj().(*types.Var); isField {
				return true
			}
		}
	case *ast.Ident:
		if _, isVar := u.info.Uses[fun].(*types.Var); isVar {
			return true
		}
	}
	return false
}

// isBenignStdlibInterfaceCall filters pure formatting/error/sort/context interface calls
// so lock-held-across-dynamic focuses on real callback/reentrancy hazards.
func (cg *callGraph) isBenignStdlibInterfaceCall(c *ast.CallExpr) bool {
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if isContextType(cg.u.typeOf(sel.X)) {
		switch sel.Sel.Name {
		case "Done", "Err", "Deadline", "Value":
			return true
		}
	}
	switch sel.Sel.Name {
	case "Error", "String", "GoString", "Format", "Len", "Less", "Swap":
		return true
	}
	return false
}

// callDoesTransitiveIO reports whether c performs network, SQL, exec, or file I/O directly
// or transitively through resolved callees.
func (cg *callGraph) callDoesTransitiveIO(c *ast.CallExpr) bool {
	u := cg.u
	if u.named(c, directIOCalls...) || u.named(c, directSQLCalls...) {
		return true
	}
	for _, to := range cg.resolved.targets[c] {
		if cg.doesIO[to] {
			return true
		}
	}
	return false
}

// callDoesTransitiveSQL reports whether c executes a SQL/DB query directly or transitively.
func (cg *callGraph) callDoesTransitiveSQL(c *ast.CallExpr) bool {
	if cg.u.named(c, directSQLCalls...) {
		return true
	}
	for _, to := range cg.resolved.targets[c] {
		if cg.doesSQL[to] {
			return true
		}
	}
	return false
}

// isContextType reports `context.Context`.
func isContextType(t types.Type) bool {
	if t == nil {
		return false
	}
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "context" && named.Obj().Name() == "Context"
}

// isHTTPHandlerType reports signatures taking *http.Request (with or without http.ResponseWriter).
func isHTTPHandlerType(u *unit, ft *ast.FuncType) bool {
	if ft == nil || ft.Params == nil {
		return false
	}
	hasReq, hasWriter := false, false
	for _, field := range ft.Params.List {
		t := u.typeOf(field.Type)
		if t == nil {
			continue
		}
		switch typeName(t) {
		case "http.Request":
			hasReq = true
		case "http.ResponseWriter":
			hasWriter = true
		}
	}
	return hasReq && hasWriter || hasReq
}

func isExternalCallee(u *unit, c *ast.CallExpr) bool {
	fun := ast.Unparen(c.Fun)
	for {
		if i, ok := fun.(*ast.IndexExpr); ok {
			fun = i.X
		} else if i, ok := fun.(*ast.IndexListExpr); ok {
			fun = i.X
		} else {
			break
		}
	}
	var id *ast.Ident
	switch f := fun.(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	default:
		return false
	}
	switch o := u.info.Uses[id].(type) {
	case *types.Builtin:
		return true
	case *types.Func:
		return o.Pkg() != nil && o.Pkg() != u.pkg
	}
	return false
}

// bodyName returns a readable qualified name for a FuncDecl or FuncLit.
func (u *unit) bodyName(b fnBody) string {
	switch x := b.(type) {
	case *ast.FuncDecl:
		if x.Recv != nil && len(x.Recv.List) > 0 {
			return "(" + text(x.Recv.List[0].Type) + ")." + x.Name.Name
		}
		return x.Name.Name
	case *ast.FuncLit:
		p := u.fset.PositionFor(x.Pos(), false)
		return fmt.Sprintf("func@%s:%d", p.Filename, p.Line)
	}
	return ""
}

// ---- Structural Metrics & `-graph` Report (inspired by codegraph_go.go's allMetrics) ----

type funcMetric struct {
	ID            int    `json:"id,omitempty"`
	Package       string `json:"package"`
	Name          string `json:"name"`
	File          string `json:"file"`
	Line          int    `json:"line"`
	SLOC          int    `json:"sloc"`
	Cyclomatic    int    `json:"cyclomatic"`
	Cognitive     int    `json:"cognitive"`
	MaxNesting    int    `json:"max_nesting"`
	Returns       int    `json:"returns"`
	FanIn         int    `json:"fan_in"`
	FanOut        int    `json:"fan_out"`
	BlastRadius   int    `json:"blast_radius,omitempty"`
	BlastPackages int    `json:"blast_packages,omitempty"`
	SCCID         int    `json:"scc_id,omitempty"`
	IsHandler     bool   `json:"is_handler,omitempty"`
	HandlerHops   int    `json:"handler_hops"`
	DoesIO        bool   `json:"does_io,omitempty"`
	DoesSQL       bool   `json:"does_sql,omitempty"`
	CanPanic      bool   `json:"can_panic,omitempty"`
	ErrChainDepth int    `json:"err_chain_depth,omitempty"`
	Goroutines    int    `json:"goroutines,omitempty"`
	Defers        int    `json:"defers,omitempty"`
	Locks         int    `json:"locks,omitempty"`
	Unlocks       int    `json:"unlocks,omitempty"`
	UnsafeOps     int    `json:"unsafe_ops,omitempty"`
	RiskScore     int    `json:"risk_score"`
}

type ifaceMetric struct {
	Package      string   `json:"package"`
	Name         string   `json:"name"`
	File         string   `json:"file"`
	Line         int      `json:"line"`
	Methods      int      `json:"methods"`
	Implementors []string `json:"implementors"`
	SingleImpl   bool     `json:"single_impl,omitempty"`
	Wide         bool     `json:"wide,omitempty"`
}

type structMetric struct {
	Package        string   `json:"package"`
	Name           string   `json:"name"`
	File           string   `json:"file"`
	Line           int      `json:"line"`
	Fields         int      `json:"fields"`
	SizeBytes      int64    `json:"size_bytes"`
	IdealBytes     int64    `json:"ideal_bytes,omitempty"`
	PaddingWaste   int64    `json:"padding_waste,omitempty"`
	PointerFields  int      `json:"pointer_fields,omitempty"`
	NoScan         bool     `json:"noscan,omitempty"`
	Embeds         []string `json:"embeds,omitempty"`
	PtrMethods     int      `json:"ptr_methods"`
	ValMethods     int      `json:"val_methods"`
	MixedReceivers bool     `json:"mixed_receivers,omitempty"`
	HasMutex       bool     `json:"has_mutex,omitempty"`
	HasCtx         bool     `json:"has_ctx,omitempty"`
}

type packageSummary struct {
	Package         string  `json:"package"`
	Functions       int     `json:"functions"`
	ResolvedCalls   int     `json:"resolved_calls"`
	DynamicCalls    int     `json:"dynamic_calls"`
	ExternalCalls   int     `json:"external_calls"`
	UnresolvedCalls int     `json:"unresolved_calls"`
	Goroutines      int     `json:"goroutines"`
	LoopGoroutines  int     `json:"loop_goroutines"`
	Locks           int     `json:"locks"`
	Unlocks         int     `json:"unlocks"`
	DeferUnlocks    int     `json:"defer_unlocks"`
	ChansMade       int     `json:"chans_made"`
	UnbufferedChans int     `json:"unbuffered_chans"`
	ChanCloses      int     `json:"chan_closes"`
	ErrorfTotal     int     `json:"errorf_total"`
	ErrorfWrapped   int     `json:"errorf_wrapped"`
	WrapRatio       float64 `json:"wrap_ratio"`
}

type graphReport struct {
	Packages       []packageSummary    `json:"packages"`
	PackageDeps    []pkgDepMetric      `json:"package_deps,omitempty"`
	TopRisk        []funcMetric        `json:"top_risk"`
	HotFanIn       []funcMetric        `json:"hot_fan_in"`
	TopBlastRadius []funcMetric        `json:"top_blast_radius,omitempty"`
	SCCs           []sccMetric         `json:"sccs,omitempty"`
	SelfRecursive  int                 `json:"self_recursive_count,omitempty"`
	DeadFuncs      []deadFuncMetric    `json:"dead_funcs,omitempty"`
	Globals        []globalStateMetric `json:"globals,omitempty"`
	HazardPaths    []hazardPathMetric  `json:"hazard_paths,omitempty"`
	Interfaces     []ifaceMetric       `json:"interfaces"`
	Structs        []structMetric      `json:"structs"`
	TypeStrict     *typestrictReport   `json:"typestrict,omitempty"`
}

// buildGraphReport computes structural, complexity, interface, concurrency, cross-package,
// SCC, blast-radius, global-state, and TypeStrict metrics across all loaded units.
func buildGraphReport(units []*unit, names []string) graphReport {
	rep, _ := buildGraphReportFull(units, names)
	return rep
}

func buildGraphReportFull(units []*unit, names []string) (graphReport, *deepWorkspace) {
	var rep graphReport
	var allFns []funcMetric
	var declOrder []*ast.FuncDecl
	var declPkgIdx []int
	fnMetrics := map[*ast.FuncDecl]funcMetric{}
	for idx, u := range units {
		pkgName := names[idx]
		cg := u.cg
		if cg == nil {
			continue
		}
		ps := packageSummary{
			Package:         pkgName,
			ResolvedCalls:   cg.resolvedCalls,
			DynamicCalls:    cg.dynamicCalls,
			ExternalCalls:   cg.externalCalls,
			UnresolvedCalls: cg.unresolved,
		}

		// Collect declared named types for exact interface satisfaction and receiver-mix metrics.
		var concreteTypes []*types.Named
		type ifaceDecl struct {
			named *types.Named
			iface *types.Interface
			pos   token.Pos
		}
		var ifaceDecls []ifaceDecl
		structRecs := map[*types.Named]*structMetric{}

		for _, file := range u.files {
			for _, d := range file.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, sp := range gd.Specs {
					ts, ok := sp.(*ast.TypeSpec)
					if !ok || ts.Assign.IsValid() {
						continue
					}
					tn, ok := u.info.Defs[ts.Name].(*types.TypeName)
					if !ok {
						continue
					}
					named, ok := tn.Type().(*types.Named)
					if !ok {
						continue
					}
					p := u.fset.PositionFor(ts.Pos(), false)
					switch ut := named.Underlying().(type) {
					case *types.Interface:
						if ut.NumMethods() > 0 {
							ifaceDecls = append(ifaceDecls, ifaceDecl{named, ut, ts.Pos()})
						}
					case *types.Struct:
						concreteTypes = append(concreteTypes, named)
						sz := size(named)
						ptrs, noScan, ideal, waste, embeds := structLayoutStats(ut, sz)
						sm := &structMetric{
							Package:       pkgName,
							Name:          named.Obj().Name(),
							File:          p.Filename,
							Line:          p.Line,
							Fields:        ut.NumFields(),
							SizeBytes:     sz,
							IdealBytes:    ideal,
							PaddingWaste:  waste,
							PointerFields: ptrs,
							NoScan:        noScan,
							Embeds:        embeds,
						}
						for i := range ut.NumFields() {
							ft := ut.Field(i).Type()
							if isContextType(ft) {
								sm.HasCtx = true
							}
							if typeName(ft) == "sync.Mutex" || typeName(ft) == "sync.RWMutex" {
								sm.HasMutex = true
							}
						}
						structRecs[named] = sm
					default:
						concreteTypes = append(concreteTypes, named)
					}
				}
			}
		}

		// Count pointer vs value receivers per struct.
		for f := range u.funcs {
			recv := f.Signature().Recv()
			if recv == nil {
				continue
			}
			rt := recv.Type()
			isPtr := false
			if ptr, ok := rt.(*types.Pointer); ok {
				isPtr = true
				rt = ptr.Elem()
			}
			if named, ok := types.Unalias(rt).(*types.Named); ok {
				if sm := structRecs[named.Origin()]; sm != nil {
					if isPtr {
						sm.PtrMethods++
					} else {
						sm.ValMethods++
					}
				}
			}
		}
		for _, sm := range structRecs {
			sm.MixedReceivers = sm.PtrMethods > 0 && sm.ValMethods > 0
			rep.Structs = append(rep.Structs, *sm)
		}

		// Exact go/types.Implements satisfaction breadth (never name-only guesswork!).
		for _, id := range ifaceDecls {
			p := u.fset.PositionFor(id.pos, false)
			im := ifaceMetric{
				Package: pkgName,
				Name:    id.named.Obj().Name(),
				File:    p.Filename,
				Line:    p.Line,
				Methods: id.iface.NumMethods(),
				Wide:    id.iface.NumMethods() >= 6,
			}
			for _, ct := range concreteTypes {
				if ct.TypeParams().Len() > 0 {
					continue
				}
				if types.Implements(ct, id.iface) || types.Implements(types.NewPointer(ct), id.iface) {
					im.Implementors = append(im.Implementors, ct.Obj().Name())
				}
			}
			slices.Sort(im.Implementors)
			im.SingleImpl = len(im.Implementors) == 1
			rep.Interfaces = append(rep.Interfaces, im)
		}

		// Per-function complexity, concurrency, and risk metrics.
		for _, b := range cg.bodies {
			decl, isDecl := b.(*ast.FuncDecl)
			if !isDecl || decl.Body == nil {
				continue
			}
			ps.Functions++
			fm := u.measureFunc(pkgName, decl, &ps)
			fnMetrics[decl] = fm
			allFns = append(allFns, fm)
			declOrder = append(declOrder, decl)
			declPkgIdx = append(declPkgIdx, idx)
		}
		if ps.ErrorfTotal > 0 {
			ps.WrapRatio = float64(ps.ErrorfWrapped) / float64(ps.ErrorfTotal)
		}
		rep.Packages = append(rep.Packages, ps)
	}

	// Build unified cross-package dense graph (SCCs, blast radius, globals, dead funcs, hazard paths).
	ws := buildDeepWorkspace(units, names, allFns, declOrder, declPkgIdx)
	allFns = ws.nodes
	for i, decl := range declOrder {
		fnMetrics[decl] = allFns[i]
	}
	rep.PackageDeps = ws.pkgDeps
	rep.SCCs = ws.sccs
	rep.SelfRecursive = ws.selfRec
	rep.DeadFuncs = ws.deadFuncs
	rep.Globals = ws.globals
	rep.HazardPaths = ws.hazardPaths

	// Sort and slice TopRisk (top 20), HotFanIn (top 20), and TopBlastRadius (top 20).
	byRisk := slices.Clone(allFns)
	slices.SortFunc(byRisk, func(a, b funcMetric) int {
		if a.RiskScore != b.RiskScore {
			return b.RiskScore - a.RiskScore
		}
		if a.Cognitive != b.Cognitive {
			return b.Cognitive - a.Cognitive
		}
		return strings.Compare(a.Name, b.Name)
	})
	if len(byRisk) > 20 {
		byRisk = byRisk[:20]
	}
	rep.TopRisk = byRisk

	byFan := slices.Clone(allFns)
	slices.SortFunc(byFan, func(a, b funcMetric) int {
		if a.FanIn != b.FanIn {
			return b.FanIn - a.FanIn
		}
		return b.Cyclomatic - a.Cyclomatic
	})
	if len(byFan) > 20 {
		byFan = byFan[:20]
	}
	rep.HotFanIn = byFan

	byBlast := slices.Clone(allFns)
	slices.SortFunc(byBlast, func(a, b funcMetric) int {
		if a.BlastRadius != b.BlastRadius {
			return b.BlastRadius - a.BlastRadius
		}
		if a.BlastPackages != b.BlastPackages {
			return b.BlastPackages - a.BlastPackages
		}
		return strings.Compare(a.Name, b.Name)
	})
	var topBlast []funcMetric
	for _, f := range byBlast {
		if f.BlastRadius == 0 || len(topBlast) >= 20 {
			break
		}
		topBlast = append(topBlast, f)
	}
	rep.TopBlastRadius = topBlast

	slices.SortFunc(rep.Interfaces, func(a, b ifaceMetric) int {
		if a.Methods != b.Methods {
			return b.Methods - a.Methods
		}
		return strings.Compare(a.Name, b.Name)
	})
	slices.SortFunc(rep.Structs, func(a, b structMetric) int {
		if a.SizeBytes != b.SizeBytes {
			if b.SizeBytes > a.SizeBytes {
				return 1
			}
			return -1
		}
		return strings.Compare(a.Name, b.Name)
	})
	rep.TypeStrict = buildTypeStrictReport(units, names, fnMetrics)
	return rep, ws
}

func (u *unit) measureFunc(pkgName string, decl *ast.FuncDecl, ps *packageSummary) funcMetric {
	cg := u.cg
	start := u.fset.PositionFor(decl.Pos(), false)
	end := u.fset.PositionFor(decl.End(), false)
	hd := -1
	if d, ok := cg.handlerDist[decl]; ok {
		hd = d
	}
	fm := funcMetric{
		Package:       pkgName,
		Name:          u.bodyName(decl),
		File:          start.Filename,
		Line:          start.Line,
		SLOC:          max(1, end.Line-start.Line+1),
		Cyclomatic:    1,
		FanIn:         cg.fanIn[decl],
		FanOut:        cg.fanOut[decl],
		IsHandler:     cg.isHandler[decl],
		HandlerHops:   hd,
		DoesIO:        cg.doesIO[decl],
		DoesSQL:       cg.doesSQL[decl],
		CanPanic:      cg.canPanic[decl],
		ErrChainDepth: cg.errChainDepth[decl],
	}
	// Single-pass zero-closure-per-node walk using small stack-backed parent/nesting slices.
	var nodeBuf [32]ast.Node
	var incBuf [32]bool
	nodeStack := nodeBuf[:0]
	incStack := incBuf[:0]
	nest := 0

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if n == nil {
			top := len(incStack) - 1
			if incStack[top] {
				nest--
			}
			incStack = incStack[:top]
			nodeStack = nodeStack[:top]
			return true
		}
		inc := false
		if len(nodeStack) > 0 {
			switch p := nodeStack[len(nodeStack)-1].(type) {
			case *ast.IfStmt:
				if n == p.Body {
					inc = true
				} else if n == p.Else {
					if _, isElseIf := n.(*ast.IfStmt); !isElseIf {
						fm.Cognitive++
						inc = true
					}
				}
			case *ast.ForStmt:
				inc = n == p.Body
			case *ast.RangeStmt:
				inc = n == p.Body
			case *ast.SwitchStmt:
				inc = n == p.Body
			case *ast.TypeSwitchStmt:
				inc = n == p.Body
			case *ast.SelectStmt:
				inc = n == p.Body
			case *ast.FuncLit:
				inc = n == p.Body
			}
		}
		if inc {
			nest++
		}
		nodeStack = append(nodeStack, n)
		incStack = append(incStack, inc)
		if nest > fm.MaxNesting {
			fm.MaxNesting = nest
		}

		switch x := n.(type) {
		case *ast.IfStmt:
			fm.Cyclomatic++
			fm.Cognitive += 1 + nest
		case *ast.ForStmt:
			fm.Cyclomatic++
			fm.Cognitive += 1 + nest
		case *ast.RangeStmt:
			fm.Cyclomatic++
			fm.Cognitive += 1 + nest
		case *ast.SwitchStmt:
			fm.Cognitive += 1 + nest
		case *ast.TypeSwitchStmt:
			fm.Cognitive += 1 + nest
		case *ast.SelectStmt:
			fm.Cognitive += 1 + nest
		case *ast.CaseClause:
			if len(x.List) > 0 {
				fm.Cyclomatic += len(x.List)
			}
		case *ast.CommClause:
			if x.Comm != nil {
				fm.Cyclomatic++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				fm.Cyclomatic++
				fm.Cognitive++
			}
		case *ast.ReturnStmt:
			fm.Returns++
		case *ast.GoStmt:
			fm.Goroutines++
			ps.Goroutines++
			if u.inLoop(x) {
				ps.LoopGoroutines++
			}
		case *ast.DeferStmt:
			fm.Defers++
			if u.named(x.Call, "sync.Mutex.Unlock", "sync.RWMutex.Unlock", "sync.RWMutex.RUnlock") {
				ps.DeferUnlocks++
			}
		case *ast.CallExpr:
			if u.named(x, "sync.Mutex.Lock", "sync.RWMutex.Lock", "sync.RWMutex.RLock") {
				fm.Locks++
				ps.Locks++
			}
			if u.named(x, "sync.Mutex.Unlock", "sync.RWMutex.Unlock", "sync.RWMutex.RUnlock") {
				fm.Unlocks++
				ps.Unlocks++
			}
			if u.named(x, "make") && len(x.Args) > 0 {
				if _, isCh := u.typeOf(x).Underlying().(*types.Chan); isCh {
					ps.ChansMade++
					if len(x.Args) == 1 {
						ps.UnbufferedChans++
					}
				}
			}
			if u.named(x, "close") {
				ps.ChanCloses++
			}
			if u.named(x, "fmt.Errorf") && len(x.Args) > 0 {
				ps.ErrorfTotal++
				if lit, ok := ast.Unparen(x.Args[0]).(*ast.BasicLit); ok && strings.Contains(lit.Value, "%w") {
					ps.ErrorfWrapped++
				}
			}
			if isUnsafePointerConv(u, x) {
				fm.UnsafeOps++
			}
		}
		return true
	})

	// Risk score weights dangerous operations (unsafe, goroutines, IO/SQL, handler exposure,
	// lock imbalance) above raw complexity — matching codegraph_go.go's risk-ranked priority
	// without letting trivial zero-complexity 1-line leaf helpers dominate via raw fan-in.
	hazards := fm.UnsafeOps*25 + fm.Goroutines*10
	if cg.directSQL[decl] {
		hazards += 15
	}
	if cg.directExit[decl] {
		hazards += 20
	}
	if fm.Locks > fm.Unlocks {
		hazards += 20 * (fm.Locks - fm.Unlocks)
	}
	if fm.HandlerHops >= 0 {
		hazards += 15
	}
	risk := fm.Cognitive + fm.Cyclomatic + hazards
	if fm.Cognitive > 0 || hazards > 0 {
		risk += min(fm.FanIn, 50) * 2
	}
	fm.RiskScore = risk
	return fm
}

// writeGraphReport renders the structural AST and call-graph report as text or JSON.
func writeGraphReport(rep graphReport, asJSON bool, out io.Writer) error {
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}
	fmt.Fprintln(out, "== Package Call-Graph & Concurrency Summary ==")
	fmt.Fprintf(out, "%-24s %5s %7s %5s %6s %5s %9s %9s %7s\n",
		"package", "funcs", "resCall", "dyn", "unres", "goro", "lock/unl", "ch/unbuf", "wrap%")
	for _, p := range rep.Packages {
		fmt.Fprintf(out, "%-24s %5d %7d %5d %6d %5d %4d/%-4d %4d/%-4d %6.0f%%\n",
			p.Package, p.Functions, p.ResolvedCalls, p.DynamicCalls, p.UnresolvedCalls,
			p.Goroutines, p.Locks, p.Unlocks, p.ChansMade, p.UnbufferedChans, p.WrapRatio*100)
	}
	if len(rep.TopRisk) > 0 {
		fmt.Fprintln(out, "\n== Top Risk-Ranked Functions ==")
		fmt.Fprintf(out, "%5s %5s %5s %5s %5s %5s %s\n", "risk", "cogn", "cyclo", "fanIn", "hHop", "errD", "function (location)")
		for _, f := range rep.TopRisk {
			fmt.Fprintf(out, "%5d %5d %5d %5d %5d %5d %s.%s (%s:%d)\n",
				f.RiskScore, f.Cognitive, f.Cyclomatic, f.FanIn, f.HandlerHops, f.ErrChainDepth,
				f.Package, f.Name, f.File, f.Line)
		}
	}
	if len(rep.Interfaces) > 0 {
		fmt.Fprintln(out, "\n== Interfaces (Exact go/types Satisfaction) ==")
		for _, im := range rep.Interfaces {
			tag := ""
			if im.SingleImpl {
				tag += " [single-impl]"
			}
			if im.Wide {
				tag += " [wide]"
			}
			fmt.Fprintf(out, "  %s.%s: %d methods, %d impls%s (%s:%d)\n",
				im.Package, im.Name, im.Methods, len(im.Implementors), tag, im.File, im.Line)
		}
	}
	var mixed []structMetric
	for _, sm := range rep.Structs {
		if sm.MixedReceivers || sm.HasMutex || sm.HasCtx {
			mixed = append(mixed, sm)
		}
	}
	if len(mixed) > 0 {
		fmt.Fprintln(out, "\n== Notable Structs (Mixed Receivers / Mutex / Context) ==")
		for _, sm := range mixed {
			var flags []string
			if sm.MixedReceivers {
				flags = append(flags, fmt.Sprintf("mixed-recv(%d*,%dv)", sm.PtrMethods, sm.ValMethods))
			}
			if sm.HasMutex {
				flags = append(flags, "mutex")
			}
			if sm.HasCtx {
				flags = append(flags, "ctx-field")
			}
			fmt.Fprintf(out, "  %s.%s (%dB, %d fields): %s (%s:%d)\n",
				sm.Package, sm.Name, sm.SizeBytes, sm.Fields, strings.Join(flags, ", "), sm.File, sm.Line)
		}
	}
	writeDeepGraphSections(rep, out)
	writeTypeStrictReport(rep.TypeStrict, out)
	return nil
}
