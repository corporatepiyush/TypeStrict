// Interprocedural AST, concurrency, handler-reachability, security, and hygiene checks
// ported from codegraph_go.go and upgraded with go/types, CFG, and resolved call-graph precision.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// isUnsafePointerConv reports unsafe.Pointer(uintptr(...)) or uintptr(unsafe.Pointer(...))
// pointer arithmetic / integer-to-pointer conversions (gosec G103), ignoring compile-time
// safe unsafe.Sizeof / unsafe.Alignof / unsafe.Offsetof.
func isUnsafePointerConv(u *unit, c *ast.CallExpr) bool {
	if len(c.Args) != 1 || !u.info.Types[c.Fun].IsType() {
		return false
	}
	to := u.typeOf(c)
	from := u.typeOf(c.Args[0])
	if to == nil || from == nil {
		return false
	}
	toB, toBasic := to.Underlying().(*types.Basic)
	fromB, fromBasic := from.Underlying().(*types.Basic)
	// unsafe.Pointer(uintptr_expr)
	if toBasic && toB.Kind() == types.UnsafePointer && fromBasic && fromB.Kind() == types.Uintptr {
		return true
	}
	// uintptr(unsafe.Pointer(...)) when used in arithmetic (`+`, `-`, `&`, `|`, `^`)
	if toBasic && toB.Kind() == types.Uintptr && fromBasic && fromB.Kind() == types.UnsafePointer {
		if _, isBin := u.parent[c].(*ast.BinaryExpr); isBin {
			return true
		}
	}
	return false
}

// isErrgroupType reports golang.org/x/sync/errgroup.Group or any struct providing the
// errgroup contract (`Go(func() error)` and `Wait() error`).
func isErrgroupType(t types.Type) bool {
	if t == nil {
		return false
	}
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	if named.Obj().Pkg() != nil && strings.HasSuffix(named.Obj().Pkg().Path(), "/errgroup") && named.Obj().Name() == "Group" {
		return true
	}
	if _, isStruct := named.Underlying().(*types.Struct); !isStruct {
		return false
	}
	goObj, _, _ := types.LookupFieldOrMethod(named, true, named.Obj().Pkg(), "Go")
	waitObj, _, _ := types.LookupFieldOrMethod(named, true, named.Obj().Pkg(), "Wait")
	goFn, okGo := goObj.(*types.Func)
	waitFn, okWait := waitObj.(*types.Func)
	if !okGo || !okWait {
		return false
	}
	gs, ws := goFn.Signature(), waitFn.Signature()
	if gs.Params().Len() != 1 || ws.Params().Len() != 0 || ws.Results().Len() != 1 || !isError(ws.Results().At(0).Type()) {
		return false
	}
	cb, okCB := gs.Params().At(0).Type().Underlying().(*types.Signature)
	return okCB && cb.Params().Len() == 0 && cb.Results().Len() == 1 && isError(cb.Results().At(0).Type())
}

// isWaitGroupType reports sync.WaitGroup or *sync.WaitGroup.
func isWaitGroupType(t types.Type) bool {
	if t == nil {
		return false
	}
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	return typeName(t) == "sync.WaitGroup"
}

// isRowsType reports *sql.Rows.
func isRowsType(t types.Type) bool {
	return t != nil && typeName(t) == "sql.Rows"
}

// codegraphPasses runs all interprocedural, call-graph, WaitGroup, errgroup, rows.Err,
// handler-reachability, and error-chain checks on unit u (recording findings in u.marked).
func (u *unit) codegraphPasses() {
	cg := u.cg
	if cg == nil {
		return
	}
	for _, b := range cg.bodies {
		u.checkWaitGroupsInBody(b)
		u.checkErrgroupsInBody(b)
		u.checkRowsErrInBody(b)
		u.checkHandlerAndCallGraphInBody(b)
	}
}

