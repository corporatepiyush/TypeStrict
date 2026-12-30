// Whole-workspace cross-package call graph, Tarjan SCC cycle analysis, reverse blast-radius
// propagation, package dependency DAG, global-state mutation graph, struct layout/padding
// analysis, shortest hazard call paths, and partitioned multi-JSON agent codegraph export.
//
// All graph algorithms operate on dense integer function IDs (0..N-1) with flat slices and
// timestamped visited arrays so computing SCCs, cross-package edges, and exact blast radius
// over thousands of functions completes in a few milliseconds with near-zero GC churn.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ---- Cross-Package & Deep Graph Types ----

type pkgDepMetric struct {
	From            string `json:"from"`
	To              string `json:"to"`
	Imported        bool   `json:"imported"`
	CallEdges       int    `json:"call_edges"`
	DistinctCallees int    `json:"distinct_callees"`
}

type sccMetric struct {
	ID       int      `json:"id"`
	Size     int      `json:"size"`
	CrossPkg bool     `json:"cross_pkg,omitempty"`
	Members  []string `json:"members"`
}

type deadFuncMetric struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	SLOC    int    `json:"sloc"`
}

type globalStateMetric struct {
	Package       string   `json:"package"`
	Name          string   `json:"name"`
	File          string   `json:"file"`
	Line          int      `json:"line"`
	Type          string   `json:"type"`
	SizeBytes     int64    `json:"size_bytes"`
	SyncKind      string   `json:"sync_kind,omitempty"`
	SharedMutable bool     `json:"shared_mutable,omitempty"`
	Readers       []string `json:"readers,omitempty"`
	Writers       []string `json:"writers,omitempty"`
}

type hazardPathMetric struct {
	Kind  string   `json:"kind"`
	Entry string   `json:"entry"`
	Sink  string   `json:"sink"`
	Hops  int      `json:"hops"`
	Chain []string `json:"chain"`
}

type graphEdgeRecord struct {
	FromID    int    `json:"from_id"`
	ToID      int    `json:"to_id"`
	From      string `json:"from"`
	To        string `json:"to"`
	InLoop    bool   `json:"in_loop,omitempty"`
	IsGo      bool   `json:"is_go,omitempty"`
	IsDynamic bool   `json:"is_dynamic,omitempty"`
	CrossPkg  bool   `json:"cross_pkg,omitempty"`
}

// deepWorkspace holds the unified multi-package dense graph built across all loaded units.
type deepWorkspace struct {
	nodes       []funcMetric
	decls       []*ast.FuncDecl
	units       []*unit
	pkgIndices  []int
	declToID    map[*ast.FuncDecl]int
	fullNameID  map[string]int
	outAdj      [][]int
	inAdj       [][]int
	edges       []graphEdgeRecord
	pkgDeps     []pkgDepMetric
	sccs        []sccMetric
	selfRec     int
	deadFuncs   []deadFuncMetric
	globals     []globalStateMetric
	hazardPaths []hazardPathMetric
}

