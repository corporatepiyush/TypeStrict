// Checks that follow paths: what is left open, unchecked, nil or unused on some way through.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"
)

// The states a tracked thing may be in; a set, since paths meet.
const (
	open     uint8 = 1 << iota // acquired, locked or unchecked
	deferred                   // will be released when the function returns
	released                   // closed or unlocked
	isNil
	notNil
	handled // the error was looked at
	unknown // could be anything: a merge with this is not certain
)

// resource is something that must be given back.
type resource struct {
	id, says string
	acquire  []string
	release  string // the method that gives it back; "" for a function that is called itself
}

var resources = []resource{
	{"file-not-closed", "a file is left open on some path", []string{"os.Open", "os.Create", "os.OpenFile", "os.CreateTemp"}, "Close"},
	{"body-not-closed", "a response body is left open on some path", []string{"http.Get", "http.Post", "http.PostForm", "http.Head", "http.Client.Do", "http.Client.Get", "http.Client.Post", "http.DefaultClient.Do"}, "Close"},
	{"rows-not-closed", "database rows are left open on some path", []string{"sql.DB.Query", "sql.DB.QueryContext", "sql.Tx.Query", "sql.Tx.QueryContext", "sql.Stmt.Query", "sql.Conn.QueryContext"}, "Close"},
	{"connection-not-closed", "a connection or listener is left open on some path", []string{"net.Dial", "net.DialTimeout", "net.Listen", "tls.Dial", "net.Dialer.DialContext"}, "Close"},
	{"ticker-not-stopped", "a ticker or timer is never stopped on some path", []string{"time.NewTicker", "time.NewTimer"}, "Stop"},
	{"cancel-not-called", "a context is never cancelled on some path, leaking it", []string{"context.WithCancel", "context.WithTimeout", "context.WithDeadline", "context.WithCancelCause"}, ""},
}

// flags are the places the path passes marked, by node and check.
func (u *unit) flags() map[ast.Node]map[string]bool {
	if u.marked != nil {
		return u.marked
	}
	u.marked = map[ast.Node]map[string]bool{}
	for _, file := range u.files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch f := n.(type) {
			case *ast.FuncDecl:
				if f.Body != nil {
					u.analyse(f, f.Type, f.Body)
				}
			case *ast.FuncLit:
				u.analyse(f, f.Type, f.Body)
			}
			return true
		})
	}
	return u.marked
}

func (u *unit) mark(n ast.Node, id string) {
	if u.marked[n] == nil {
		u.marked[n] = map[string]bool{}
	}
	u.marked[n][id] = true
}

// noReturn reports calls after which nothing else in the function runs.
func (u *unit) noReturn(c *ast.CallExpr) bool {
	return u.named(c, "panic", "os.Exit", "log.Fatal", "log.Fatalf", "log.Fatalln", "log.Panic", "log.Panicf", "runtime.Goexit", "testing.common.Fatal", "testing.common.Fatalf")
}

// local is the variable declared in a function that an expression names.
func (u *unit) local(e ast.Expr) *types.Var {
	v, ok := u.object(e).(*types.Var)
	if !ok || v.IsField() || v.Parent() == nil || v.Parent() == u.pkg.Scope() {
		return nil
	}
	return v
}

// each calls f for every node that runs as part of this one, not inside literals.
func each(n ast.Node, f func(ast.Node)) {
	if r, ok := n.(*ast.RangeStmt); ok {
		n = r.X
	}
	ast.Inspect(n, func(m ast.Node) bool {
		if _, literal := m.(*ast.FuncLit); literal {
			return false
		}
		if m != nil {
			f(m)
		}
		return true
	})
}

// transfersResource reports whether passing a tracked resource as argument argIdx of call
// hands off closing/stopping responsibility (as opposed to borrowing it for reading/logging).
func (u *unit) transfersResource(call *ast.CallExpr, argIdx int, res *resource) bool {
	if callee := u.callee(call); callee != nil {
		to := u.summary[callee]
		return to == nil || argIdx >= len(to.params) || to.params[argIdx] != 0
	}
	t := u.typeOf(call.Fun)
	if t == nil {
		return false
	}
	sig, ok := t.Underlying().(*types.Signature)
	if !ok {
		return false
	}
	params := sig.Params()
	if params.Len() == 0 {
		return false
	}
	var pt types.Type
	if sig.Variadic() && argIdx >= params.Len()-1 {
		last := params.At(params.Len() - 1).Type()
		if call.Ellipsis == token.NoPos {
			if sl, ok := last.Underlying().(*types.Slice); ok {
				pt = sl.Elem()
			}
		} else {
			pt = last
		}
	} else if argIdx < params.Len() {
		pt = params.At(argIdx).Type()
	}
	if pt == nil {
		return false
	}
	if iface, isIface := pt.Underlying().(*types.Interface); isIface {
		if res.release == "" {
			// CancelFunc passed to `any` (e.g. fmt.Println) is a borrow, not a transfer.
			return iface.NumMethods() > 0
		}
		// Interfaces lacking Close/Stop (io.Reader, io.Writer, io.ReaderAt, any, ...)
		// cannot release the handle via their static type and therefore borrow it.
		return types.NewMethodSet(pt).Lookup(nil, res.release) != nil
	}
	return true
}

