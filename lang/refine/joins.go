// Lists made only to be joined at once are not made.
package refine

import (
	"go/ast"
	"go/types"
	"slices"
)

// prefixes recognizes single-allocation prefix permutations before `inPlace`, so `inPlace`
// can turn them into zero-allocation in-place operations when the list is unshared:
//   - `p.Take(n).Reverse().Concat(p.Drop(n))` -> `p.ReversePrefix(n)`
//   - `p.Take(n).Drop(1).Concat(rt.ListOf(p.At(0))).Concat(p.Drop(n))` -> `p.RotateLeftPrefix(n)`
func (r *refiner) prefixes(file *ast.File) {
	// method takes apart `x.name(a)`, with no argument for Reverse
	method := func(e ast.Expr, name string, arguments int) (ast.Expr, []ast.Expr, bool) {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok || len(call.Args) != arguments || call.Ellipsis.IsValid() {
			return nil, nil, false
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != name {
			return nil, nil, false
		}
		return sel.X, call.Args, true
	}
	isConstInt := func(e ast.Expr, want int64) bool {
		e = ast.Unparen(e)
		if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 {
			e = ast.Unparen(c.Args[0])
		}
		if lit, ok := e.(*ast.BasicLit); ok && lit.Value == "0" && want == 0 {
			return true
		}
		if lit, ok := e.(*ast.BasicLit); ok && lit.Value == "1" && want == 1 {
			return true
		}
		return false
	}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		outerLeft, rest, ok := method(call, "Concat", 1)
		if !ok {
			return true
		}
		again, second, fine := method(rest[0], "Drop", 1)
		if !fine {
			return true
		}
		// Pattern 1: `p.Take(n).Reverse().Concat(p.Drop(n))` -> `p.ReversePrefix(n)`
		if taken, _, ok := method(outerLeft, "Reverse", 0); ok {
			if whole, first, ok := method(taken, "Take", 1); ok {
				if t := r.info.TypeOf(whole); t != nil && isList(t) && types.ExprString(whole) == types.ExprString(again) && types.ExprString(first[0]) == types.ExprString(second[0]) {
					call.Fun = &ast.SelectorExpr{X: whole, Sel: ast.NewIdent("ReversePrefix")}
					call.Args = first
					r.counts["prefix-reversed"]++
					return true
				}
			}
		}
		// Pattern 2: `p.Take(n).Drop(1).Concat(rt.ListOf[T](p.At(0))).Concat(p.Drop(n))` -> `p.RotateLeftPrefix(n)`
		if midLeft, midArgs, ok := method(outerLeft, "Concat", 1); ok {
			if dropped, dropArgs, ok := method(midLeft, "Drop", 1); ok && isConstInt(dropArgs[0], 1) {
				if whole, first, ok := method(dropped, "Take", 1); ok {
					if t := r.info.TypeOf(whole); t != nil && isList(t) && types.ExprString(whole) == types.ExprString(again) && types.ExprString(first[0]) == types.ExprString(second[0]) {
						// Verify midArgs[0] is `rt.ListOf[...](p.At(0))`.
						if listCall, ok := ast.Unparen(midArgs[0]).(*ast.CallExpr); ok && len(listCall.Args) == 1 && !listCall.Ellipsis.IsValid() {
							fun := ast.Unparen(listCall.Fun)
							if idx, ok := fun.(*ast.IndexExpr); ok {
								fun = ast.Unparen(idx.X)
							}
							if sel, ok := fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "ListOf" {
								if pkg, ok := r.object(sel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
									if atRecv, atArgs, ok := method(listCall.Args[0], "At", 1); ok && isConstInt(atArgs[0], 0) && types.ExprString(atRecv) == types.ExprString(whole) {
										call.Fun = &ast.SelectorExpr{X: whole, Sel: ast.NewIdent("RotateLeftPrefix")}
										call.Args = first
										r.counts["prefix-rotated"]++
										return true
									}
								}
							}
						}
					}
				}
			}
		}
		return true
	})
}

// joins rewrites `a.Reverse().Concat(b)` and `a.Concat(b).Concat(c)`, whose inner list nothing
// else can see, into one call that makes the result directly. It runs after the passes that
// update in place, which have first claim on a list nothing else holds.
func (r *refiner) joins(file *ast.File) {
	var calls []*ast.CallExpr
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			calls = append(calls, call)
		}
		return true
	})
	// inner calls first, so that a long chain folds into one
	for _, call := range slices.Backward(calls) {
		outer, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || outer.Sel.Name != "Concat" || len(call.Args) != 1 {
			continue
		}
		made, ok := outer.X.(*ast.CallExpr)
		if !ok {
			continue
		}
		inner, ok := made.Fun.(*ast.SelectorExpr)
		if !ok || made.Ellipsis.IsValid() {
			continue
		}
		if t := r.info.TypeOf(inner.X); t == nil || !isList(t) {
			continue
		}
		switch inner.Sel.Name {
		case "Reverse":
			outer.X, outer.Sel = inner.X, ast.NewIdent("ReverseConcat")
		case "Concat", "Joined":
			outer.X, outer.Sel = inner.X, ast.NewIdent("Joined")
			call.Args = append(slices.Clone(made.Args), call.Args...)
		default:
			continue
		}
		r.counts["joined"]++
	}
}
