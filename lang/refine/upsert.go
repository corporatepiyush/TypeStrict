// Reading a key and then writing it walks the tree twice:
//
//	counts = counts.SetOwned(k, counts.Get(k).OrElse(0).Add(1))
//
// becomes one walk that hands what it finds to the expression:
//
//	counts = counts.ChangeOwned(k, func(found rt.Option[rt.Int]) rt.Int { return found.OrElse(0).Add(1) })
//
// Only for a dictionary updated in place, a key that is a plain name, and an expression that
// mentions the dictionary nowhere else.
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
)

// changing are the updates that have a form taking a function of the old value.
var changing = map[string]string{"SetOwned": "ChangeOwned", "Put": "Update"}

// upsert rewrites a set whose value reads the same key.
func (r *refiner) upsert(file *ast.File) {
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || changing[sel.Sel.Name] == "" || !r.dictionary(sel.X) {
			return true
		}
		key, ok := call.Args[0].(*ast.Ident)
		if !ok {
			return true
		}
		of := types.ExprString(sel.X)
		var reads []*ast.CallExpr
		mentions := 0
		ast.Inspect(call.Args[1], func(m ast.Node) bool {
			if e, ok := m.(ast.Expr); ok && types.ExprString(e) == of {
				mentions++
				return false
			}
			get, ok := m.(*ast.CallExpr)
			if !ok || len(get.Args) != 1 {
				return true
			}
			s, ok := get.Fun.(*ast.SelectorExpr)
			if at, isName := get.Args[0].(*ast.Ident); ok && isName && s.Sel.Name == "Get" && types.ExprString(s.X) == of && at.Name == key.Name && r.object(at) == r.object(key) {
				reads = append(reads, get)
			}
			return true
		})
		if len(reads) != 1 || mentions != 1 {
			return true
		}
		value := r.info.TypeOf(call.Args[1])
		if value == nil {
			return true
		}
		option := r.info.TypeOf(reads[0])
		named := func(t types.Type) ast.Expr {
			return ast.NewIdent(types.TypeString(t, func(p *types.Package) string {
				if p.Path() == "main" {
					return ""
				}
				return p.Name()
			}))
		}
		found := ast.NewIdent("found__")
		body := call.Args[1]
		replace(&body, reads[0], found)
		call.Args[1] = &ast.FuncLit{
			Type: &ast.FuncType{
				Params:  &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{found}, Type: named(option)}}},
				Results: &ast.FieldList{List: []*ast.Field{{Type: named(value)}}},
			},
			Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Return: token.NoPos, Results: []ast.Expr{body}}}},
		}
		sel.Sel = ident(changing[sel.Sel.Name])
		r.counts["one-walk"]++
		return false
	})
}

// dictionary reports a value of the runtime's dictionary type, or a pointer to one.
func (r *refiner) dictionary(e ast.Expr) bool {
	t := r.info.TypeOf(e)
	if t == nil {
		return false
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	n, ok := t.(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "lang/rt" && n.Obj().Name() == "Dict"
}

// replace puts `with` where `old` is, anywhere under the expression.
func replace(root *ast.Expr, old, with ast.Expr) {
	if *root == old {
		*root = with
		return
	}
	ast.Inspect(*root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if x.X == old {
				x.X = with
			}
		case *ast.CallExpr:
			for i, a := range x.Args {
				if a == old {
					x.Args[i] = with
				}
			}
		case *ast.BinaryExpr:
			if x.X == old {
				x.X = with
			}
			if x.Y == old {
				x.Y = with
			}
		case *ast.UnaryExpr:
			if x.X == old {
				x.X = with
			}
		case *ast.ParenExpr:
			if x.X == old {
				x.X = with
			}
		case *ast.KeyValueExpr:
			if x.Value == old {
				x.Value = with
			}
		case *ast.CompositeLit:
			for i, a := range x.Elts {
				if a == old {
					x.Elts[i] = with
				}
			}
		}
		return true
	})
}