// methodOn splits `x.M(...)` into x and M.
func methodOn(c *ast.CallExpr) (ast.Expr, string) {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, ""
	}
	return s.X, s.Sel.Name
}

func (u *unit) analyse(node ast.Node, signature *ast.FuncType, body *ast.BlockStmt) {
	g := buildGraph(body, u.noReturn)
	// Compute escaped variables and entry-reachability ONCE per function rather than
	// re-walking the AST and CFG across resourcePaths, nilPaths, structure, and unused.
	captured := u.escaped(node)
	live := g.reachable(g.entry, nil)
	u.structure(g, live)
	u.resourcePaths(g, captured)
	u.lockPaths(g)
	u.errorPaths(g, signature)
	u.nilPaths(g, signature, captured)
	u.afterPaths(g)
	u.unused(g, node, signature, captured, live)
	u.taintPaths(g)
}

// structure checks what the shape of the graph alone says about loops and dead code.
func (u *unit) structure(g *graph, live []bool) {
	for _, x := range g.blocks {
		if !live[x.index] && len(x.nodes) > 0 {
			u.mark(x.nodes[0], "unreachable-code")
		}
	}
	for _, l := range g.loops {
		if !live[l.head.index] {
			continue
		}
		body := g.reachable(l.body, l.head)
		turns := false
		for _, x := range g.blocks {
			if !body[x.index] {
				continue
			}
			for _, e := range x.succs {
				turns = turns || e.to == l.head
			}
		}
		if _, counted := l.stmt.(*ast.ForStmt); counted && !turns && live[l.body.index] {
			u.mark(l.stmt, "loop-runs-once")
		}
		// from the head, is there any way out at all
		after := g.reachable(l.head, nil)
		if !after[g.exit.index] && !after[g.abort.index] {
			u.mark(l.stmt, "loop-never-ends")
		}
		f, ok := l.stmt.(*ast.ForStmt)
		if !ok || f.Cond == nil || contains(f.Cond, func(n ast.Node) bool { _, c := n.(*ast.CallExpr); return c }) {
			continue
		}
		changed := u.assigned(f)
		fixed := true
		ast.Inspect(f.Cond, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				if v, ok := u.info.Uses[x].(*types.Var); ok {
					fixed = fixed && u.local(x) == v && !changed[v]
				}
			case *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr, *ast.UnaryExpr:
				fixed = false
			}
			return true
		})
		leaves := contains(f.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ReturnStmt:
				return true
			case *ast.BranchStmt:
				return x.Tok == token.BREAK || x.Tok == token.GOTO
			case *ast.CallExpr:
				return u.noReturn(x)
			}
			return false
		})
		if fixed && !leaves && !contains(f.Body, func(n ast.Node) bool { _, lit := n.(*ast.FuncLit); return lit }) {
			u.mark(f, "condition-never-changes")
		}
	}
}

