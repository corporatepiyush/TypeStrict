// Copying once where the whole callee would otherwise copy at every step.
//
// A recursive function that updates its list parameter can do so in place only if every
// caller gives the list up. A caller that still wants its list need not spoil that: it can
// pass a copy. This is done only from code that nothing runs repeatedly, so that the number
// of copies does not grow with the work done.
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// argument names one argument of one call, so a boundary copy can be placed on exactly that value.
type argument struct {
	call *ast.CallExpr
	at   int
}

// site is one place a function is called from.
type site struct {
	from   *ownFunc
	inLoop bool
}

// callGraph records who calls whom, to tell whether a copy made before a call would be made once or per turn.
type callGraph struct {
	calls  map[*ownFunc][]*ownFunc
	spans  map[*ownFunc][2]token.Pos
	sites  map[*ownFunc][]site    // where each is called from
	turns  map[*ast.CallExpr]bool // calls that stand inside a loop
	loops  map[*ownFunc]bool      // it has a `for` of its own
	cached map[[2]*ownFunc]bool
}

// graph builds the call graph the ownership pass consults before it pays for a copy at a function's edge.
func (o *ownership) graph() {
	g := &callGraph{calls: map[*ownFunc][]*ownFunc{}, spans: map[*ownFunc][2]token.Pos{}, sites: map[*ownFunc][]site{},
		turns: map[*ast.CallExpr]bool{}, loops: map[*ownFunc]bool{}, cached: map[[2]*ownFunc]bool{}}
	for _, f := range o.funcs {
		if f.body == nil {
			continue
		}
		// R14: record spans for BOTH named functions and function literals so calls inside
		// closures are attributed to the closure (not an outer once-only function like `main`).
		g.spans[f] = [2]token.Pos{f.body.Pos(), f.body.End()}
		if f.name == nil {
			continue
		}
		walk(f.body, func(n ast.Node, parents []ast.Node) {
			switch x := n.(type) {
			case *ast.CallExpr:
				if target := o.callee(x); target != nil {
					g.calls[f] = append(g.calls[f], target)
					inLoop := slices.ContainsFunc(parents, func(p ast.Node) bool {
						switch p.(type) {
						case *ast.ForStmt, *ast.RangeStmt:
							return true
						}
						return false
					})
					g.turns[x] = inLoop
					g.sites[target] = append(g.sites[target], site{f, inLoop})
				}
			case *ast.ForStmt:
				g.loops[f] = true
			}
		})
	}
	o.calling = g
}

// reaches reports whether calling `from` can end up in `to`: true for both ends of a recursion.
func (g *callGraph) reaches(from, to *ownFunc) bool {
	key := [2]*ownFunc{from, to}
	if known, ok := g.cached[key]; ok {
		return known
	}
	seen := map[*ownFunc]bool{}
	var walk func(f *ownFunc) bool
	walk = func(f *ownFunc) bool {
		for _, next := range g.calls[f] {
			if next == to || !seen[next] && func() bool { seen[next] = true; return walk(next) }() {
				return true
			}
		}
		return false
	}
	found := walk(from)
	g.cached[key] = found
	return found
}

// repeats reports a function that may run any number of times: it recurses, is a closure
// or value-passed callback (whose call count is unknown, R14), or some call of it stands in
// a loop or in a function that repeats.
func (o *ownership) repeats(f *ownFunc, seen map[*ownFunc]bool) bool {
	if f.name == nil || o.asValue[f.name] {
		return true
	}
	g := o.calling
	if g.reaches(f, f) {
		return true
	}
	if seen[f] {
		return false
	}
	seen[f] = true
	return slices.ContainsFunc(g.sites[f], func(s site) bool { return s.inLoop || o.repeats(s.from, seen) })
}