// checkWaitGroupsInBody checks:
//   - wg-done-missing: `go target(...)` or `go func(){...}()` launched when the spawner calls
//     `wg.Add(...)`, yet the target (and its transitive callees) never calls `WaitGroup.Done()`.
//   - wg-imbalance: a function calls `wg.Add(...)` on a WaitGroup without calling `Done`/`Wait`,
//     without spawning a goroutine that references `wg`, and without returning `wg`.
func (u *unit) checkWaitGroupsInBody(b fnBody) {
	cg := u.cg
	body := bodyOf(b)
	if body == nil {
		return
	}
	type wgCounts struct {
		adds, dones, waits int
		firstAdd           *ast.CallExpr
		returned           bool
		passedToGo         bool
	}
	stats := map[types.Object]*wgCounts{}
	getStats := func(o types.Object) *wgCounts {
		if stats[o] == nil {
			stats[o] = &wgCounts{}
		}
		return stats[o]
	}

	var goStmts []*ast.GoStmt
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		switch x := n.(type) {
		case *ast.GoStmt:
			goStmts = append(goStmts, x)
			// Check which WaitGroup variables are passed or captured by this goroutine.
			ast.Inspect(x, func(m ast.Node) bool {
				if id, ok := m.(*ast.Ident); ok {
					if o := u.object(id); o != nil && isWaitGroupType(o.Type()) {
						getStats(o).passedToGo = true
					}
				}
				return true
			})
			return false
		case *ast.CallExpr:
			if recv, method := methodOn(x); recv != nil && u.named(x, "sync.WaitGroup.Add", "sync.WaitGroup.Done", "sync.WaitGroup.Wait") {
				if o := u.root(recv); o != nil && isWaitGroupType(o.Type()) {
					s := getStats(o)
					switch method {
					case "Add":
						s.adds++
						if s.firstAdd == nil {
							s.firstAdd = x
						}
					case "Done":
						s.dones++
					case "Wait":
						s.waits++
					}
				}
			}
		case *ast.ReturnStmt:
			for _, res := range x.Results {
				if o := u.root(res); o != nil && isWaitGroupType(o.Type()) {
					getStats(o).returned = true
				}
			}
		}
		return true
	})

	// 1. wg-imbalance: Add called, no Done, no Wait, no goroutine using wg, not returned.
	for _, s := range stats {
		if s.adds > 0 && s.dones == 0 && s.waits == 0 && !s.passedToGo && !s.returned && s.firstAdd != nil {
			u.mark(s.firstAdd, "wg-imbalance")
		}
	}

	// 2. wg-done-missing: spawner called wg.Add and spawned a goroutine taking/capturing wg,
	//    but none of the goroutine's resolved target(s) (nor their transitive callees) call Done().
	for _, g := range goStmts {
		usesAddedWG := false
		ast.Inspect(g, func(m ast.Node) bool {
			if id, ok := m.(*ast.Ident); ok {
				if o := u.object(id); o != nil {
					if s := stats[o]; s != nil && s.adds > 0 {
						usesAddedWG = true
						return false
					}
				}
			}
			return true
		})
		if !usesAddedWG {
			continue
		}
		targets := cg.goTargets[g]
		if len(targets) == 0 {
			continue
		}
		anyDone := false
		for _, t := range targets {
			if cg.callsWGDone[t] {
				anyDone = true
				break
			}
		}
		if !anyDone {
			u.mark(g, "wg-done-missing")
		}
	}
}

// checkErrgroupsInBody checks errgroup-not-waited: a local errgroup.Group has Go() called on it
// in this function, is never returned or passed out, and Wait() is never called on it.
func (u *unit) checkErrgroupsInBody(b fnBody) {
	body := bodyOf(b)
	if body == nil {
		return
	}
	type egState struct {
		goCall  *ast.CallExpr
		waited  bool
		escaped bool
		isParam bool
	}
	groups := map[types.Object]*egState{}
	getEG := func(o types.Object) *egState {
		if groups[o] == nil {
			groups[o] = &egState{}
		}
		return groups[o]
	}
	if decl, ok := b.(*ast.FuncDecl); ok {
		for _, p := range u.parameters(decl) {
			if p != nil && isErrgroupType(p.Type()) {
				getEG(p).isParam = true
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			if recv, method := methodOn(x); recv != nil && isErrgroupType(u.typeOf(recv)) {
				if o := u.root(recv); o != nil {
					s := getEG(o)
					switch method {
					case "Go":
						if s.goCall == nil {
							s.goCall = x
						}
					case "Wait":
						s.waited = true
					}
				}
			}
			for _, arg := range x.Args {
				if o := u.root(arg); o != nil && isErrgroupType(o.Type()) {
					getEG(o).escaped = true
				}
			}
		case *ast.ReturnStmt:
			for _, res := range x.Results {
				if o := u.root(res); o != nil && isErrgroupType(o.Type()) {
					getEG(o).escaped = true
				}
			}
		}
		return true
	})
	for _, s := range groups {
		if s.goCall != nil && !s.waited && !s.escaped && !s.isParam {
			u.mark(s.goCall, "errgroup-not-waited")
		}
	}
}