// resourcePaths follows what is acquired until it is given back or handed on.
func (u *unit) resourcePaths(g *graph, captured variables) {
	type held struct {
		kind   *resource
		at     ast.Node
		errVar types.Object
	}
	acquired := map[types.Object]held{}
	// find acquisitions first: `x, err := os.Open(...)`
	for _, x := range g.blocks {
		for _, n := range x.nodes {
			a, ok := n.(*ast.AssignStmt)
			if !ok || len(a.Rhs) != 1 {
				continue
			}
			c, ok := a.Rhs[0].(*ast.CallExpr)
			if !ok {
				continue
			}
			for i := range resources {
				r := &resources[i]
				// a listed function, or one of ours that hands back what such a one opened
				through := u.summary[u.callee(c)]
				if !u.named(c, r.acquire...) && (through == nil || through.opens != r) {
					continue
				}
				at := 0
				if r.release == "" {
					at = 1 // the cancel function is the second result
				}
				if at >= len(a.Lhs) {
					continue
				}
				if id, ok := a.Lhs[at].(*ast.Ident); ok && id.Name == "_" && r.release == "" {
					u.mark(a, r.id)
					continue
				}
				v := u.local(a.Lhs[at])
				if v == nil || captured[v] && r.release != "" {
					continue
				}
				h := held{kind: r, at: a}
				if r.release != "" && len(a.Lhs) == 2 {
					h.errVar = u.object(a.Lhs[1])
				}
				acquired[v] = h
			}
		}
	}
	if len(acquired) == 0 {
		return
	}
	// other holds the second names of what was opened: `g := f`, declared once and never
	// assigned again, is f, and closing either closes both
	other, naming := map[types.Object]types.Object{}, map[ast.Node]bool{}
	for _, x := range g.blocks {
		for _, n := range x.nodes {
			a, ok := n.(*ast.AssignStmt)
			if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			from, to := u.object(a.Rhs[0]), u.local(a.Lhs[0])
			if of, ok := other[from]; ok {
				from = of
			}
			if _, ok := acquired[from]; ok && to != nil && !captured[to] && u.assignedOnce(to) {
				other[to], naming[a] = from, true
			}
		}
	}
	// same is the tracked variable a name stands for
	same := func(o types.Object) types.Object {
		if of, ok := other[o]; ok {
			return of
		}
		return o
	}
	// root is the tracked variable under `v` or `v.Body`
	root := func(e ast.Expr) types.Object {
		if s, ok := e.(*ast.SelectorExpr); ok && s.Sel.Name == "Body" {
			e = s.X
		}
		if o := same(u.object(e)); o != nil {
			if _, ok := acquired[o]; ok {
				return o
			}
		}
		return nil
	}
	transfer := func(now facts, n ast.Node) {
		if a, ok := n.(*ast.AssignStmt); ok {
			for v, h := range acquired {
				if h.at == a {
					now[v] = open
				}
			}
		}
		_, later := n.(*ast.DeferStmt)
		give := func(o types.Object) {
			if later {
				now[o] |= deferred
				now[o] &^= open
			} else {
				now[o] = released
			}
		}
		// a deferred literal releases too
		walk := each
		if later {
			walk = func(n ast.Node, f func(ast.Node)) {
				ast.Inspect(n, func(m ast.Node) bool {
					if m != nil {
						f(m)
					}
					return true
				})
			}
		}
		walk(n, func(m ast.Node) {
			switch x := m.(type) {
			case *ast.CallExpr:
				recv, method := methodOn(x)
				if recv != nil {
					if o := root(recv); o != nil {
						if method == acquired[o].kind.release {
							give(o)
						}
						return
					}
				}
				if o := root(x.Fun); o != nil {
					give(o) // the cancel function itself
				}
				for i, arg := range x.Args {
					// Passing a resource to one of our own functions transfers ownership only if
					// its summary says it closes or keeps that parameter. Passing to an external
					// function (e.g. io.ReadAll, bufio.NewScanner, json.NewDecoder, fmt.Fprintln)
					// is a borrow unless the parameter's static type can actually release/keep the
					// resource (e.g. a concrete handle, io.Closer/net.Conn, or cancel func — NOT
					// an interface like io.Reader, io.Writer, or any that lacks the release method).
					if o := same(u.object(arg)); o != nil {
						if h, ok := acquired[o]; ok {
							if u.transfersResource(x, i, h.kind) {
								now[o] = released
							}
						}
					}
				}
			case *ast.ReturnStmt:
				for _, r := range x.Results {
					if o := root(r); o != nil {
						now[o] = released
					}
				}
			case *ast.AssignStmt:
				if naming[x] {
					return // a second name, not a handing over
				}
				for _, r := range x.Rhs {
					if o := root(r); o != nil {
						now[o] = released
					}
				}
			case *ast.CompositeLit:
				for _, e := range x.Elts {
					if kv, ok := e.(*ast.KeyValueExpr); ok {
						e = kv.Value
					}
					if o := root(e); o != nil {
						now[o] = released
					}
				}
			case *ast.SendStmt:
				if o := root(x.Value); o != nil {
					now[o] = released
				}
			}
		})
	}
	refine := func(now facts, cond ast.Expr, truth bool) {
		// `os.IsNotExist(err)` and `errors.Is(err, ...)` holding says the error is there, too
		if c, ok := cond.(*ast.CallExpr); ok && truth && len(c.Args) > 0 {
			if slices.Contains([]string{"os.IsNotExist", "os.IsExist", "os.IsPermission", "os.IsTimeout", "errors.Is", "errors.As"}, text(c.Fun)) {
				for v, h := range acquired {
					if o := u.object(c.Args[0]); o != nil && o == h.errVar {
						now[v] = 0
					}
				}
			}
			return
		}
		b, ok := cond.(*ast.BinaryExpr)
		if !ok || b.Op != token.NEQ && b.Op != token.EQL || text(b.Y) != "nil" {
			return
		}
		failed := (b.Op == token.NEQ) == truth
		for v, h := range acquired {
			// with a non-nil error there is nothing to release; a nil resource neither
			if o := u.object(b.X); o != nil && (failed && o == h.errVar || !failed && o == v) {
				now[v] = 0
			}
		}
	}
	in := g.forward(transfer, refine)
	exitFacts := in.at(g.exit)
	for v, h := range acquired {
		if exitFacts[v]&open != 0 {
			u.mark(h.at, h.kind.id)
		}
	}
	// use after it was closed on every path
	g.replay(in, func(now facts, n ast.Node) {
		each(n, func(m ast.Node) {
			c, ok := m.(*ast.CallExpr)
			if !ok {
				return
			}
			if recv, method := methodOn(c); recv != nil && slices.Contains([]string{"Read", "Write", "WriteString", "Seek", "Next", "Scan", "Accept", "ReadString"}, method) {
				if o := root(recv); o != nil && now[o] == released {
					u.mark(c, "use-after-close")
				}
			}
		})
		transfer(now, n)
	})
}