// buildDeepWorkspace stitches all loaded units into one cross-package dense graph, runs
// Tarjan SCC, exact reverse blast-radius, dead-function detection, global-state mutation
// tracking, and shortest hazard-path tracing.
func buildDeepWorkspace(units []*unit, names []string, allFns []funcMetric, declOrder []*ast.FuncDecl, declPkgIdx []int) *deepWorkspace {
	n := len(allFns)
	ws := &deepWorkspace{
		nodes:      allFns,
		decls:      declOrder,
		units:      make([]*unit, n),
		pkgIndices: declPkgIdx,
		declToID:   make(map[*ast.FuncDecl]int, n),
		fullNameID: make(map[string]int, n),
		outAdj:     make([][]int, n),
		inAdj:      make([][]int, n),
	}

	// Map package import paths -> loaded unit index for intra-workspace import DAG.
	pkgPathToIdx := make(map[string]int, len(units))
	for i, u := range units {
		if u.pkg != nil {
			pkgPathToIdx[u.pkg.Path()] = i
		}
	}

	// Assign dense IDs 0..N-1 and index by exact go/types FullName() for cross-package resolution.
	for i, decl := range declOrder {
		u := units[declPkgIdx[i]]
		ws.units[i] = u
		ws.declToID[decl] = i
		ws.nodes[i].ID = i
		if fnObj, ok := u.info.Defs[decl.Name].(*types.Func); ok && fnObj != nil {
			ws.fullNameID[fnObj.Origin().FullName()] = i
		}
	}

	// Track per-(fromPkg, toPkg) cross-package call counts and distinct callees.
	type pkgPair struct{ from, to int }
	pairCalls := map[pkgPair]int{}
	pairCallees := map[pkgPair]map[int]bool{}
	pairImported := map[pkgPair]bool{}

	for fromIdx, u := range units {
		for _, f := range u.files {
			for _, imp := range f.Imports {
				impPath := strings.Trim(imp.Path.Value, `"`)
				if toIdx, ok := pkgPathToIdx[impPath]; ok && toIdx != fromIdx {
					pairImported[pkgPair{fromIdx, toIdx}] = true
				}
			}
		}
	}

	// Add intra-package edges (from u.cg) AND cross-package resolved edges (via FullName()).
	seenEdge := make(map[uint64]bool, n*4)
	addEdge := func(fromID, toID int, inLoop, isGo, isDyn, crossPkg bool) {
		key := (uint64(fromID) << 32) | uint64(toID)
		if !seenEdge[key] {
			seenEdge[key] = true
			ws.outAdj[fromID] = append(ws.outAdj[fromID], toID)
			ws.inAdj[toID] = append(ws.inAdj[toID], fromID)
		}
		if crossPkg {
			ws.nodes[fromID].FanOut++
			ws.nodes[toID].FanIn++
			pp := pkgPair{ws.pkgIndices[fromID], ws.pkgIndices[toID]}
			pairCalls[pp]++
			if pairCallees[pp] == nil {
				pairCallees[pp] = map[int]bool{}
			}
			pairCallees[pp][toID] = true
		}
		ws.edges = append(ws.edges, graphEdgeRecord{
			FromID:    fromID,
			ToID:      toID,
			From:      ws.nodes[fromID].Package + "." + ws.nodes[fromID].Name,
			To:        ws.nodes[toID].Package + "." + ws.nodes[toID].Name,
			InLoop:    inLoop,
			IsGo:      isGo,
			IsDynamic: isDyn,
			CrossPkg:  crossPkg,
		})
	}

	for fromID, decl := range declOrder {
		u := ws.units[fromID]
		cg := u.cg
		if cg == nil {
			continue
		}
		// 1. Intra-package edges from u.cg.
		for _, e := range cg.out[decl] {
			if toDecl, ok := e.to.(*ast.FuncDecl); ok {
				if toID, found := ws.declToID[toDecl]; found {
					addEdge(fromID, toID, e.inLoop, e.isGo, e.isDynamic, false)
				}
			}
		}
		// 2. Cross-package direct & method calls resolved through go/types FullName().
		ast.Inspect(decl.Body, func(node ast.Node) bool {
			c, ok := node.(*ast.CallExpr)
			if !ok || u.info.Types[c.Fun].IsType() {
				return true
			}
			calleeFn, ok := u.calledFunction(c)
			if !ok || calleeFn.Pkg() == nil || calleeFn.Pkg() == u.pkg {
				return true
			}
			if toID, found := ws.fullNameID[calleeFn.FullName()]; found {
				_, isGo := u.parent[c].(*ast.GoStmt)
				addEdge(fromID, toID, u.inLoop(c), isGo, false, true)
			}
			return true
		})
	}

	// Build package dependency DAG metrics.
	allPairs := map[pkgPair]bool{}
	for pp := range pairImported {
		allPairs[pp] = true
	}
	for pp := range pairCalls {
		allPairs[pp] = true
	}
	for pp := range allPairs {
		ws.pkgDeps = append(ws.pkgDeps, pkgDepMetric{
			From:            names[pp.from],
			To:              names[pp.to],
			Imported:        pairImported[pp],
			CallEdges:       pairCalls[pp],
			DistinctCallees: len(pairCallees[pp]),
		})
	}
	slices.SortFunc(ws.pkgDeps, func(a, b pkgDepMetric) int {
		if a.CallEdges != b.CallEdges {
			return b.CallEdges - a.CallEdges
		}
		if a.From != b.From {
			return strings.Compare(a.From, b.From)
		}
		return strings.Compare(a.To, b.To)
	})

	// 3. Tarjan Strongly Connected Components (mutual recursion & cycles).
	ws.computeSCCs()

	// 4. Exact reverse transitive blast radius across all loaded packages.
	ws.computeBlastRadius(len(units))

	// 5. Dead / unreachable unexported functions.
	ws.computeDeadFuncs()

	// 6. Global / package-level mutable state graph.
	ws.computeGlobals(units, names)

	// 7. Shortest call paths from handlers/entrypoints to critical hazards.
	ws.computeHazardPaths()

	return ws
}