// checkRowsErrInBody checks rows-err-unchecked: a *sql.Rows variable is iterated with
// rows.Next(), is not returned or passed to a helper that checks rows.Err(), and rows.Err()
// is never called on it.
func (u *unit) checkRowsErrInBody(b fnBody) {
	cg := u.cg
	body := bodyOf(b)
	if body == nil {
		return
	}
	type rowState struct {
		nextCall *ast.CallExpr
		checked  bool
		handedOn bool
	}
	rows := map[types.Object]*rowState{}
	getR := func(o types.Object) *rowState {
		if rows[o] == nil {
			rows[o] = &rowState{}
		}
		return rows[o]
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			if recv, method := methodOn(x); recv != nil && isRowsType(u.typeOf(recv)) {
				if o := u.root(recv); o != nil {
					s := getR(o)
					if method == "Next" && s.nextCall == nil {
						s.nextCall = x
					}
					if method == "Err" {
						s.checked = true
					}
				}
			}
			for _, arg := range x.Args {
				if o := u.root(arg); o != nil && isRowsType(o.Type()) {
					if targets := cg.resolved.targets[x]; len(targets) > 0 {
						for _, t := range targets {
							if cg.checksRowsErr[t] {
								getR(o).checked = true
							}
						}
					} else {
						getR(o).handedOn = true
					}
				}
			}
		case *ast.ReturnStmt:
			for _, res := range x.Results {
				if o := u.root(res); o != nil && isRowsType(o.Type()) {
					getR(o).handedOn = true
				}
			}
		}
		return true
	})
	for _, s := range rows {
		if s.nextCall != nil && !s.checked && !s.handedOn {
			u.mark(s.nextCall, "rows-err-unchecked")
		}
	}
}