// The states of a mutex. Whether an unlock is deferred is part of the state: after
// `defer mu.Unlock()` the mutex may still be unlocked and locked again by hand.
const (
	held uint8 = 1 << iota
	heldDeferred
	free
	freeDeferred
)

// locking, unlocking and deferring take each state a mutex may be in to the next.
func locking(s uint8) (next uint8) {
	if s&(heldDeferred|freeDeferred) != 0 {
		next |= heldDeferred
	}
	if s == 0 || s&(held|free) != 0 {
		next |= held
	}
	return next
}

func unlocking(s uint8) (next uint8) {
	if s&(heldDeferred|freeDeferred) != 0 {
		next |= freeDeferred
	}
	if s == 0 || s&(held|free) != 0 {
		next |= free
	}
	return next
}

func deferring(s uint8) (next uint8) {
	if s&(held|heldDeferred) != 0 {
		next |= heldDeferred
	}
	if s == 0 || s&(free|freeDeferred) != 0 {
		next |= freeDeferred
	}
	return next
}

// cannotWait reports a send or receive that is an arm of a select with a default.
func (u *unit) cannotWait(n ast.Node) bool {
	for p := n; p != nil; p = u.parent[p] {
		switch c := u.parent[p].(type) {
		case *ast.CommClause:
			arms, ok := u.parent[c].(*ast.BlockStmt)
			return ok && ast.Node(c.Comm) == p && slices.ContainsFunc(arms.List, func(s ast.Stmt) bool {
				return s.(*ast.CommClause).Comm == nil
			})
		case *ast.BlockStmt, *ast.FuncLit:
			return false
		}
	}
	return false
}

// lockPaths follows each mutex by the expression that names it.
func (u *unit) lockPaths(g *graph) {
	type mutex struct{ key, kind string }
	at := map[mutex]ast.Node{}
	operation := func(c *ast.CallExpr) (mutex, string) {
		recv, method := methodOn(c)
		if recv == nil || !u.named(c, "sync.Mutex.", "sync.RWMutex.") {
			return mutex{}, ""
		}
		kind := "write"
		if strings.HasPrefix(method, "R") {
			kind, method = "read", method[1:]
		}
		return mutex{text(recv), kind}, method
	}
	for _, x := range g.blocks {
		for _, n := range x.nodes {
			each(n, func(m ast.Node) {
				if c, ok := m.(*ast.CallExpr); ok {
					if key, method := operation(c); method == "Lock" {
						if _, ok := at[key]; !ok {
							at[key] = c
						}
					}
				}
			})
		}
	}
	if len(at) == 0 {
		return
	}
	anyHeld := func(now facts) bool {
		for key := range at {
			if now[key]&(held|heldDeferred) != 0 {
				return true
			}
		}
		return false
	}
	run := func(now facts, n ast.Node, report bool) {
		if d, ok := n.(*ast.DeferStmt); ok {
			ast.Inspect(d, func(m ast.Node) bool {
				if c, ok := m.(*ast.CallExpr); ok {
					if key, method := operation(c); method == "Unlock" {
						now[key] = deferring(now[key])
					}
				}
				return true
			})
			return
		}
		each(n, func(m ast.Node) {
			switch x := m.(type) {
			case *ast.CallExpr:
				key, method := operation(x)
				switch method {
				case "Lock":
					if report && key.kind == "write" && now[key]&(held|heldDeferred) != 0 {
						u.mark(x, "locked-twice")
					}
					now[key] = locking(now[key])
				case "Unlock":
					now[key] = unlocking(now[key])
				case "":
					if report && anyHeld(now) {
						if u.named(x, "time.Sleep", "sync.WaitGroup.Wait", "http.Get", "http.Post", "http.Client.Do") {
							u.mark(x, "blocking-while-locked")
						}
						if u.cg != nil {
							if u.cg.callDoesTransitiveIO(x) {
								u.mark(x, "lock-held-across-io")
							}
							if u.cg.isDynamicCall(x) && !u.cg.isBenignStdlibInterfaceCall(x) {
								u.mark(x, "lock-held-across-dynamic")
							}
						}
					}
				}
			case *ast.SendStmt:
				if report && anyHeld(now) && !u.cannotWait(x) {
					u.mark(x, "blocking-while-locked")
				}
			case *ast.UnaryExpr:
				if report && x.Op == token.ARROW && anyHeld(now) && !u.cannotWait(x) {
					u.mark(x, "blocking-while-locked")
				}
			}
		})
	}
	in := g.forward(func(now facts, n ast.Node) { run(now, n, false) }, nil)
	g.replay(in, func(now facts, n ast.Node) { run(now, n, true) })
	exitFacts := in.at(g.exit)
	for key, c := range at {
		// a lock a function takes and never releases at all is one it hands to its caller
		unlocks := false
		for _, x := range g.blocks {
			for _, n := range x.nodes {
				ast.Inspect(n, func(m ast.Node) bool {
					if call, ok := m.(*ast.CallExpr); ok {
						k, method := operation(call)
						unlocks = unlocks || k == key && method == "Unlock"
					}
					return true
				})
			}
		}
		if unlocks && exitFacts[key]&held != 0 {
			u.mark(c, "lock-not-released")
		}
	}
}

