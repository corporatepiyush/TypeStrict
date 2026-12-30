// What happens across calls. First, what each call may run: the function named, every method
// that could stand behind an interface, or every function value that can reach the variable
// called. Then a summary of each function, repeated until none changes, so that the path
// passes need not forget everything at a call.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// body is a function: a declaration or a literal.
type fnBody = ast.Node

// calls resolves every call in the unit to the bodies it may run.
type calls struct {
	targets map[*ast.CallExpr][]fnBody
	held    map[*types.Var]map[fnBody]bool // the functions each variable or field may hold
}

// functionsIn are the bodies an expression may evaluate to.
func (u *unit) functionsIn(e ast.Expr, held map[*types.Var]map[fnBody]bool) (out []fnBody) {
	switch x := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		return []fnBody{x}
	case *ast.Ident:
		switch o := u.info.Uses[x].(type) {
		case *types.Func:
			if d := u.funcs[o.Origin()]; d != nil {
				return []fnBody{d}
			}
		case *types.Var:
			for f := range held[o] {
				out = append(out, f)
			}
		}
	case *ast.SelectorExpr:
		if s := u.info.Selections[x]; s != nil {
			if f, ok := s.Obj().(*types.Func); ok {
				if d := u.funcs[f.Origin()]; d != nil {
					return []fnBody{d}
				}
				return u.implementations(s)
			}
			if v, ok := s.Obj().(*types.Var); ok {
				for f := range held[v.Origin()] {
					out = append(out, f)
				}
			}
		} else if f, ok := u.info.Uses[x.Sel].(*types.Func); ok && u.funcs[f.Origin()] != nil {
			return []fnBody{u.funcs[f.Origin()]}
		}
	case *ast.IndexExpr:
		return u.functionsIn(x.X, held)
	}
	return out
}

// implementations are the methods an interface call may reach among the program's own types.
func (u *unit) implementations(s *types.Selection) (out []fnBody) {
	iface, ok := s.Recv().Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	for f, d := range u.funcs {
		recv := f.Signature().Recv()
		if recv == nil || f.Name() != s.Obj().Name() {
			continue
		}
		t := recv.Type()
		if types.Implements(t, iface) || types.Implements(types.NewPointer(t), iface) {
			out = append(out, d)
		}
	}
	slices.SortFunc(out, func(a, b fnBody) int { return int(a.Pos() - b.Pos()) })
	return out
}

// canHoldFunc reports whether a value of type t can store a function value (either a
// function signature or an interface such as `any`). Skipping all other types inside
// follow() eliminates >95% of give() work with zero loss of precision.
func canHoldFunc(t types.Type) bool {
	if t == nil {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Signature, *types.Interface:
		return true
	}
	return false
}