// computeSCCs runs Tarjan's linear-time O(V+E) strongly connected components algorithm.
func (ws *deepWorkspace) computeSCCs() {
	n := len(ws.nodes)
	if n == 0 {
		return
	}
	index := make([]int, n)
	lowlink := make([]int, n)
	onStack := make([]bool, n)
	stack := make([]int, 0, min(n, 256))
	curIdx := 0
	sccID := 0

	var strongConnect func(v int)
	strongConnect = func(v int) {
		curIdx++
		index[v] = curIdx
		lowlink[v] = curIdx
		stack = append(stack, v)
		onStack[v] = true

		for _, w := range ws.outAdj[v] {
			if w == v {
				ws.selfRec++
			}
			if index[w] == 0 {
				strongConnect(w)
				if lowlink[w] < lowlink[v] {
					lowlink[v] = lowlink[w]
				}
			} else if onStack[w] {
				if index[w] < lowlink[v] {
					lowlink[v] = index[w]
				}
			}
		}

		if lowlink[v] == index[v] {
			start := len(stack) - 1
			for stack[start] != v {
				start--
			}
			comp := stack[start:]
			stack = stack[:start]
			for _, w := range comp {
				onStack[w] = false
			}
			if len(comp) >= 2 {
				sccID++
				members := make([]string, len(comp))
				firstPkg := ws.pkgIndices[comp[0]]
				crossPkg := false
				for i, w := range comp {
					ws.nodes[w].SCCID = sccID
					members[i] = ws.nodes[w].Package + "." + ws.nodes[w].Name
					if ws.pkgIndices[w] != firstPkg {
						crossPkg = true
					}
				}
				slices.Sort(members)
				ws.sccs = append(ws.sccs, sccMetric{
					ID:       sccID,
					Size:     len(comp),
					CrossPkg: crossPkg,
					Members:  members,
				})
			}
		}
	}

	for v := range n {
		if index[v] == 0 {
			strongConnect(v)
		}
	}
	slices.SortFunc(ws.sccs, func(a, b sccMetric) int {
		if a.Size != b.Size {
			return b.Size - a.Size
		}
		return strings.Compare(a.Members[0], b.Members[0])
	})
}

// computeBlastRadius computes exact reverse transitive caller counts (and affected package
// counts) for every function using a zero-alloc timestamped BFS array.
func (ws *deepWorkspace) computeBlastRadius(numPkgs int) {
	n := len(ws.nodes)
	if n == 0 {
		return
	}
	seen := make([]int32, n)
	pkgSeen := make([]int32, max(1, numPkgs))
	queue := make([]int, 0, min(n, 256))
	var stamp int32

	for start := range n {
		if len(ws.inAdj[start]) == 0 {
			continue
		}
		stamp++
		seen[start] = stamp
		pkgSeen[ws.pkgIndices[start]] = stamp
		queue = append(queue[:0], start)
		count := 0
		pkgs := 1
		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			for _, caller := range ws.inAdj[cur] {
				if seen[caller] == stamp {
					continue
				}
				seen[caller] = stamp
				count++
				if pkgSeen[ws.pkgIndices[caller]] != stamp {
					pkgSeen[ws.pkgIndices[caller]] = stamp
					pkgs++
				}
				queue = append(queue, caller)
			}
		}
		ws.nodes[start].BlastRadius = count
		ws.nodes[start].BlastPackages = pkgs
	}
}