// errorType reports the built-in error interface.
func errorType(t types.Type) bool { return isError(t) }

// errorPaths follows each error from the call that made it to where it is looked at.
func (u *unit) errorPaths(g *graph, signature *ast.FuncType) {
	isErr := func(e ast.Expr) types.Object {
		if v := u.local(e); v != nil && errorType(v.Type()) {
			return v
		}
		return nil
	}
	// Fast pre-filter: skip CFG forward dataflow entirely when the function has no local
	// error parameter, named result, or assignment (saves ~60-80% on pure/numeric code).
	hasLocalErr := false
	checkFieldList := func(fl *ast.FieldList) {
		if fl == nil || hasLocalErr {
			return
		}
		for _, field := range fl.List {
			if t := u.typeOf(field.Type); t != nil && errorType(t) {
				for _, name := range field.Names {
					if isErr(name) != nil {
						hasLocalErr = true
						return
					}
				}
			}
		}
	}
	checkFieldList(signature.Params)
	checkFieldList(signature.Results)
	for _, b := range g.blocks {
		if hasLocalErr {
			break
		}
		for _, n := range b.nodes {
			if a, ok := n.(*ast.AssignStmt); ok {
				for _, l := range a.Lhs {
					if isErr(l) != nil {
						hasLocalErr = true
						break
					}
				}
			}
			if hasLocalErr {
				break
			}
		}
	}
	if !hasLocalErr {
		return
	}
	named := map[types.Object]bool{}
	errorResult := -1
	if signature.Results != nil {
		i := 0
		for _, field := range signature.Results.List {
			if t := u.typeOf(field.Type); t != nil && errorType(t) {
				errorResult = i + max(0, len(field.Names)-1)
			}
			for _, name := range field.Names {
				named[u.info.Defs[name]] = true
			}
			i += max(1, len(field.Names))
		}
	}
	paired := map[types.Object][]types.Object{} // the values that came with each error
	run := func(now facts, n ast.Node, report bool) {
		if d, ok := n.(*ast.DeferStmt); ok && report {
			if recv, _ := methodOn(d.Call); recv != nil {
				for err, values := range paired {
					if now[err]&open != 0 && slices.Contains(values, u.object(ast.Unparen(recv))) {
						u.mark(d, "defer-before-error-check")
					}
				}
			}
		}
		// Zero-allocation read check of tracked error variables in n (replaces u.effect(n)
		// which previously allocated 2 maps per node on every forward iteration).
		var lhsBuf [4]*ast.Ident
		lhsIdents := lhsBuf[:0]
		scanNode := n
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok == token.ASSIGN || x.Tok == token.DEFINE {
				for _, l := range x.Lhs {
					if id, ok := ast.Unparen(l).(*ast.Ident); ok && u.object(id) != nil {
						lhsIdents = append(lhsIdents, id)
					}
				}
			}
		case *ast.DeclStmt:
			if d, ok := x.Decl.(*ast.GenDecl); ok {
				for _, spec := range d.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok {
						for _, name := range v.Names {
							if u.object(name) != nil {
								lhsIdents = append(lhsIdents, name)
							}
						}
					}
				}
			}
		case *ast.RangeStmt:
			if id, ok := ast.Unparen(x.Key).(*ast.Ident); ok && u.object(id) != nil {
				lhsIdents = append(lhsIdents, id)
			}
			if id, ok := ast.Unparen(x.Value).(*ast.Ident); ok && u.object(id) != nil {
				lhsIdents = append(lhsIdents, id)
			}
			scanNode = x.X
		}
		var errReadBuf [4]types.Object
		errReads := errReadBuf[:0]
		if len(now) > 0 && scanNode != nil {
			ast.Inspect(scanNode, func(m ast.Node) bool {
				id, ok := m.(*ast.Ident)
				if !ok {
					return true
				}
				for _, w := range lhsIdents {
					if w == id {
						return true
					}
				}
				if v, ok := u.info.Uses[id].(*types.Var); ok && now[v]&(open|notNil) != 0 {
					errReads = append(errReads, v)
				}
				return true
			})
		}
		if report && len(paired) > 0 {
			for err, values := range paired {
				if now[err]&open != 0 && !slices.Contains(errReads, err) {
					each(n, func(m ast.Node) {
						var followed ast.Expr
						switch x := m.(type) {
						case *ast.StarExpr:
							followed = x.X
						case *ast.SelectorExpr:
							if s := u.info.Selections[x]; s != nil && s.Kind() == types.FieldVal {
								followed = x.X
							}
						}
						if followed != nil && u.object(followed) != nil && slices.Contains(values, u.object(followed)) {
							u.mark(n, "used-before-error-check")
						}
					})
				}
			}
		}
		for _, o := range errReads {
			if now[o]&(open|notNil) != 0 {
				now[o] = now[o]&^open | handled
			}
		}
		if r, ok := n.(*ast.ReturnStmt); ok {
			if report && errorResult >= 0 && errorResult < len(r.Results) && text(r.Results[errorResult]) == "nil" {
				for key, state := range now {
					if o, ok := key.(types.Object); ok && errorType(o.Type()) && state&notNil != 0 && state&handled == 0 {
						u.mark(r, "nil-returned-on-failure")
					}
				}
			}
			if len(r.Results) == 0 {
				for o := range named {
					now[o] = 0
				}
			}
			return
		}
		a, ok := n.(*ast.AssignStmt)
		if !ok {
			return
		}
		var fromCall bool
		if len(a.Rhs) == 1 {
			_, fromCall = a.Rhs[0].(*ast.CallExpr)
		}
		for _, l := range a.Lhs {
			err := isErr(l)
			if err == nil {
				continue
			}
			if report && now[err]&open != 0 {
				u.mark(a, "error-overwritten")
			}
			now[err] = 0
			if fromCall && !named[err] {
				now[err] = open
				var values []types.Object
				for _, other := range a.Lhs {
					if o := u.object(other); o != nil && o != err && o.Type() != nil && nilable(o.Type()) {
						values = append(values, o)
					}
				}
				paired[err] = values
			}
		}
	}
	refine := func(now facts, cond ast.Expr, truth bool) {
		b, ok := cond.(*ast.BinaryExpr)
		if !ok || b.Op != token.NEQ && b.Op != token.EQL || text(b.Y) != "nil" {
			return
		}
		if err := isErr(b.X); err != nil && (b.Op == token.NEQ) == truth {
			now[err] = notNil
		} else if err != nil {
			now[err] = handled
		}
	}
	in := g.forward(func(now facts, n ast.Node) { run(now, n, false) }, refine)
	g.replay(in, func(now facts, n ast.Node) { run(now, n, true) })
}