// checkHandlerAndCallGraphInBody runs all call-graph-driven checks over body b:
//   - exit-in-handler, sleep-in-handler, default-client-in-handler, env-read-in-handler
//   - goroutine-in-handler-no-ctx, goroutine-select-no-cancel, panic-reachable-from-handler
//   - ctx-severed-from-caller, n-plus-one-query, error-chain-discarded
func (u *unit) checkHandlerAndCallGraphInBody(b fnBody) {
	cg := u.cg
	body := bodyOf(b)
	if body == nil {
		return
	}
	_, inHandlerTree := cg.handlerDist[b]
	_, inUnrecoveredHandlerTree := cg.handlerUnrecoveredDist[b]

	// Does any caller in the call graph hold a live context.Context?
	callerHasCtx := false
	for _, e := range cg.in[b] {
		if cg.hasCtxParam[e.from] {
			callerHasCtx = true
			break
		}
	}

	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		switch x := n.(type) {
		case *ast.GoStmt:
			// goroutine-in-handler-no-ctx: spawn reachable from an HTTP handler with neither
			// context.Context nor WaitGroup/errgroup synchronization.
			if inHandlerTree && !u.goHasCtxOrJoiner(b, x) {
				u.mark(x, "goroutine-in-handler-no-ctx")
			}
			// goroutine-select-no-cancel: spawned goroutine runs a blocking select without
			// default, without <-ctx.Done(), and without a cancel/done channel escape.
			if !u.goHasCtx(x) {
				for _, t := range cg.goTargets[x] {
					if u.bodyHasUncancellableSelect(t) {
						u.mark(x, "goroutine-select-no-cancel")
						break
					}
				}
			}
			return false

		case *ast.CallExpr:
			if u.info.Types[x.Fun].IsType() {
				return true
			}
			if inHandlerTree {
				if u.named(x, exitCalls...) {
					u.mark(x, "exit-in-handler")
				}
				if u.named(x, "time.Sleep") {
					u.mark(x, "sleep-in-handler")
				}
				if u.named(x, defaultHTTPClientCalls...) {
					u.mark(x, "default-client-in-handler")
				}
				if u.named(x, envReadCalls...) {
					u.mark(x, "env-read-in-handler")
				}
			}
			if inUnrecoveredHandlerTree && u.named(x, "panic") {
				u.mark(x, "panic-reachable-from-handler")
			}
			// ctx-severed-from-caller: mints fresh context.Background()/TODO() even though
			// this function has NO ctx param and a caller ALREADY has a live context.Context!
			if !cg.hasCtxParam[b] && callerHasCtx && u.named(x, "context.Background", "context.TODO") {
				u.mark(x, "ctx-severed-from-caller")
			}
			// n-plus-one-query: call inside a loop to a helper function that transitively executes SQL!
			if u.inLoop(x) && !u.named(x, directSQLCalls...) {
				for _, to := range cg.resolved.targets[x] {
					if cg.doesSQL[to] {
						u.mark(x, "n-plus-one-query")
						break
					}
				}
			}
			// error-chain-discarded: discarding the error of a call whose callee sits at the head
			// of a multi-hop (>= 2) error-returning call chain.
			if u.callErrorIsDiscarded(x) {
				for _, to := range cg.resolved.targets[x] {
					if cg.errChainDepth[to] >= 2 {
						u.mark(x, "error-chain-discarded")
						break
					}
				}
			}
		}
		return true
	})
}

func (u *unit) goHasCtx(g *ast.GoStmt) bool {
	found := false
	ast.Inspect(g, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		if e, ok := n.(ast.Expr); ok && isContextType(u.typeOf(e)) {
			found = true
			return false
		}
		return true
	})
	return found
}

func (u *unit) goHasCtxOrJoiner(spawner fnBody, g *ast.GoStmt) bool {
	if u.goHasCtx(g) {
		return true
	}
	found := false
	ast.Inspect(g, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		if e, ok := n.(ast.Expr); ok {
			t := u.typeOf(e)
			if isWaitGroupType(t) || isErrgroupType(t) {
				found = true
				return false
			}
		}
		return true
	})
	if found {
		return true
	}
	// Also check if spawner uses an errgroup or WaitGroup Wait() right around this spawn.
	body := bodyOf(spawner)
	return contains(body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		return ok && (u.named(c, "sync.WaitGroup.Wait") || (func() bool {
			recv, m := methodOn(c)
			return recv != nil && m == "Wait" && isErrgroupType(u.typeOf(recv))
		})())
	})
}

// bodyHasUncancellableSelect reports whether body contains a select statement with no default
// arm, no ctx.Done() case, and no timer/done/stop/quit channel arm.
func (u *unit) bodyHasUncancellableSelect(b fnBody) bool {
	body := bodyOf(b)
	if body == nil {
		return false
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		sel, ok := n.(*ast.SelectStmt)
		if !ok || sel.Body == nil || len(sel.Body.List) == 0 {
			return true
		}
		hasEscape := false
		for _, stmt := range sel.Body.List {
			cc := stmt.(*ast.CommClause)
			if cc.Comm == nil {
				hasEscape = true // default arm
				break
			}
			// Check for <-ctx.Done(), <-time.After(...), or a done/stop/quit/cancel channel.
			if contains(cc.Comm, func(m ast.Node) bool {
				switch x := m.(type) {
				case *ast.CallExpr:
					if u.named(x, "context.Context.Done", "time.After") {
						return true
					}
					if recv, method := methodOn(x); recv != nil && method == "Done" && isContextType(u.typeOf(recv)) {
						return true
					}
				case *ast.Ident:
					low := strings.ToLower(x.Name)
					if _, isCh := u.typeOf(x).Underlying().(*types.Chan); isCh {
						if strings.Contains(low, "done") || strings.Contains(low, "stop") || strings.Contains(low, "quit") || strings.Contains(low, "cancel") || strings.Contains(low, "close") {
							return true
						}
					}
				}
				return false
			}) {
				hasEscape = true
				break
			}
		}
		if !hasEscape {
			found = true
			return false
		}
		return true
	})
	return found
}