// follow finds what every variable may hold and every call may run, until neither grows.
func (u *unit) follow() *calls {
	c := &calls{targets: map[*ast.CallExpr][]fnBody{}, held: map[*types.Var]map[fnBody]bool{}}

	// Pre-index methods by name and memoize interface implementations so types.Implements
	// runs at most once per (interface, methodName) pair across the whole package.
	methodsByName := map[string][]*types.Func{}
	for f := range u.funcs {
		if f.Signature().Recv() != nil {
			methodsByName[f.Name()] = append(methodsByName[f.Name()], f)
		}
	}
	type implKey struct {
		iface *types.Interface
		name  string
	}
	implCache := map[implKey][]fnBody{}
	cachedImpls := func(s *types.Selection) []fnBody {
		iface, ok := s.Recv().Underlying().(*types.Interface)
		if !ok {
			return nil
		}
		key := implKey{iface, s.Obj().Name()}
		if out, found := implCache[key]; found {
			return out
		}
		var out []fnBody
		for _, f := range methodsByName[key.name] {
			t := f.Signature().Recv().Type()
			if types.Implements(t, iface) || types.Implements(types.NewPointer(t), iface) {
				out = append(out, u.funcs[f])
			}
		}
		slices.SortFunc(out, func(a, b fnBody) int { return int(a.Pos() - b.Pos()) })
		implCache[key] = out
		return out
	}

	var funcsIn func(e ast.Expr) []fnBody
	funcsIn = func(e ast.Expr) (out []fnBody) {
		switch x := ast.Unparen(e).(type) {
		case *ast.FuncLit:
			return []fnBody{x}
		case *ast.Ident:
			switch o := u.info.Uses[x].(type) {
			case *types.Func:
				if d := u.funcs[o.Origin()]; d != nil {
					return []fnBody{d}
				}
			case *types.Var:
				for f := range c.held[o] {
					out = append(out, f)
				}
			}
		case *ast.SelectorExpr:
			if s := u.info.Selections[x]; s != nil {
				if f, ok := s.Obj().(*types.Func); ok {
					if d := u.funcs[f.Origin()]; d != nil {
						return []fnBody{d}
					}
					return cachedImpls(s)
				}
				if v, ok := s.Obj().(*types.Var); ok {
					for f := range c.held[v.Origin()] {
						out = append(out, f)
					}
				}
			} else if f, ok := u.info.Uses[x.Sel].(*types.Func); ok && u.funcs[f.Origin()] != nil {
				return []fnBody{u.funcs[f.Origin()]}
			}
		case *ast.IndexExpr:
			return funcsIn(x.X)
		case *ast.IndexListExpr:
			return funcsIn(x.X)
		}
		return out
	}

	grew := true
	give := func(to types.Object, from ast.Expr) {
		v, ok := to.(*types.Var)
		if !ok || from == nil || !canHoldFunc(v.Type()) {
			return
		}
		for _, f := range funcsIn(from) {
			orig := v.Origin()
			if c.held[orig] == nil {
				c.held[orig] = map[fnBody]bool{}
			}
			if !c.held[orig][f] {
				c.held[orig][f], grew = true, true
			}
		}
	}

	paramCache := map[fnBody][]*types.Var{}
	params := func(f fnBody) []*types.Var {
		if ps, ok := paramCache[f]; ok {
			return ps
		}
		var t *ast.FuncType
		switch x := f.(type) {
		case *ast.FuncDecl:
			t = x.Type
		case *ast.FuncLit:
			t = x.Type
		}
		var out []*types.Var
		if t != nil && t.Params != nil {
			for _, field := range t.Params.List {
				if len(field.Names) == 0 {
					out = append(out, nil)
					continue
				}
				for _, name := range field.Names {
					v, _ := u.info.Defs[name].(*types.Var)
					out = append(out, v)
				}
			}
		}
		paramCache[f] = out
		return out
	}

	// Pre-collect relevant AST bindings & calls ONCE before the fixed-point loop so we
	// never re-walk the entire AST on subsequent iterations.
	type binding struct {
		to   types.Object
		from ast.Expr
	}
	var bindings []binding
	var callNodes []*ast.CallExpr
	for _, file := range u.files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				if len(x.Lhs) == len(x.Rhs) {
					for i, l := range x.Lhs {
						var to types.Object
						if s, ok := l.(*ast.SelectorExpr); ok {
							to = u.info.Uses[s.Sel]
						} else {
							to = u.object(l)
						}
						if v, ok := to.(*types.Var); ok && canHoldFunc(v.Type()) {
							bindings = append(bindings, binding{to, x.Rhs[i]})
						}
					}
				}
			case *ast.ValueSpec:
				for i, name := range x.Names {
					if i < len(x.Values) {
						to := u.info.Defs[name]
						if v, ok := to.(*types.Var); ok && canHoldFunc(v.Type()) {
							bindings = append(bindings, binding{to, x.Values[i]})
						}
					}
				}
			case *ast.KeyValueExpr:
				if k, ok := x.Key.(*ast.Ident); ok {
					to := u.info.Uses[k]
					if v, ok := to.(*types.Var); ok && canHoldFunc(v.Type()) {
						bindings = append(bindings, binding{to, x.Value})
					}
				}
			case *ast.CallExpr:
				if !u.info.Types[x.Fun].IsType() {
					callNodes = append(callNodes, x)
				}
			}
			return true
		})
	}

	for grew {
		grew = false
		for _, b := range bindings {
			give(b.to, b.from)
		}
		for _, x := range callNodes {
			targets := funcsIn(x.Fun)
			c.targets[x] = targets
			for _, f := range targets {
				ps := params(f)
				for i, a := range x.Args {
					if i < len(ps) && ps[i] != nil {
						give(ps[i], a)
					}
				}
			}
		}
	}
	return c
}