// nilPaths follows pointers and maps that may be nil on the way to a use.
func (u *unit) nilPaths(g *graph, signature *ast.FuncType, captured variables) {
	track := func(e ast.Expr) types.Object {
		if v := u.local(e); v != nil && nilable(v.Type()) && !captured[v] {
			return v
		}
		return nil
	}
	// Fast pre-filter: skip CFG forward dataflow when the function has no non-escaped
	// local pointer or map parameter, named result, declaration, or assignment.
	hasNilable := false
	checkNilFields := func(fl *ast.FieldList) {
		if fl == nil || hasNilable {
			return
		}
		for _, field := range fl.List {
			for _, name := range field.Names {
				if track(name) != nil {
					hasNilable = true
					return
				}
			}
		}
	}
	checkNilFields(signature.Params)
	checkNilFields(signature.Results)
	for _, b := range g.blocks {
		if hasNilable {
			break
		}
		for _, n := range b.nodes {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, l := range x.Lhs {
					if track(l) != nil {
						hasNilable = true
						break
					}
				}
			case *ast.DeclStmt:
				if d, ok := x.Decl.(*ast.GenDecl); ok {
					for _, spec := range d.Specs {
						if v, ok := spec.(*ast.ValueSpec); ok {
							for _, name := range v.Names {
								if track(name) != nil {
									hasNilable = true
									break
								}
							}
						}
					}
				}
			}
			if hasNilable {
				break
			}
		}
	}
	if !hasNilable {
		return
	}
	var interfaceResult []bool
	if signature.Results != nil {
		for _, field := range signature.Results.List {
			t := u.typeOf(field.Type)
			for range max(1, len(field.Names)) {
				interfaceResult = append(interfaceResult, t != nil && types.IsInterface(t))
			}
		}
	}
	run := func(now facts, n ast.Node, report bool) {
		use := func(at ast.Node, o types.Object, id string) {
			// certain only when nil is the one state; "some path" only when a path gave a value
			if report && o != nil && now[o] == isNil {
				u.mark(at, id)
			} else if report && o != nil && now[o] == isNil|notNil {
				u.mark(at, "nil-on-some-path")
			}
		}
		each(n, func(m ast.Node) {
			switch x := m.(type) {
			case *ast.StarExpr:
				use(x, track(x.X), "nil-dereference")
			case *ast.SelectorExpr:
				if s := u.info.Selections[x]; s != nil && s.Kind() == types.FieldVal {
					if o := track(x.X); o != nil {
						if _, p := o.Type().Underlying().(*types.Pointer); p {
							use(x, o, "nil-dereference")
						}
					}
				}
			case *ast.AssignStmt:
				for _, l := range x.Lhs {
					if i, ok := l.(*ast.IndexExpr); ok {
						if o := track(i.X); o != nil {
							if _, isMap := o.Type().Underlying().(*types.Map); isMap {
								use(x, o, "nil-map-write")
							}
						}
					}
				}
			case *ast.ReturnStmt:
				for i, r := range x.Results {
					if o := track(r); o != nil && i < len(interfaceResult) && interfaceResult[i] && now[o]&isNil != 0 {
						if _, p := o.Type().Underlying().(*types.Pointer); p && report {
							u.mark(x, "typed-nil-interface")
						}
					}
				}
			}
		})
		set := func(o types.Object, value ast.Expr) {
			switch {
			case value == nil || text(value) == "nil":
				now[o] = isNil
			default:
				switch v := ast.Unparen(value).(type) {
				case *ast.UnaryExpr:
					if v.Op == token.AND {
						now[o] = notNil
					} else {
						now[o] = unknown
					}
				case *ast.CompositeLit:
					now[o] = notNil
				case *ast.CallExpr:
					if u.named(v, "make", "new") {
						now[o] = notNil
					} else {
						now[o] = unknown
					}
				default:
					now[o] = unknown
				}
			}
		}
		switch x := n.(type) {
		case *ast.RangeStmt:
			for _, e := range []ast.Expr{x.Key, x.Value} {
				if o := track(e); e != nil && o != nil {
					now[o] = unknown
				}
			}
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				if o := track(l); o != nil {
					if len(x.Lhs) == len(x.Rhs) {
						set(o, x.Rhs[i])
					} else {
						now[o] = unknown
					}
				}
			}
		case *ast.DeclStmt:
			if d, ok := x.Decl.(*ast.GenDecl); ok {
				for _, spec := range d.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok {
						for i, name := range v.Names {
							if o := track(name); o != nil {
								if i < len(v.Values) {
									set(o, v.Values[i])
								} else if len(v.Values) == 0 {
									now[o] = isNil
								}
							}
						}
					}
				}
			}
		}
	}
	refine := func(now facts, cond ast.Expr, truth bool) {
		b, ok := cond.(*ast.BinaryExpr)
		if !ok || b.Op != token.NEQ && b.Op != token.EQL || text(b.Y) != "nil" {
			return
		}
		if o := track(b.X); o != nil {
			if (b.Op == token.NEQ) == truth {
				now[o] = notNil
			} else {
				now[o] = isNil
			}
		}
	}
	in := g.forward(func(now facts, n ast.Node) { run(now, n, false) }, refine)
	g.replay(in, func(now facts, n ast.Node) { run(now, n, true) })
}