// computeDeadFuncs finds unexported top-level functions with zero static callers, zero
// function-value references, and non-entrypoint names.
func (ws *deepWorkspace) computeDeadFuncs() {
	for id, decl := range ws.decls {
		if decl.Recv != nil || decl.Name.IsExported() {
			continue
		}
		name := decl.Name.Name
		if name == "main" || name == "init" || name == "_" || strings.HasPrefix(name, "Test") || strings.HasPrefix(name, "Benchmark") || strings.HasPrefix(name, "Example") {
			continue
		}
		if ws.nodes[id].FanIn > 0 {
			continue
		}
		u := ws.units[id]
		fnObj, ok := u.info.Defs[decl.Name].(*types.Func)
		if !ok || fnObj == nil {
			continue
		}
		// Check whether ANY identifier in the package references fnObj (e.g., stored in a table/slice/map).
		used := false
		for _, ident := range u.uses[fnObj] {
			if u.info.Defs[ident] == nil {
				used = true
				break
			}
		}
		if !used {
			ws.deadFuncs = append(ws.deadFuncs, deadFuncMetric{
				Package: ws.nodes[id].Package,
				Name:    ws.nodes[id].Name,
				File:    filepath.Base(ws.nodes[id].File),
				Line:    ws.nodes[id].Line,
				SLOC:    ws.nodes[id].SLOC,
			})
		}
	}
	slices.SortFunc(ws.deadFuncs, func(a, b deadFuncMetric) int {
		if a.SLOC != b.SLOC {
			return b.SLOC - a.SLOC
		}
		return strings.Compare(a.Package+"."+a.Name, b.Package+"."+b.Name)
	})
}

// computeGlobals maps every package-level `var` to its reader and writer functions across
// the package, flagging unsynchronized shared mutable globals.
func (ws *deepWorkspace) computeGlobals(units []*unit, names []string) {
	for idx, u := range units {
		pkgName := names[idx]
		if u.pkg == nil {
			continue
		}
		for _, f := range u.files {
			for _, d := range f.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok || gd.Tok != token.VAR {
					continue
				}
				for _, sp := range gd.Specs {
					vs, ok := sp.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for _, id := range vs.Names {
						if id.Name == "_" {
							continue
						}
						v, ok := u.info.Defs[id].(*types.Var)
						if !ok || v == nil {
							continue
						}
						p := u.fset.PositionFor(id.Pos(), false)
						readerSet := map[string]bool{}
						writerSet := map[string]bool{}
						for _, use := range u.uses[v] {
							if u.info.Defs[use] != nil {
								continue
							}
							enc := u.function(use)
							if enc == nil {
								continue
							}
							fnName := u.bodyName(enc)
							if isVarWrittenAt(u, use) {
								writerSet[fnName] = true
							} else {
								readerSet[fnName] = true
							}
						}
						readers := sortedKeys(readerSet)
						writers := sortedKeys(writerSet)
						syncKind := classifySyncType(v.Type())
						sharedMut := len(writers) > 0 && syncKind == "" && (len(writers) > 1 || len(readers) > 0)
						ws.globals = append(ws.globals, globalStateMetric{
							Package:       pkgName,
							Name:          id.Name,
							File:          filepath.Base(p.Filename),
							Line:          p.Line,
							Type:          types.TypeString(v.Type(), func(p *types.Package) string { return p.Name() }),
							SizeBytes:     size(v.Type()),
							SyncKind:      syncKind,
							SharedMutable: sharedMut,
							Readers:       readers,
							Writers:       writers,
						})
					}
				}
			}
		}
	}
	slices.SortFunc(ws.globals, func(a, b globalStateMetric) int {
		if a.SharedMutable != b.SharedMutable {
			if a.SharedMutable {
				return -1
			}
			return 1
		}
		aw, bw := len(a.Writers)+len(a.Readers), len(b.Writers)+len(b.Readers)
		if aw != bw {
			return bw - aw
		}
		return strings.Compare(a.Package+"."+a.Name, b.Package+"."+b.Name)
	})
}