// repeaters are library functions that call what they are given once for each item.
var repeaters = []string{"slices.SortFunc", "slices.SortStableFunc", "slices.ContainsFunc", "slices.IndexFunc", "slices.DeleteFunc", "slices.MaxFunc", "slices.MinFunc", "slices.BinarySearchFunc", "sort.Slice", "strings.Map", "strings.FieldsFunc", "rt.List.Map", "rt.List.Filter", "rt.List.Fold", "rt.List.FlatMap", "rt.List.Find", "rt.List.Any", "rt.List.All", "rt.List.Count", "rt.List.Update"}

// hotBodies are the functions that run many times: called from a loop, from a hot function,
// from themselves, or handed to something that calls them for each item.
func (u *unit) hotBodies(c *calls) map[fnBody]bool {
	hot := map[fnBody]bool{}
	for changed := true; changed; {
		changed = false
		mark := func(f fnBody) {
			if !hot[f] {
				hot[f], changed = true, true
			}
		}
		for call, targets := range c.targets {
			from := u.function(call)
			for _, to := range targets {
				if u.inLoop(call) || from != nil && (hot[from] || from == to) {
					mark(to)
				}
			}
			if u.named(call, repeaters...) {
				for _, a := range call.Args {
					for _, f := range u.functionsIn(a, c.held) {
						mark(f)
					}
				}
			}
		}
	}
	return hot
}

// fate is what a function may do with something passed to it.
type fate uint8

const (
	releases fate = 1 << iota // closes or stops it
	keeps                     // stores it, returns it, or passes it where nothing is known
)

// summary is what a caller needs to know of a function without reading it.
type summary struct {
	params []fate
	// locks are the receiver's mutex fields this method takes, itself or through others.
	locks map[string]*ast.CallExpr
	// maybeNil reports a pointer result that can be nil with no error to say so.
	maybeNil bool
	// opens is the resource the first result is, when the function hands back one it opened.
	opens *resource
}

// parameters are the parameter objects of a declaration, receiver not counted.
func (u *unit) parameters(f *ast.FuncDecl) (out []types.Object) {
	for _, field := range f.Type.Params.List {
		if len(field.Names) == 0 {
			out = append(out, nil)
		}
		for _, name := range field.Names {
			out = append(out, u.info.Defs[name])
		}
	}
	return out
}

// whatBecomes says what a function does with one of its variables.
func (u *unit) whatBecomes(o types.Object, f *ast.FuncDecl, known map[*types.Func]*summary) (out fate) {
	for _, id := range u.uses[o] {
		if u.info.Defs[id] != nil {
			continue
		}
		var e ast.Expr = id
		if s, ok := u.parent[id].(*ast.SelectorExpr); ok && s.X == id {
			if s.Sel.Name != "Body" {
				// a method on it: closing gives it back, others only use it
				if c, ok := u.parent[s].(*ast.CallExpr); ok && c.Fun == s && (s.Sel.Name == "Close" || s.Sel.Name == "Stop") {
					out |= releases
				}
				continue
			}
			if inner, ok := u.parent[s].(*ast.SelectorExpr); ok {
				if inner.Sel.Name == "Close" {
					out |= releases
				}
				continue
			}
			e = s // v.Body passed on
		}
		switch p := u.parent[e].(type) {
		case *ast.CallExpr:
			i := slices.Index(p.Args, e)
			if i < 0 {
				if p.Fun == e {
					out |= releases // a cancel function, called
				}
				continue
			}
			to := known[u.callee(p)]
			if to == nil || i >= len(to.params) {
				out |= keeps
			} else {
				out |= to.params[i]
			}
		case *ast.ReturnStmt, *ast.CompositeLit, *ast.KeyValueExpr, *ast.SendStmt, *ast.UnaryExpr:
			out |= keeps
		case *ast.AssignStmt:
			if slices.Contains(p.Rhs, e) {
				out |= keeps
			}
		}
		if lit, ok := u.function(id).(*ast.FuncLit); ok && (o.Pos() < lit.Pos() || o.Pos() > lit.End()) {
			out |= keeps
		}
	}
	return out
}