// forget drops what was known of anything whose name mentions this variable.
func forget(now facts, name string) {
	for key := range now {
		if s, ok := key.(string); ok && slices.Contains(strings.FieldsFunc(s, func(r rune) bool {
			return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}), name) {
			delete(now, key)
		}
	}
}

// nilable reports types whose zero value fails when used.
func nilable(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Map:
		return true
	}
	return false
}

// afterPaths finds what must not follow something on the same path.
func (u *unit) afterPaths(g *graph) {
	// Fast pre-filter: afterPaths only tracks close(ch) and http.Error/NotFound/Redirect.
	// Skipping functions without any of these eliminates ~99% of afterPaths forward runs
	// and hundreds of thousands of types.ExprString allocations.
	hasTrigger := false
	for _, b := range g.blocks {
		for _, n := range b.nodes {
			if _, later := n.(*ast.DeferStmt); later {
				continue
			}
			each(n, func(m ast.Node) {
				if hasTrigger {
					return
				}
				if c, ok := m.(*ast.CallExpr); ok && u.named(c, "close", "http.Error", "http.NotFound", "http.Redirect") {
					hasTrigger = true
				}
			})
			if hasTrigger {
				break
			}
		}
		if hasTrigger {
			break
		}
	}
	if !hasTrigger {
		return
	}
	run := func(now facts, n ast.Node, report bool) {
		if _, later := n.(*ast.DeferStmt); later {
			return
		}
		// what a variable names changes when it does, and with it `v.ch` and `chans[i]`
		changed := written(n)
		switch x := n.(type) {
		case *ast.AssignStmt:
			changed = x.Lhs
		case *ast.RangeStmt:
			changed = []ast.Expr{x.Key, x.Value}
		}
		for _, e := range changed {
			if id, ok := e.(*ast.Ident); ok {
				forget(now, id.Name)
			}
		}
		each(n, func(m ast.Node) {
			switch x := m.(type) {
			case *ast.CallExpr:
				if u.named(x, "close") && len(x.Args) == 1 {
					key := "chan:" + text(x.Args[0])
					if report && now[key]&released != 0 {
						u.mark(x, "closed-twice")
					}
					now[key] |= released
					return
				}
				if u.named(x, "http.Error", "http.NotFound", "http.Redirect") && len(x.Args) > 0 {
					now["response:"+text(x.Args[0])] |= released
					return
				}
				for _, arg := range x.Args {
					if key := "response:" + text(arg); report && now[key]&released != 0 {
						u.mark(x, "write-after-http-error")
					}
				}
				if recv, method := methodOn(x); recv != nil && (method == "Write" || method == "WriteHeader") {
					if report && now["response:"+text(recv)]&released != 0 {
						u.mark(x, "write-after-http-error")
					}
				}
			case *ast.SendStmt:
				if report && now["chan:"+text(x.Chan)]&released != 0 {
					u.mark(x, "send-after-close")
				}
			}
		})
	}
	in := g.forward(func(now facts, n ast.Node) { run(now, n, false) }, nil)
	g.replay(in, func(now facts, n ast.Node) { run(now, n, true) })
}