func isVarWrittenAt(u *unit, id *ast.Ident) bool {
	// Walk up through selectors / indexes (`g.f = ...`, `g[k] = ...`).
	var cur ast.Node = id
	for p := u.parent[cur]; p != nil; cur, p = p, u.parent[p] {
		switch x := p.(type) {
		case *ast.SelectorExpr:
			if x.X != cur {
				return false
			}
		case *ast.IndexExpr:
			if x.X != cur {
				return false
			}
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if ast.Node(l) == cur {
					return true
				}
			}
			return false
		case *ast.IncDecStmt:
			return ast.Node(x.X) == cur
		case *ast.CallExpr:
			// `delete(g, k)` mutates a global map.
			if u.named(x, "delete", "clear") && len(x.Args) > 0 && ast.Node(x.Args[0]) == cur {
				return true
			}
			return false
		default:
			return false
		}
	}
	return false
}

func classifySyncType(t types.Type) string {
	if t == nil {
		return ""
	}
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	tn := typeName(t)
	switch {
	case tn == "sync.Mutex":
		return "mutex"
	case tn == "sync.RWMutex":
		return "rwmutex"
	case tn == "sync.Map":
		return "sync.Map"
	case tn == "sync.Pool":
		return "sync.Pool"
	case tn == "sync.Once":
		return "sync.Once"
	case strings.HasPrefix(tn, "atomic."):
		return "atomic"
	}
	if _, isCh := t.Underlying().(*types.Chan); isCh {
		return "chan"
	}
	return ""
}

// computeHazardPaths traces shortest concrete call chains from HTTP handlers to dangerous
// sinks (`os.Exit`/`log.Fatal`, unrecovered `panic`, `time.Sleep`, `http.Get`).
func (ws *deepWorkspace) computeHazardPaths() {
	n := len(ws.nodes)
	if n == 0 {
		return
	}
	parent := make([]int, n)
	dist := make([]int, n)
	for i := range n {
		parent[i] = -1
		dist[i] = -1
	}
	var queue []int
	for id := range n {
		if ws.nodes[id].IsHandler {
			dist[id] = 0
			queue = append(queue, id)
		}
	}
	if len(queue) == 0 {
		return
	}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		if dist[cur] >= 8 {
			continue
		}
		for _, nxt := range ws.outAdj[cur] {
			if dist[nxt] >= 0 {
				continue
			}
			dist[nxt] = dist[cur] + 1
			parent[nxt] = cur
			queue = append(queue, nxt)
		}
	}
	reconstruct := func(sink int) []string {
		var chain []string
		for cur := sink; cur >= 0; cur = parent[cur] {
			chain = append(chain, ws.nodes[cur].Package+"."+ws.nodes[cur].Name)
		}
		slices.Reverse(chain)
		return chain
	}
	for id, decl := range ws.decls {
		if dist[id] < 0 {
			continue
		}
		cg := ws.units[id].cg
		if cg == nil {
			continue
		}
		add := func(kind string) {
			chain := reconstruct(id)
			ws.hazardPaths = append(ws.hazardPaths, hazardPathMetric{
				Kind:  kind,
				Entry: chain[0],
				Sink:  chain[len(chain)-1],
				Hops:  dist[id],
				Chain: chain,
			})
		}
		if cg.directExit[decl] {
			add("exit-in-handler")
		}
		if cg.directPanic[decl] {
			if _, unrec := cg.handlerUnrecoveredDist[decl]; unrec {
				add("panic-in-handler")
			}
		}
		if cg.directSleep[decl] {
			add("sleep-in-handler")
		}
		if cg.directDefaultHTTP[decl] {
			add("default-http-in-handler")
		}
	}
	slices.SortFunc(ws.hazardPaths, func(a, b hazardPathMetric) int {
		if a.Hops != b.Hops {
			return a.Hops - b.Hops
		}
		return strings.Compare(a.Kind+a.Sink, b.Kind+b.Sink)
	})
}

// ---- Struct Layout & Padding Analysis ----