// mutexOf splits `s.mu.Lock()` into the receiver s and the field "mu".
func (u *unit) mutexOf(c *ast.CallExpr) (recv types.Object, field, method string) {
	on, method := methodOn(c)
	if on == nil || !u.named(c, "sync.Mutex.", "sync.RWMutex.") {
		return nil, "", ""
	}
	sel, ok := on.(*ast.SelectorExpr)
	if !ok {
		return nil, "", ""
	}
	return u.object(sel.X), sel.Sel.Name, method
}

// receiverOf is the receiver variable of a method declaration.
func (u *unit) receiverOf(f *ast.FuncDecl) types.Object {
	if f.Recv == nil || len(f.Recv.List[0].Names) == 0 {
		return nil
	}
	return u.info.Defs[f.Recv.List[0].Names[0]]
}

// summaries works them all out, going round until none of them changes.
func (u *unit) summarise() map[*types.Func]*summary {
	out := map[*types.Func]*summary{}
	for f, d := range u.funcs {
		out[f] = &summary{params: make([]fate, len(u.parameters(d))), locks: map[string]*ast.CallExpr{}}
	}
	for changed := true; changed; {
		changed = false
		for f, d := range u.funcs {
			s := out[f]
			if d.Body == nil {
				continue
			}
			for i, p := range u.parameters(d) {
				if p == nil {
					continue
				}
				if now := s.params[i] | u.whatBecomes(p, d, out); now != s.params[i] {
					s.params[i], changed = now, true
				}
			}
			self := u.receiverOf(d)
			ast.Inspect(d.Body, func(n ast.Node) bool {
				switch n.(type) {
				case *ast.FuncLit, *ast.GoStmt:
					return false // runs later or elsewhere, not while this one is running
				}
				switch x := n.(type) {
				case *ast.CallExpr:
					if recv, field, method := u.mutexOf(x); recv != nil && recv == self && method == "Lock" && s.locks[field] == nil {
						s.locks[field], changed = x, true
					}
					// what a method of the same value locks, this locks too
					if on, _ := methodOn(x); on != nil && self != nil && u.object(on) == self {
						if to := out[u.callee(x)]; to != nil {
							for field := range to.locks {
								if s.locks[field] == nil {
									s.locks[field], changed = x, true
								}
							}
						}
					}
				case *ast.ReturnStmt:
					if !s.maybeNil && u.nilForNothing(x, f.Signature(), out) {
						s.maybeNil, changed = true, true
					}
					if s.opens == nil {
						if r := u.opened(x, out); r != nil {
							s.opens, changed = r, true
						}
					}
				}
				return true
			})
		}
	}
	return out
}

// nilForNothing reports `return nil` or `return nil, nil` for a pointer: no value, no reason.
func (u *unit) nilForNothing(r *ast.ReturnStmt, sig *types.Signature, known map[*types.Func]*summary) bool {
	results := sig.Results()
	if results.Len() == 0 || len(r.Results) == 0 {
		return false
	}
	if _, pointer := results.At(0).Type().Underlying().(*types.Pointer); !pointer {
		return false
	}
	if len(r.Results) == 1 {
		if c, ok := r.Results[0].(*ast.CallExpr); ok {
			to := known[u.callee(c)]
			return to != nil && to.maybeNil
		}
		return text(r.Results[0]) == "nil" && results.Len() == 1
	}
	return results.Len() == 2 && errorType(results.At(1).Type()) && text(r.Results[0]) == "nil" && text(r.Results[1]) == "nil"
}

// opened is the resource a return hands on: the call that opens it, or a variable it filled.
func (u *unit) opened(r *ast.ReturnStmt, known map[*types.Func]*summary) *resource {
	if len(r.Results) == 0 {
		return nil
	}
	call, ok := r.Results[0].(*ast.CallExpr)
	if !ok {
		call = u.definition2(u.object(r.Results[0]))
	}
	if call == nil {
		return nil
	}
	return u.acquires(call, known)
}

// acquires is the resource a call opens: a listed library function, or one of the program's
// own that hands such a thing back.
func (u *unit) acquires(c *ast.CallExpr, known map[*types.Func]*summary) *resource {
	for i := range resources {
		if resources[i].release != "" && u.named(c, resources[i].acquire...) {
			return &resources[i]
		}
	}
	if s := known[u.callee(c)]; s != nil {
		return s.opens
	}
	return nil
}

