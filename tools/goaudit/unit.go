// The passes made before any check runs: forwards for definitions and calls, backwards for
// what is still read later.
package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"runtime"
	"slices"
	"strings"
)

// unit is one program with what the first passes learned about it.
type unit struct {
	fset    *token.FileSet
	files   []*ast.File
	marked  map[ast.Node]map[string]bool // what the path passes found
	facts   map[place]said               // what the compiler reported, with -compiler
	summary map[*types.Func]*summary     // what each function does that its callers need
	cg      *callGraph                   // resolved interprocedural call graph and reachability
	info    *types.Info
	pkg     *types.Package
	parent  map[ast.Node]ast.Node
	uses    map[types.Object][]*ast.Ident // every read or write, in source order
	writes  map[types.Object][]ast.Node   // the statements that assign it
	funcs   map[*types.Func]*ast.FuncDecl
	calls   map[*types.Func][]*ast.CallExpr // call sites of the program's own functions
	callees map[*types.Func][]*types.Func
	loopSet map[ast.Node]map[types.Object]bool // what each loop assigns
	names   map[*ast.CallExpr]string           // what each call calls: asked by many checks
}

func newUnit(fset *token.FileSet, files []*ast.File, info *types.Info, pkg *types.Package) *unit {
	// Pre-size hot AST maps from types.Info cardinality to eliminate repeated map
	// growth/rehashing during the initial AST pass (saves ~120+ MB on large packages).
	estNodes := max(64, len(info.Types)*3)
	estObjs := max(32, len(info.Defs)+len(info.Uses)/4)
	estCalls := max(16, len(info.Types)/6)
	u := &unit{
		fset: fset, files: files, info: info, pkg: pkg,
		parent:  make(map[ast.Node]ast.Node, estNodes),
		uses:    make(map[types.Object][]*ast.Ident, estObjs),
		writes:  make(map[types.Object][]ast.Node, estObjs/4),
		funcs:   make(map[*types.Func]*ast.FuncDecl, max(16, len(info.Defs)/16)),
		calls:   make(map[*types.Func][]*ast.CallExpr, max(16, len(info.Defs)/16)),
		callees: make(map[*types.Func][]*types.Func, max(16, len(info.Defs)/16)),
		loopSet: map[ast.Node]map[types.Object]bool{},
		names:   make(map[*ast.CallExpr]string, estCalls),
	}
	// first pass: parents, declarations, uses and writes
	var stack []ast.Node
	first := func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			u.parent[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		switch x := n.(type) {
		case *ast.FuncDecl:
			if f, ok := info.Defs[x.Name].(*types.Func); ok {
				u.funcs[f] = x
			}
		case *ast.CallExpr:
			u.names[x] = u.called(x)
		case *ast.Ident:
			if o := u.object(x); o != nil {
				u.uses[o] = append(u.uses[o], x)
			}
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if o := u.root(l); o != nil {
					u.writes[o] = append(u.writes[o], x)
				}
			}
		case *ast.IncDecStmt:
			if o := u.root(x.X); o != nil {
				u.writes[o] = append(u.writes[o], x)
			}
		}
		return true
	}
	for _, file := range files {
		ast.Inspect(file, first)
	}
	// second pass: the call graph, which needs every declaration first
	for f, decl := range u.funcs {
		ast.Inspect(decl, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if to := u.own(call); to != nil {
					u.calls[to] = append(u.calls[to], call)
					u.callees[f] = append(u.callees[f], to)
				}
			}
			return true
		})
	}
	return u
}

// object is the variable, function or name an identifier stands for.
func (u *unit) object(e ast.Expr) types.Object {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	if o := u.info.Defs[id]; o != nil {
		return o
	}
	return u.info.Uses[id]
}

// root is the variable under `x`, `x.f`, `x[i]` or `*x`.
func (u *unit) root(e ast.Expr) types.Object {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.SliceExpr:
			e = x.X
		default:
			return u.object(x)
		}
	}
}