// structLayoutStats computes pointer-field count (NoScan eligibility), embedded types, and
// exact alignment padding waste (bytes saved if fields were sorted by descending alignment).
func structLayoutStats(st *types.Struct, actualBytes int64) (ptrFields int, noScan bool, idealBytes, waste int64, embeds []string) {
	if st == nil || st.NumFields() == 0 {
		return 0, true, actualBytes, 0, nil
	}
	type fieldSpec struct {
		sz, align int64
	}
	specs := make([]fieldSpec, 0, st.NumFields())
	maxAlign := int64(1)
	for i := range st.NumFields() {
		f := st.Field(i)
		ft := f.Type()
		if f.Embedded() {
			embeds = append(embeds, types.TypeString(ft, func(p *types.Package) string { return p.Name() }))
		}
		if typeHasPointers(ft, 0) {
			ptrFields++
		}
		sz := size(ft)
		al := alignOf(ft)
		if al > maxAlign {
			maxAlign = al
		}
		specs = append(specs, fieldSpec{sz, al})
	}
	noScan = ptrFields == 0
	if actualBytes <= 0 {
		return ptrFields, noScan, actualBytes, 0, embeds
	}
	// Ideal Go struct layout: sort fields by descending alignment (ties by descending size).
	slices.SortFunc(specs, func(a, b fieldSpec) int {
		if a.align != b.align {
			if b.align > a.align {
				return 1
			}
			return -1
		}
		if b.sz > a.sz {
			return 1
		}
		if b.sz < a.sz {
			return -1
		}
		return 0
	})
	var offset int64
	for _, sp := range specs {
		if sp.align > 1 && offset%sp.align != 0 {
			offset += sp.align - (offset % sp.align)
		}
		offset += sp.sz
	}
	if maxAlign > 1 && offset%maxAlign != 0 {
		offset += maxAlign - (offset % maxAlign)
	}
	idealBytes = offset
	if actualBytes > idealBytes {
		waste = actualBytes - idealBytes
	}
	return ptrFields, noScan, idealBytes, waste, embeds
}

func alignOf(t types.Type) (a int64) {
	if t == nil {
		return 1
	}
	defer func() {
		if recover() != nil {
			a = 1
		}
	}()
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return 8
	}
	a = sizes.Alignof(t)
	if a < 1 {
		return 1
	}
	return a
}

func typeHasPointers(t types.Type, depth int) bool {
	if t == nil || depth > 8 {
		return true
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.String || u.Kind() == types.UnsafePointer
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan, *types.Signature, *types.Interface:
		return true
	case *types.Array:
		return u.Len() > 0 && typeHasPointers(u.Elem(), depth+1)
	case *types.Struct:
		for i := range u.NumFields() {
			if typeHasPointers(u.Field(i).Type(), depth+1) {
				return true
			}
		}
		return false
	}
	return true
}

func sortedKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// ---- Partitioned Multi-JSON Agent Codegraph Export (`-graph-out <dir>`) ----