// mayCopyAt reports that a copy of argument at of this call is worth making if the caller
// still wants the list: the callee repeats and updates it, and the caller runs once.
func (o *ownership) mayCopyAt(call *ast.CallExpr, target *ownFunc, at int) bool {
	p := target.params[at]
	if p == nil || len(o.fields(p.Type())) == 0 || !o.mutates[p] {
		return false
	}
	g := o.calling
	if !g.loops[target] && !g.reaches(target, target) {
		return false
	}
	// the innermost function (named or closure) holding the call; skip immediate IIFEs
	// (`o.inline`) since they execute at most once inline with their enclosing function.
	var holder *ownFunc
	for f, span := range g.spans {
		if f.literal != nil && o.inline[f.literal] != nil {
			continue
		}
		if span[0] <= call.Pos() && call.End() <= span[1] && (holder == nil || span[0] > g.spans[holder][0]) {
			holder = f
		}
	}
	return holder != nil && !g.turns[call] && !o.repeats(holder, map[*ownFunc]bool{})
}

// spread carries "is updated" back along the ways a list gets to where it is updated.
func (o *ownership) spread() (changed bool) {
	mark := func(e ast.Expr) {
		for _, p := range o.pathsOf(e) {
			if !o.mutates[p.v] {
				o.mutates[p.v], changed = true, true
			}
		}
	}
	for _, call := range o.calls {
		if target := o.callee(call); target != nil {
			for i, arg := range call.Args {
				if i < len(target.params) && target.params[i] != nil && o.mutates[target.params[i]] {
					mark(arg)
				}
			}
		}
	}
	for _, d := range o.defs {
		if o.mutates[d.to.v] && d.from != nil {
			mark(d.from)
		}
	}
	return changed
}

// copiesNeeded chooses the arguments to copy. It must look before anything is rewritten.
func (o *ownership) copiesNeeded() (out []argument) {
	for a, wanted := range o.boundary {
		target := o.callee(a.call)
		arg := a.call.Args[a.at]
		// A caller that reads on must pass a copy, or it would see the updates. One that only
		// cannot show its list is its own needs one just when that lets the callee update.
		p := target.params[a.at]
		needed := wanted
		for _, field := range o.fields(p.Type()) {
			needed = needed || !o.fresh(arg, field) && !o.shared[ownPath{p, field}]
		}
		if needed {
			out = append(out, a)
		}
	}
	return out
}

// insert writes the copies the analysis counted on.
func (o *ownership) insert(wanted []argument) {
	for _, a := range wanted {
		a.call.Args[a.at] = o.copyOf(o.callee(a.call).params[a.at].Type(), a.call.Args[a.at])
		o.r.counts["copied-once"]++
	}
}

// copyOf writes a copy of a list, or of a record with a copy of each list in it.
func (o *ownership) copyOf(t types.Type, value ast.Expr) ast.Expr {
	clone := func(e ast.Expr) ast.Expr {
		return &ast.CallExpr{Fun: &ast.SelectorExpr{X: e, Sel: ident("Clone")}}
	}
	if isList(t) {
		return clone(value)
	}
	// func(c__ T) T { c__.a.b = c__.a.b.Clone(); return c__ }(value)
	// R14: emit proper qualified type AST (e.g. `rt.List[rt.Int]`, `rt.Result[T]`).
	name := ident("c__")
	typ := typeExpr(t)
	var body []ast.Stmt
	for _, field := range o.fields(t) {
		var at ast.Expr = name
		for part := range strings.SplitSeq(field, ".") {
			at = &ast.SelectorExpr{X: at, Sel: ident(part)}
		}
		body = append(body, &ast.AssignStmt{Lhs: []ast.Expr{at}, Tok: token.ASSIGN, Rhs: []ast.Expr{clone(at)}})
	}
	body = append(body, &ast.ReturnStmt{Results: []ast.Expr{name}})
	return &ast.CallExpr{Fun: &ast.FuncLit{
		Type: &ast.FuncType{Params: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{name}, Type: typ}}}, Results: &ast.FieldList{List: []*ast.Field{{Type: typ}}}},
		Body: &ast.BlockStmt{List: body},
	}, Args: []ast.Expr{value}}
}