// name says what a call calls: "strings.Contains", "rt.List.Set", "append".
func (u *unit) name(e ast.Expr) string {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return ""
	}
	if known, ok := u.names[call]; ok {
		return known
	}
	return u.called(call)
}

// called works a call's name out.
func (u *unit) called(call *ast.CallExpr) string {
	fun := ast.Unparen(call.Fun)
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
		return ""
	}
	switch o := u.info.Uses[id].(type) {
	case *types.Builtin:
		return o.Name()
	case *types.Func:
		if recv := o.Signature().Recv(); recv != nil {
			t := types.Unalias(recv.Type())
			if p, ok := t.(*types.Pointer); ok {
				t = types.Unalias(p.Elem())
			}
			if named, ok := t.(*types.Named); ok && named.Obj().Pkg() != nil {
				return named.Obj().Pkg().Name() + "." + named.Obj().Name() + "." + o.Name()
			}
			return o.Name()
		}
		if o.Pkg() == nil || o.Pkg() == u.pkg {
			return o.Name()
		}
		return o.Pkg().Name() + "." + o.Name()
	}
	return ""
}

// named reports a call of one of these.
func (u *unit) named(e ast.Expr, names ...string) bool {
	got := u.name(e)
	for _, n := range names {
		if got == n || strings.HasSuffix(n, ".") && strings.HasPrefix(got, n) {
			return true
		}
	}
	return false
}

// own is the program's own function or method that a call calls (including
// generic instantiations with one or more type parameters).
func (u *unit) own(call *ast.CallExpr) *types.Func {
	fun := ast.Unparen(call.Fun)
	for {
		switch x := fun.(type) {
		case *ast.IndexExpr:
			fun = x.X
		case *ast.IndexListExpr:
			fun = x.X
		default:
			goto resolved
		}
	}
resolved:
	switch x := fun.(type) {
	case *ast.Ident:
		if f, ok := u.info.Uses[x].(*types.Func); ok && f.Pkg() == u.pkg {
			return f.Origin()
		}
	case *ast.SelectorExpr:
		if sel := u.info.Selections[x]; sel != nil {
			if f, ok := sel.Obj().(*types.Func); ok && f.Pkg() == u.pkg && u.funcs[f.Origin()] != nil {
				return f.Origin()
			}
		}
		if f, ok := u.info.Uses[x.Sel].(*types.Func); ok && f.Pkg() == u.pkg && u.funcs[f.Origin()] != nil {
			return f.Origin()
		}
	}
	return nil
}

// loop is the innermost loop around n in the same function, not counting n's own header.
func (u *unit) loop(n ast.Node) ast.Node {
	for child, p := n, u.parent[n]; p != nil; child, p = p, u.parent[p] {
		switch x := p.(type) {
		case *ast.ForStmt:
			if child == x.Body || child == x.Post || child == x.Cond {
				return x
			}
		case *ast.RangeStmt:
			if child == x.Body {
				return x
			}
		case *ast.FuncLit, *ast.FuncDecl:
			return nil
		}
	}
	return nil
}

// inLoop reports code that runs once per turn of a loop.
func (u *unit) inLoop(n ast.Node) bool { return u.loop(n) != nil }

// oncePerTurn reports an element picked by what the loop steps through, so that each turn
// writes its own: `parts[i]` in a loop over i.
func (u *unit) oncePerTurn(target ast.Expr, loop ast.Node) bool {
	at, ok := target.(*ast.IndexExpr)
	if !ok {
		return false
	}
	index := u.object(at.Index)
	if index == nil {
		return false
	}
	switch l := loop.(type) {
	case *ast.RangeStmt: // its key differs every turn, whatever is ranged over but a stream
		if t := u.info.TypeOf(l.X); t != nil {
			if _, stream := t.Underlying().(*types.Signature); stream {
				return false
			}
		}
		key, ok := l.Key.(*ast.Ident)
		return ok && u.object(key) == index
	case *ast.ForStmt:
		step, ok := l.Post.(*ast.IncDecStmt)
		return ok && u.object(step.X) == index
	}
	return false
}