// throughCalls finds what only the summaries show: a lock taken again inside a method called
// while it is held, and a result that may be nil used without a look.
func (u *unit) throughCalls() {
	for _, file := range u.files {
		for _, d := range file.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok || f.Body == nil {
				continue
			}
			u.heldAcrossCall(f)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			a, ok := n.(*ast.AssignStmt)
			if !ok || len(a.Rhs) != 1 || a.Tok != token.DEFINE {
				return true
			}
			c, ok := a.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}
			s := u.summary[u.callee(c)]
			v := u.local(a.Lhs[0])
			if s == nil || !s.maybeNil || v == nil || u.typeAlreadyChosen(c) {
				return true
			}
			// any comparison with nil counts as looking
			if !slices.ContainsFunc(u.uses[v], func(id *ast.Ident) bool {
				b, ok := u.parent[id].(*ast.BinaryExpr)
				return ok && strings.Contains(text(b), "nil")
			}) && slices.ContainsFunc(u.uses[v], func(id *ast.Ident) bool {
				sel, ok := u.parent[id].(*ast.SelectorExpr)
				if !ok || sel.X != ast.Expr(id) {
					_, star := u.parent[id].(*ast.StarExpr)
					return star
				}
				selected := u.info.Selections[sel]
				return selected != nil && selected.Kind() == types.FieldVal
			}) {
				u.mark(a, "nil-result-unchecked")
			}
			return true
		})
	}
}

// typeAlreadyChosen reports a call inside a type switch's case on one of its arguments: the
// caller has settled which kind it is, which is usually what the nil was for.
func (u *unit) typeAlreadyChosen(c *ast.CallExpr) bool {
	for p := u.parent[c]; p != nil; p = u.parent[p] {
		clause, ok := p.(*ast.CaseClause)
		if !ok || clause.List == nil {
			continue
		}
		s, ok := u.parent[u.parent[clause]].(*ast.TypeSwitchStmt)
		if !ok {
			continue
		}
		var subject, bound ast.Expr // `switch bound := subject.(type)`
		switch a := s.Assign.(type) {
		case *ast.ExprStmt:
			if t, ok := a.X.(*ast.TypeAssertExpr); ok {
				subject = t.X
			}
		case *ast.AssignStmt:
			if t, ok := a.Rhs[0].(*ast.TypeAssertExpr); ok {
				subject, bound = t.X, a.Lhs[0]
			}
		}
		if subject != nil && slices.ContainsFunc(c.Args, func(e ast.Expr) bool {
			return text(e) == text(subject) || bound != nil && text(e) == text(bound)
		}) {
			return true
		}
	}
	return false
}

// heldAcrossCall follows the receiver's locks through a method and reports calls, on the
// same value, of methods that take one of them again.
func (u *unit) heldAcrossCall(f *ast.FuncDecl) {
	g := buildGraph(f.Body, u.noReturn)
	type lock struct {
		value types.Object
		field string
	}
	run := func(now facts, n ast.Node, report bool) {
		switch n.(type) {
		case *ast.DeferStmt, *ast.GoStmt:
			return // a deferred unlock leaves it held; a goroutine locks on its own time
		}
		each(n, func(m ast.Node) {
			c, ok := m.(*ast.CallExpr)
			if !ok {
				return
			}
			if value, field, method := u.mutexOf(c); value != nil {
				switch method {
				case "Lock":
					now[lock{value, field}] = open
				case "Unlock":
					now[lock{value, field}] = released
				}
				return
			}
			on, _ := methodOn(c)
			if on == nil || !report {
				return
			}
			value := u.object(on)
			if s := u.summary[u.callee(c)]; s != nil && value != nil {
				for field := range s.locks {
					if now[lock{value, field}]&open != 0 {
						u.mark(c, "deadlock-through-call")
					}
				}
			}
		})
	}
	in := g.forward(func(now facts, n ast.Node) { run(now, n, false) }, nil)
	g.replay(in, func(now facts, n ast.Node) { run(now, n, true) })
}

func init() {
	pathCheck("path", "deadlock-through-call", "calls a method that locks the mutex already held: deadlock")
	pathCheck("path", "nil-result-unchecked", "the function can return nil with no error, and the result is used unlooked at")
}