// writePartitionedGraph exports the complete codebase graph as a set of compact,
// focused JSON partitions + `index.json` so AI coding agents can load only the exact
// slice they need (packages, edges, functions, types, globals, or TypeStrict architecture)
// without blowing up their context window.
func writePartitionedGraph(dir string, rep graphReport, ws *deepWorkspace) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	writeJSON := func(name string, payload any) error {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		bw := bufio.NewWriterSize(f, 64<<10)
		enc := json.NewEncoder(bw)
		enc.SetIndent("", "  ")
		encErr := enc.Encode(payload)
		flushErr := bw.Flush()
		closeErr := f.Close()
		if encErr != nil {
			return encErr
		}
		if flushErr != nil {
			return flushErr
		}
		return closeErr
	}

	files := []string{"packages.json", "functions.json", "edges.json", "types.json", "globals.json"}
	if rep.TypeStrict != nil {
		files = append(files, "typestrict.json")
	}

	if err := writeJSON("packages.json", struct {
		Packages    []packageSummary `json:"packages"`
		PackageDeps []pkgDepMetric   `json:"package_deps,omitempty"`
	}{rep.Packages, rep.PackageDeps}); err != nil {
		return err
	}

	allFns := ws.nodes
	if err := writeJSON("functions.json", struct {
		Total     int              `json:"total"`
		SCCs      []sccMetric      `json:"sccs,omitempty"`
		DeadFuncs []deadFuncMetric `json:"dead_funcs,omitempty"`
		Functions []funcMetric     `json:"functions"`
	}{len(allFns), rep.SCCs, rep.DeadFuncs, allFns}); err != nil {
		return err
	}

	if err := writeJSON("edges.json", struct {
		Total int               `json:"total"`
		Edges []graphEdgeRecord `json:"edges"`
	}{len(ws.edges), ws.edges}); err != nil {
		return err
	}

	if err := writeJSON("types.json", struct {
		Interfaces []ifaceMetric  `json:"interfaces"`
		Structs    []structMetric `json:"structs"`
	}{rep.Interfaces, rep.Structs}); err != nil {
		return err
	}

	if err := writeJSON("globals.json", struct {
		Total   int                 `json:"total"`
		Globals []globalStateMetric `json:"globals"`
	}{len(ws.globals), ws.globals}); err != nil {
		return err
	}

	if rep.TypeStrict != nil {
		if err := writeJSON("typestrict.json", rep.TypeStrict); err != nil {
			return err
		}
	}

	// Compact manifest index.json for low-token agent startup.
	var roles map[string]string
	var contractMissing []string
	if rep.TypeStrict != nil {
		roles = rep.TypeStrict.Roles
		if rep.TypeStrict.ContractDiff != nil {
			contractMissing = rep.TypeStrict.ContractDiff.MissingInRT
		}
	}
	index := struct {
		SchemaVersion   int                `json:"schema_version"`
		Partitions      []string           `json:"partitions"`
		PackageCount    int                `json:"package_count"`
		FunctionCount   int                `json:"function_count"`
		EdgeCount       int                `json:"edge_count"`
		SCCCount        int                `json:"scc_count"`
		SelfRecursive   int                `json:"self_recursive_count"`
		DeadFuncCount   int                `json:"dead_func_count"`
		GlobalCount     int                `json:"global_count"`
		Roles           map[string]string  `json:"roles,omitempty"`
		TopRisk         []funcMetric       `json:"top_risk"`
		TopBlastRadius  []funcMetric       `json:"top_blast_radius"`
		HazardPaths     []hazardPathMetric `json:"hazard_paths,omitempty"`
		ContractMissing []string           `json:"contract_missing_in_rt,omitempty"`
	}{
		SchemaVersion:   2,
		Partitions:      files,
		PackageCount:    len(rep.Packages),
		FunctionCount:   len(allFns),
		EdgeCount:       len(ws.edges),
		SCCCount:        len(rep.SCCs),
		SelfRecursive:   rep.SelfRecursive,
		DeadFuncCount:   len(rep.DeadFuncs),
		GlobalCount:     len(ws.globals),
		Roles:           roles,
		TopRisk:         rep.TopRisk,
		TopBlastRadius:  rep.TopBlastRadius,
		HazardPaths:     rep.HazardPaths,
		ContractMissing: contractMissing,
	}
	return writeJSON("index.json", index)
}