// callErrorIsDiscarded reports when a call returning an error has its error result dropped
// (bare expression statement `f()` or blank assignment `_, _ = f()` / `_ = f()`).
func (u *unit) callErrorIsDiscarded(c *ast.CallExpr) bool {
	t := u.typeOf(c)
	if t == nil {
		return false
	}
	errIdx := -1
	if tup, ok := t.(*types.Tuple); ok {
		if tup.Len() > 0 && isError(tup.At(tup.Len()-1).Type()) {
			errIdx = tup.Len() - 1
		}
	} else if isError(t) {
		errIdx = 0
	}
	if errIdx < 0 {
		return false
	}
	switch p := u.parent[c].(type) {
	case *ast.ExprStmt:
		return p.X == c
	case *ast.AssignStmt:
		if len(p.Rhs) == 1 && p.Rhs[0] == c && errIdx < len(p.Lhs) {
			if id, ok := p.Lhs[errIdx].(*ast.Ident); ok && id.Name == "_" {
				return true
			}
		}
	}
	return false
}

func bodyOf(b fnBody) *ast.BlockStmt {
	switch x := b.(type) {
	case *ast.FuncDecl:
		return x.Body
	case *ast.FuncLit:
		return x.Body
	}
	return nil
}

func init() {
	// Interprocedural concurrency, synchronization, handler-reachability, DB, and error-chain path checks.
	pathCheck("path", "wg-done-missing", "WaitGroup-guarded goroutine target never calls Done: Wait hangs forever")
	pathCheck("path", "wg-imbalance", "WaitGroup.Add with no Done, Wait, or goroutine handing it off")
	pathCheck("path", "errgroup-not-waited", "errgroup.Go called without ever calling Wait: errors and context leak")
	pathCheck("path", "goroutine-select-no-cancel", "goroutine blocks in select with no context cancellation or stop channel")
	pathCheck("path", "lock-held-across-io", "mutex held while calling code that performs I/O, network, SQL, or exec")
	pathCheck("path", "lock-held-across-dynamic", "mutex held across an interface or function-variable call: unknown code in critical section")
	pathCheck("path", "exit-in-handler", "os.Exit or log.Fatal reachable from an HTTP handler kills the whole server")
	pathCheck("path", "sleep-in-handler", "time.Sleep reachable from an HTTP handler ignores cancellation and stalls requests")
	pathCheck("path", "default-client-in-handler", "timeout-less http.Get/DefaultClient reachable from an HTTP handler")
	pathCheck("path", "goroutine-in-handler-no-ctx", "goroutine spawned under an HTTP handler with no context or joiner outlives the request")
	pathCheck("path", "env-read-in-handler", "os.Getenv/LookupEnv reachable from an HTTP handler: read configuration at startup")
	pathCheck("path", "ctx-severed-from-caller", "context.Background/TODO severs a live context already held by its caller")
	pathCheck("path", "panic-reachable-from-handler", "panic reachable from an HTTP handler with no recover guard on the path")
	pathCheck("path", "rows-err-unchecked", "sql.Rows iterated with Next() without checking rows.Err() afterwards")
	pathCheck("path", "n-plus-one-query", "loop calls a function that executes SQL queries: N+1 database round trips")
	pathCheck("path", "error-chain-discarded", "error from a multi-hop error-returning call chain is silently discarded")

	// Direct AST checks ported & upgraded from codegraph_go.go.
	on("bug", "recover-wrong-goroutine", "spawner calls recover() but the spawned goroutine can panic without its own recover", func(u *unit, g *ast.GoStmt) bool {
		if u.cg == nil {
			return false
		}
		spawner := u.function(g)
		if spawner == nil || !u.cg.hasRecover[spawner] {
			return false
		}
		targets := u.cg.goTargets[g]
		for _, t := range targets {
			if u.cg.canPanic[t] && !u.cg.hasRecover[t] {
				return true
			}
		}
		return false
	})

	on("bug", "http-request-no-context", "http.NewRequest takes no context: use http.NewRequestWithContext", func(u *unit, c *ast.CallExpr) bool {
		return u.named(c, "http.NewRequest")
	})

	on("hazard", "weak-hash", "MD5 and SHA-1 are cryptographically broken: use SHA-256 or BLAKE2/SHA-3 for security", func(u *unit, c *ast.CallExpr) bool {
		return u.named(c, "md5.New", "md5.Sum", "sha1.New", "sha1.Sum")
	})

	on("hazard", "unsafe-pointer-arith", "unsafe.Pointer/uintptr conversion bypasses Go memory safety", func(u *unit, c *ast.CallExpr) bool {
		return isUnsafePointerConv(u, c)
	})

	inLoopCall("context-in-loop", "creating a cancellable or timeout context inside a loop leaks timers until return",
		"context.WithTimeout", "context.WithDeadline", "context.WithCancel", "context.WithCancelCause", "context.WithTimeoutCause", "context.WithDeadlineCause")

	inLoopCall("readall-in-loop", "io.ReadAll inside a loop buffers every stream completely into memory per turn",
		"io.ReadAll", "ioutil.ReadAll")

	on("bug", "init-side-effects", "init() performs I/O, network, SQL, exec, exits, or spawns goroutines at package import", func(u *unit, f *ast.FuncDecl) bool {
		if f.Recv != nil || f.Name.Name != "init" || f.Body == nil || u.cg == nil {
			return false
		}
		if u.cg.doesIO[f] || u.cg.doesSQL[f] || u.cg.directExit[f] {
			return true
		}
		return contains(f.Body, func(n ast.Node) bool {
			_, isGo := n.(*ast.GoStmt)
			return isGo
		})
	})

	on("shape", "receiver-pointer-mix", "type mixes pointer and value receivers across its methods", func(u *unit, ts *ast.TypeSpec) bool {
		if ts.Assign.IsValid() {
			return false
		}
		tn, ok := u.info.Defs[ts.Name].(*types.TypeName)
		if !ok {
			return false
		}
		named, ok := tn.Type().(*types.Named)
		if !ok {
			return false
		}
		if _, isIface := named.Underlying().(*types.Interface); isIface {
			return false
		}
		hasPtr, hasVal := false, false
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
			if rn, ok := types.Unalias(rt).(*types.Named); ok && rn.Origin() == named.Origin() {
				if isPtr {
					hasPtr = true
				} else {
					hasVal = true
				}
			}
		}
		return hasPtr && hasVal
	})

	on("dead", "loopvar-rebind-redundant", "loop variable rebind `v := v` is redundant since Go 1.22", func(u *unit, a *ast.AssignStmt) bool {
		if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return false
		}
		l, okL := a.Lhs[0].(*ast.Ident)
		r, okR := ast.Unparen(a.Rhs[0]).(*ast.Ident)
		if !okL || !okR || l.Name == "_" || l.Name != r.Name {
			return false
		}
		loop := u.loop(a)
		if loop == nil {
			return false
		}
		ro := u.info.Uses[r]
		if ro == nil {
			return false
		}
		// Must rebind a variable declared in the enclosing loop header (for-init or range key/val).
		switch lp := loop.(type) {
		case *ast.RangeStmt:
			return (lp.Key != nil && u.object(lp.Key) == ro) || (lp.Value != nil && u.object(lp.Value) == ro)
		case *ast.ForStmt:
			if initA, ok := lp.Init.(*ast.AssignStmt); ok {
				for _, il := range initA.Lhs {
					if u.object(il) == ro {
						return true
					}
				}
			}
		}
		return false
	})
}