// changed is the variable a write changes: none where it goes through a pointer, a slice or a
// map, which leaves the variable holding them as it was.
func (u *unit) changed(e ast.Expr) types.Object {
	through := func(x ast.Expr) bool {
		switch t := u.typeOf(x); {
		case t == nil:
			return false
		default:
			switch t.Underlying().(type) {
			case *types.Pointer, *types.Slice, *types.Map:
				return true
			}
			return false
		}
	}
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			if through(x.X) {
				return nil
			}
			e = x.X
		case *ast.IndexExpr:
			if through(x.X) {
				return nil
			}
			e = x.X
		case *ast.StarExpr:
			return nil
		default:
			return u.root(e)
		}
	}
}

// length reports a `len`, converted or not: never negative, so taking a constant from it
// cannot wrap.
func (u *unit) length(e ast.Expr) bool {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return false
	}
	if u.info.Types[c.Fun].IsType() {
		return u.length(c.Args[0])
	}
	id, ok := ast.Unparen(c.Fun).(*ast.Ident)
	return ok && id.Name == "len" && u.info.Uses[id] == types.Universe.Lookup("len")
}

// function is the declaration or literal holding n.
func (u *unit) function(n ast.Node) ast.Node {
	for p := u.parent[n]; p != nil; p = u.parent[p] {
		switch p.(type) {
		case *ast.FuncLit, *ast.FuncDecl:
			return p
		}
	}
	return nil
}

// prepareGraphOnly builds only the resolved interprocedural call graph needed by
// `-graph` and `-graph-out`, skipping CFG dataflow, liveness, and check-only passes.
func (u *unit) prepareGraphOnly() {
	u.cg = u.buildCallGraph()
}

// prepare fills everything the checks would otherwise work out when first asked, so that
// they can then run side by side and only read.
func (u *unit) prepare() {
	for _, file := range u.files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				u.loopSet[n] = u.changes(n)
			}
			return true
		})
	}
	u.summary = u.summarise()
	u.cg = u.buildCallGraph()
	u.flags()
	u.throughCalls()
	u.codegraphPasses()
	u.guards()
	u.dataPasses()
}

// assigned is what a loop changes: its own variables and whatever it writes to.
func (u *unit) assigned(loop ast.Node) map[types.Object]bool {
	if s, ok := u.loopSet[loop]; ok {
		return s
	}
	return u.changes(loop)
}

// changes works that out.
func (u *unit) changes(loop ast.Node) map[types.Object]bool {
	s := map[types.Object]bool{}
	ast.Inspect(loop, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				s[u.root(l)] = true
			}
		case *ast.IncDecStmt:
			s[u.root(x.X)] = true
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				s[u.root(x.X)] = true
			}
		case *ast.RangeStmt:
			if x.Key != nil {
				s[u.object(x.Key)] = true
			}
			if x.Value != nil {
				s[u.object(x.Value)] = true
			}
		case *ast.ValueSpec:
			for _, name := range x.Names {
				s[u.info.Defs[name]] = true
			}
		}
		return true
	})
	return s
}

// invariant reports an expression whose value no turn of the loop can change. Calls are not
// invariant: ask about their arguments.
func (u *unit) invariant(e ast.Expr, loop ast.Node) bool {
	changed, ok := u.assigned(loop), true
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if !u.info.Types[x.Fun].IsType() && !u.named(x, "len", "cap") {
				ok = false
			}
		case *ast.Ident:
			if v, is := u.info.Uses[x].(*types.Var); is && changed[v] {
				ok = false
			}
		}
		return ok
	})
	return ok
}

// readAfter reports, looking backwards from the end of the function, whether o is read once n
// has run: later in the text, or again on the next turn of a loop that does not declare it.
func (u *unit) readAfter(o types.Object, n ast.Node) bool {
	for l := u.loop(n); l != nil; l = u.loop(l) {
		if o.Pos() < l.Pos() || o.Pos() > l.End() {
			return true
		}
	}
	for _, id := range u.uses[o] {
		if id.Pos() > n.End() && !u.discarded(id) {
			return true
		}
	}
	return false
}