// writeDeepGraphSections appends cross-package, SCC, blast-radius, layout, global-state,
// dead-code, and hazard-path tables to the human-readable `-graph` report.
func writeDeepGraphSections(rep graphReport, out io.Writer) {
	if len(rep.PackageDeps) > 0 {
		fmt.Fprintln(out, "\n== Cross-Package Dependency & Call Matrix ==")
		fmt.Fprintf(out, "%-22s -> %-22s %6s %8s %8s\n", "from", "to", "import", "calls", "callees")
		for _, d := range rep.PackageDeps {
			imp := "no"
			if d.Imported {
				imp = "yes"
			}
			fmt.Fprintf(out, "%-22s -> %-22s %6s %8d %8d\n", d.From, d.To, imp, d.CallEdges, d.DistinctCallees)
		}
	}
	if len(rep.TopBlastRadius) > 0 {
		fmt.Fprintln(out, "\n== Top Blast-Radius Functions (Transitive Reverse Callers) ==")
		fmt.Fprintf(out, "%6s %4s %5s %5s %s\n", "impact", "pkgs", "fanIn", "scc", "function (location)")
		for _, f := range rep.TopBlastRadius[:min(12, len(rep.TopBlastRadius))] {
			fmt.Fprintf(out, "%6d %4d %5d %5d %s.%s (%s:%d)\n",
				f.BlastRadius, f.BlastPackages, f.FanIn, f.SCCID, f.Package, f.Name, filepath.Base(f.File), f.Line)
		}
	}
	if len(rep.SCCs) > 0 || rep.SelfRecursive > 0 {
		fmt.Fprintf(out, "\n== Recursion & Strongly Connected Components (%d mutual cycles, %d self-recursive) ==\n",
			len(rep.SCCs), rep.SelfRecursive)
		for _, s := range rep.SCCs[:min(10, len(rep.SCCs))] {
			tag := ""
			if s.CrossPkg {
				tag = " [cross-pkg]"
			}
			shown := s.Members[:min(6, len(s.Members))]
			more := ""
			if len(s.Members) > 6 {
				more = fmt.Sprintf(" (+%d more)", len(s.Members)-6)
			}
			fmt.Fprintf(out, "  SCC #%d (size %d)%s: %s%s\n", s.ID, s.Size, tag, strings.Join(shown, " <-> "), more)
		}
	}
	if len(rep.HazardPaths) > 0 {
		fmt.Fprintln(out, "\n== Shortest Handler -> Hazard Call Paths ==")
		for _, hp := range rep.HazardPaths[:min(15, len(rep.HazardPaths))] {
			fmt.Fprintf(out, "  [%s] (%d hops) %s\n", hp.Kind, hp.Hops, strings.Join(hp.Chain, " -> "))
		}
	}
	var sharedMut []globalStateMetric
	for _, g := range rep.Globals {
		if g.SharedMutable {
			sharedMut = append(sharedMut, g)
		}
	}
	if len(sharedMut) > 0 {
		fmt.Fprintf(out, "\n== Shared Mutable Package Globals (%d unsynchronized of %d total) ==\n", len(sharedMut), len(rep.Globals))
		for _, g := range sharedMut[:min(12, len(sharedMut))] {
			fmt.Fprintf(out, "  %s.%s (%s, %dB): %d writers, %d readers (%s:%d)\n",
				g.Package, g.Name, g.Type, g.SizeBytes, len(g.Writers), len(g.Readers), g.File, g.Line)
		}
	}
	var wasteful []structMetric
	for _, sm := range rep.Structs {
		if sm.PaddingWaste >= 8 {
			wasteful = append(wasteful, sm)
		}
	}
	if len(wasteful) > 0 {
		slices.SortFunc(wasteful, func(a, b structMetric) int {
			if a.PaddingWaste != b.PaddingWaste {
				if b.PaddingWaste > a.PaddingWaste {
					return 1
				}
				return -1
			}
			return strings.Compare(a.Name, b.Name)
		})
		fmt.Fprintf(out, "\n== Struct Alignment Padding Savings (%d structs with >=8B waste) ==\n", len(wasteful))
		for _, sm := range wasteful[:min(10, len(wasteful))] {
			gc := "gc-scan"
			if sm.NoScan {
				gc = "noscan"
			}
			fmt.Fprintf(out, "  %s.%s: %dB -> %dB (save %dB, %d ptrs, %s) (%s:%d)\n",
				sm.Package, sm.Name, sm.SizeBytes, sm.IdealBytes, sm.PaddingWaste, sm.PointerFields, gc, filepath.Base(sm.File), sm.Line)
		}
	}
	if len(rep.DeadFuncs) > 0 {
		fmt.Fprintf(out, "\n== Unreachable Unexported Functions (%d candidates) ==\n", len(rep.DeadFuncs))
		for _, df := range rep.DeadFuncs[:min(10, len(rep.DeadFuncs))] {
			fmt.Fprintf(out, "  %s.%s (%d lines, %s:%d)\n", df.Package, df.Name, df.SLOC, df.File, df.Line)
		}
	}
}
