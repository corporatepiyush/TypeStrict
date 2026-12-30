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

// dictChain resolves a pure variable/field selector chain (e.g. `d`, `s.D`) to its
// root `types.Object` and dot-joined field path so shadowed locals never match (R5).
func (r *refiner) dictChain(e ast.Expr) (types.Object, string, bool) {
	e = ast.Unparen(e)
	if id, ok := e.(*ast.Ident); ok {
		obj := r.object(id)
		if obj == nil {
			return nil, "", false
		}
		return obj, "", true
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return nil, "", false
	}
	s := r.info.Selections[sel]
	if s == nil || s.Kind() != types.FieldVal {
		return nil, "", false
	}
	root, path, ok := r.dictChain(sel.X)
	if !ok {
		return nil, "", false
	}
	if path == "" {
		return root, sel.Sel.Name, true
	}
	return root, path + "." + sel.Sel.Name, true
}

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
		if !ok || r.object(key) == nil {
			return true
		}
		// R5: identify the dictionary by root types.Object + field sequence, NOT text.
		rootObj, fieldPath, ok := r.dictChain(sel.X)
		if !ok {
			return true
		}
		var reads []*ast.CallExpr
		mentions := 0
		unsafe := false
		walk(call.Args[1], func(m ast.Node, parents []ast.Node) {
			if unsafe {
				return
			}
			if id, ok := m.(*ast.Ident); ok && r.object(id) == rootObj {
				// Count every mention of rootObj (must only be the one `d.Get(k)` receiver).
				// Check whether this id is the root of `s.X` inside a matching `Get(k)`.
				mentions++
			}
			get, ok := m.(*ast.CallExpr)
			if !ok || len(get.Args) != 1 {
				return
			}
			s, ok := get.Fun.(*ast.SelectorExpr)
			if !ok || s.Sel.Name != "Get" {
				return
			}
			at, isName := get.Args[0].(*ast.Ident)
			if !isName || r.object(at) != r.object(key) {
				return
			}
			gRoot, gPath, gOk := r.dictChain(s.X)
			if gOk && gRoot == rootObj && gPath == fieldPath {
				// Reject if inside a non-immediate closure whose execution timing may differ.
				for _, p := range parents {
					if lit, isLit := p.(*ast.FuncLit); isLit {
						isImm := false
						for _, pp := range parents {
							if c, okC := pp.(*ast.CallExpr); okC && immediate(c) == lit {
								isImm = true
							}
						}
						if !isImm {
							unsafe = true
							return
						}
					}
				}
				reads = append(reads, get)
			}
		})
		if unsafe || len(reads) != 1 || mentions != 1 {
			return true
		}
		value := r.info.TypeOf(call.Args[1])
		if value == nil {
			return true
		}
		option := r.info.TypeOf(reads[0])
		found := ast.NewIdent("found__")
		body := call.Args[1]
		if !replace(&body, reads[0], found) {
			return true
		}
		call.Args[1] = &ast.FuncLit{
			Type: &ast.FuncType{
				Params:  &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{found}, Type: typeExpr(option)}}},
				Results: &ast.FieldList{List: []*ast.Field{{Type: typeExpr(value)}}},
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

// replace puts `with` where `old` is, traversing every AST expression position (R5).
func replace(root *ast.Expr, old, with ast.Expr) bool {
	if *root == old {
		*root = with
		return true
	}
	replaced := false
	sub := func(slot *ast.Expr) {
		if *slot == old {
			*slot = with
			replaced = true
		}
	}
	ast.Inspect(*root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			sub(&x.X)
		case *ast.CallExpr:
			sub(&x.Fun)
			for i := range x.Args {
				sub(&x.Args[i])
			}
		case *ast.BinaryExpr:
			sub(&x.X)
			sub(&x.Y)
		case *ast.UnaryExpr:
			sub(&x.X)
		case *ast.ParenExpr:
			sub(&x.X)
		case *ast.StarExpr:
			sub(&x.X)
		case *ast.IndexExpr:
			sub(&x.X)
			sub(&x.Index)
		case *ast.IndexListExpr:
			sub(&x.X)
			for i := range x.Indices {
				sub(&x.Indices[i])
			}
		case *ast.SliceExpr:
			sub(&x.X)
			if x.Low != nil {
				sub(&x.Low)
			}
			if x.High != nil {
				sub(&x.High)
			}
			if x.Max != nil {
				sub(&x.Max)
			}
		case *ast.TypeAssertExpr:
			sub(&x.X)
		case *ast.KeyValueExpr:
			sub(&x.Key)
			sub(&x.Value)
		case *ast.CompositeLit:
			for i := range x.Elts {
				sub(&x.Elts[i])
			}
		case *ast.ReturnStmt:
			for i := range x.Results {
				sub(&x.Results[i])
			}
		case *ast.AssignStmt:
			for i := range x.Lhs {
				sub(&x.Lhs[i])
			}
			for i := range x.Rhs {
				sub(&x.Rhs[i])
			}
		case *ast.ValueSpec:
			for i := range x.Values {
				sub(&x.Values[i])
			}
		case *ast.ExprStmt:
			sub(&x.X)
		case *ast.IfStmt:
			sub(&x.Cond)
		case *ast.SwitchStmt:
			if x.Tag != nil {
				sub(&x.Tag)
			}
		case *ast.CaseClause:
			for i := range x.List {
				sub(&x.List[i])
			}
		}
		return true
	})
	return replaced
}