// unused runs liveness: a value written and not read on any path was computed for nothing,
// and a copy of a value not read again could have been the value itself.
func (u *unit) unused(g *graph, function ast.Node, signature *ast.FuncType, captured variables, live []bool) {
	named := map[types.Object]bool{}
	if signature.Results != nil {
		for _, field := range signature.Results.List {
			for _, name := range field.Names {
				named[u.info.Defs[name]] = true
			}
		}
	}
	after := u.liveness(g)
	for _, x := range g.blocks {
		if !live[x.index] {
			continue
		}
		for _, n := range x.nodes {
			if a, ok := n.(*ast.AssignStmt); ok && (a.Tok == token.ASSIGN || a.Tok == token.DEFINE) {
				for i, l := range a.Lhs {
					v := u.local(l)
					if v == nil || captured[v] || named[v] || after.live(n, v) || v.Pos() < function.Pos() {
						continue
					}
					if errorType(v.Type()) {
						// an error some path reads is fine; one no path reads was never checked
						if len(a.Rhs) == 1 && len(u.reads(v)) > 0 {
							if _, call := a.Rhs[0].(*ast.CallExpr); call {
								u.mark(a, "error-never-read")
							}
						}
						continue
					}
					// `x := 0` or `p := nil` before a later assignment is only a declaration
					if len(a.Lhs) == len(a.Rhs) && (u.value(a.Rhs[i]) != nil || text(a.Rhs[i]) == "nil") {
						continue
					}
					if len(a.Rhs) == 1 && u.named(a.Rhs[0], "append") {
						u.mark(a, "append-never-read")
					} else if len(a.Lhs) == 1 && len(u.reads(v)) > 0 {
						u.mark(a, "value-never-used")
					}
				}
			}
			each(n, func(m ast.Node) {
				c, ok := m.(*ast.CallExpr)
				if !ok || !u.named(c, copying...) {
					return
				}
				var from ast.Expr
				if recv := receiver(c); recv != nil && u.named(c, "rt.List.") {
					from = recv
				} else if len(c.Args) > 0 {
					from = c.Args[0]
				}
				if from == nil {
					return
				}
				o := u.wrapped(from)
				v, ok := o.(*types.Var)
				// only what this function made: a parameter may be held by the caller
				if ok && !captured[v] && !after.live(n, v) && u.definition(v) != nil && u.named(u.definition(v), "make", "append", "slices.Clone", "rt.List.Clone", "rt.List.Map", "rt.Enumerate") {
					u.mark(c, "copy-of-dead-value")
				}
			})
		}
	}
}

// pathCheck registers a check decided by the path passes.
func pathCheck(group, id, says string) {
	checks = append(checks, &check{group: group, id: id, says: says, marked: true})
}

func init() {
	for i := range resources {
		pathCheck("path", resources[i].id, resources[i].says)
	}
	pathCheck("path", "use-after-close", "used after it was closed on every path")
	pathCheck("path", "locked-twice", "a mutex locked while already held: deadlock")
	pathCheck("path", "lock-not-released", "some path returns with the mutex still locked")
	pathCheck("path", "blocking-while-locked", "waiting on a channel, network or timer with a lock held")
	pathCheck("path", "error-never-read", "no path looks at this error before it is replaced or lost")
	pathCheck("path", "error-overwritten", "an error replaced before anything looked at it")
	pathCheck("path", "used-before-error-check", "a result used before its error was checked")
	pathCheck("path", "defer-before-error-check", "deferred on a value whose error is not yet checked")
	pathCheck("path", "nil-returned-on-failure", "returns a nil error on the path where one occurred")
	pathCheck("path", "nil-dereference", "nil on every path that gets here")
	pathCheck("path", "nil-on-some-path", "nil on at least one path that gets here")
	pathCheck("path", "nil-map-write", "writes to a map that was never made")
	pathCheck("path", "typed-nil-interface", "a nil pointer returned as an interface is not nil")
	pathCheck("path", "closed-twice", "a channel closed again on the same path: panic")
	pathCheck("path", "send-after-close", "a send on a channel closed earlier on the path: panic")
	pathCheck("path", "write-after-http-error", "the handler goes on writing after replying with an error")
	pathCheck("path", "value-never-used", "no path reads this value before it is replaced or lost")
	pathCheck("path", "append-never-read", "appended to a slice nothing reads afterwards")
	pathCheck("path", "copy-of-dead-value", "a copy of a value nothing reads afterwards: work in place")
	pathCheck("path", "unreachable-code", "no path gets here")
	pathCheck("path", "loop-runs-once", "the loop always leaves before a second turn")
	pathCheck("path", "loop-never-ends", "no path leaves this loop")
	pathCheck("path", "condition-never-changes", "nothing in the loop changes what its condition reads")
}