// discarded reports `_ = x`.
func (u *unit) discarded(id *ast.Ident) bool {
	a, ok := u.parent[id].(*ast.AssignStmt)
	if !ok || len(a.Lhs) != 1 || a.Rhs[0] != ast.Expr(id) {
		return false
	}
	blank, ok := a.Lhs[0].(*ast.Ident)
	return ok && blank.Name == "_"
}

// reads are the uses of o that look at its value.
func (u *unit) reads(o types.Object) (out []*ast.Ident) {
	for _, id := range u.uses[o] {
		if u.info.Defs[id] != nil || u.discarded(id) {
			continue
		}
		if a, ok := u.parent[id].(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && len(a.Lhs) > 0 {
			written := false
			for _, l := range a.Lhs {
				written = written || l == ast.Expr(id)
			}
			if written {
				continue
			}
		}
		out = append(out, id)
	}
	return out
}

// text writes an expression in one form, to compare two.
func text(e ast.Expr) string { return types.ExprString(e) }

// typeOf is an expression's type. Code with unresolved imports leaves some expressions without
// one: they are of the invalid type, which matches nothing, so no check has to ask for nil.
func (u *unit) typeOf(e ast.Expr) types.Type {
	if e != nil {
		if t := u.info.TypeOf(e); t != nil {
			return t
		}
	}
	return types.Typ[types.Invalid]
}

// is reports a basic type with any of the properties.
func (u *unit) is(e ast.Expr, kind types.BasicInfo) bool {
	t := u.typeOf(e)
	if t == nil {
		return false
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&kind != 0
}

// sizes are those of the host architecture the programs run on.
var sizes = types.SizesFor("gc", runtime.GOARCH)

// size is the bytes a value of a type takes, or 0 where it depends on a type parameter.
func size(t types.Type) (n int64) {
	if t == nil {
		return 0
	}
	defer func() {
		if recover() != nil {
			n = 0
		}
	}()
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return 0
	}
	return sizes.Sizeof(t)
}

// value is a constant expression's value, or nil.
func (u *unit) value(e ast.Expr) constant.Value {
	if e == nil {
		return nil
	}
	return u.info.Types[e].Value
}

// written are the places a statement changes: assigned to, or counted up or down.
func written(n ast.Node) []ast.Expr {
	switch x := n.(type) {
	case *ast.AssignStmt:
		if x.Tok != token.DEFINE {
			return x.Lhs
		}
	case *ast.IncDecStmt:
		return []ast.Expr{x.X}
	}
	return nil
}

// body is the statements a block-like node holds.
func body(n ast.Node) []ast.Stmt {
	switch x := n.(type) {
	case *ast.BlockStmt:
		return x.List
	case *ast.CaseClause:
		return x.Body
	case *ast.CommClause:
		return x.Body
	}
	return nil
}

// contains reports whether any node under n satisfies f.
func contains(n ast.Node, f func(ast.Node) bool) bool {
	found := false
	if n != nil {
		ast.Inspect(n, func(m ast.Node) bool {
			found = found || m != nil && f(m)
			return !found
		})
	}
	return found
}

// mentions reports whether n uses the object.
func (u *unit) mentions(n ast.Node, o types.Object) bool {
	return o != nil && contains(n, func(m ast.Node) bool {
		id, ok := m.(*ast.Ident)
		return ok && u.object(id) == o
	})
}

// assignedOnce reports a variable that is given its value where it is declared and never again.
func (u *unit) assignedOnce(o types.Object) bool {
	for _, id := range u.uses[o] {
		if a, ok := u.parent[id].(*ast.AssignStmt); ok && u.info.Defs[id] == nil && slices.Contains(a.Lhs, ast.Expr(id)) {
			return false
		}
	}
	return true
}
