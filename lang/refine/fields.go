// A record built only to be read field by field is not a second holder of what it holds.
//
//	counted := World{Tasks: w.Tasks, Queued: w.Queued.Add(1)}
//	... counted.Tasks.Set(id, t)
//
// reads `w.Tasks.Set(id, t)`, and `counted` no longer holds the list. Values never change, so
// the two say the same; but while a record holds a list, updating it must copy it.
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// scalarFields stops a record that is only read field by field from keeping its lists shared, so updates write in place.
func (r *refiner) scalarFields(file *ast.File) {
	eachList(file, func(list []ast.Stmt) []ast.Stmt {
		for i, s := range list {
			name, literal := recordDefinition(s)
			if literal == nil {
				continue
			}
			x, ok := r.object(name).(*types.Var)
			if !ok || x.Parent() == nil || x.Pkg() != nil && x.Parent() == x.Pkg().Scope() {
				continue
			}
			r.readThrough(x, literal, &ast.BlockStmt{List: list[i+1:]})
		}
		return list
	})
}

// recordDefinition matches `x := T{...}` and `var x T = T{...}`.
func recordDefinition(s ast.Stmt) (*ast.Ident, *ast.CompositeLit) {
	var left, right ast.Expr
	switch s := s.(type) {
	case *ast.AssignStmt:
		if s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			return nil, nil
		}
		left, right = s.Lhs[0], s.Rhs[0]
	case *ast.DeclStmt:
		g, ok := s.Decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
			return nil, nil
		}
		v := g.Specs[0].(*ast.ValueSpec)
		if len(v.Names) != 1 || len(v.Values) != 1 {
			return nil, nil
		}
		left, right = v.Names[0], v.Values[0]
	}
	name, _ := left.(*ast.Ident)
	literal, _ := right.(*ast.CompositeLit)
	if name == nil {
		return nil, nil
	}
	return name, literal
}

// path reports a variable, or fields of one, and the variable: reading it again costs
// nothing and gives the same.
func (r *refiner) path(e ast.Expr) types.Object {
	switch e := e.(type) {
	case *ast.Ident:
		v, ok := r.info.Uses[e].(*types.Var)
		if !ok || v.Pkg() != nil && v.Parent() == v.Pkg().Scope() {
			return nil
		}
		return v
	case *ast.SelectorExpr:
		if s := r.info.Selections[e]; s != nil && s.Kind() == types.FieldVal {
			return r.path(e.X)
		}
	}
	return nil
}

// holdsStorage reports a type with a list or a dictionary somewhere in it.
func holdsStorage(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	if named, ok := t.(*types.Named); ok {
		if p := named.Obj().Pkg(); p != nil && p.Path() == "lang/rt" {
			return named.Obj().Name() == "List" || named.Obj().Name() == "Dict"
		}
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for field := range s.Fields() {
		if holdsStorage(field.Type(), seen) {
			return true
		}
	}
	return false
}

// readThrough replaces `x.F` with what x was built from, and drops fields of x that nothing reads any more.
func (r *refiner) readThrough(x *types.Var, literal *ast.CompositeLit, rest *ast.BlockStmt) {
	// every use of x reads a field of it, or discards it
	whole := false
	changed := map[types.Object]bool{}
	walk(rest, func(n ast.Node, parents []ast.Node) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, l := range n.Lhs {
				for root := l; root != nil; {
					if o := r.object(root); o != nil {
						if n.Tok != token.DEFINE {
							changed[o] = true
						}
						break
					}
					sel, ok := root.(*ast.SelectorExpr)
					if !ok {
						break
					}
					root = sel.X
				}
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND { // through a pointer anything may be changed
				for root := n.X; root != nil; {
					if o := r.object(root); o != nil {
						changed[o] = true
						break
					}
					sel, ok := root.(*ast.SelectorExpr)
					if !ok {
						break
					}
					root = sel.X
				}
			}
		case *ast.IncDecStmt: // R12: source++ mutates source
			if o := r.rootObj(n.X); o != nil {
				changed[o] = true
			}
		case *ast.SelectorExpr: // R12: pointer-receiver method call mutates source
			if r.isPtrMethodCall(n) {
				if o := r.rootObj(n.X); o != nil {
					changed[o] = true
				}
			}
		case *ast.Ident:
			if r.info.Uses[n] != x {
				return
			}
			// R12: never read-through a record field inside a closure, where `source` may be
			// mutated in an enclosing loop after the closure is constructed.
			if inside[*ast.FuncLit](parents) {
				whole = true
				return
			}
			switch p := parents[len(parents)-1].(type) {
			case *ast.SelectorExpr:
				if s := r.info.Selections[p]; p.X == n && s != nil && s.Kind() == types.FieldVal {
					return
				}
			case *ast.AssignStmt:
				if len(p.Lhs) == 1 && len(p.Rhs) == 1 && p.Rhs[0] == n {
					if blank, ok := p.Lhs[0].(*ast.Ident); ok && blank.Name == "_" {
						return
					}
				}
			}
			whole = true
		}
	})
	if whole || changed[x] {
		return
	}
	for i := 0; i < len(literal.Elts); i++ {
		element, ok := literal.Elts[i].(*ast.KeyValueExpr)
		if !ok {
			return
		}
		key, ok := element.Key.(*ast.Ident)
		source := r.path(element.Value)
		if !ok || source == nil || changed[source] || !holdsStorage(r.info.Types[element.Value].Type, map[types.Type]bool{}) {
			continue
		}
		if r.hidden(element.Value, rest) {
			continue
		}
		replaced := 0
		replace := func(e ast.Expr) ast.Expr {
			if sel, ok := e.(*ast.SelectorExpr); ok && sel.Sel.Name == key.Name && r.object(sel.X) == x {
				replaced++
				return clonePathExpr(element.Value)
			}
			return e
		}
		rewriteExprs(rest, replace)
		if replaced == 0 {
			continue
		}
		r.counts["read-through"]++
		// The field may go only if nothing reads it still: in a place not rewritten above,
		// a read would find it empty.
		left := false
		ast.Inspect(rest, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == key.Name && r.object(sel.X) == x {
				left = true
			}
			return !left
		})
		if !left {
			literal.Elts = slices.Delete(literal.Elts, i, i+1)
			i--
		}
	}
}

// rewriteExprs puts f(e) in place of each expression e under a node.
func rewriteExprs(root ast.Node, f func(ast.Expr) ast.Expr) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			n.X = f(n.X)
		case *ast.CallExpr:
			n.Fun = f(n.Fun)
			for i := range n.Args {
				n.Args[i] = f(n.Args[i])
			}
		case *ast.AssignStmt:
			for i := range n.Rhs {
				n.Rhs[i] = f(n.Rhs[i])
			}
		case *ast.ReturnStmt:
			for i := range n.Results {
				n.Results[i] = f(n.Results[i])
			}
		case *ast.KeyValueExpr:
			n.Value = f(n.Value)
		case *ast.CompositeLit:
			for i := range n.Elts {
				n.Elts[i] = f(n.Elts[i])
			}
		case *ast.ValueSpec:
			for i := range n.Values {
				n.Values[i] = f(n.Values[i])
			}
		case *ast.BinaryExpr:
			n.X, n.Y = f(n.X), f(n.Y)
		case *ast.UnaryExpr:
			n.X = f(n.X)
		case *ast.ParenExpr:
			n.X = f(n.X)
		case *ast.IfStmt:
			n.Cond = f(n.Cond)
		case *ast.RangeStmt:
			n.X = f(n.X)
		case *ast.IndexExpr:
			n.X, n.Index = f(n.X), f(n.Index)
		}
		return true
	})
}

// clonePathExpr creates a fresh AST copy of a variable/field selector chain so multiple
// substituted call sites never alias the same mutable AST node (R12).
func clonePathExpr(e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case *ast.Ident:
		return ast.NewIdent(x.Name)
	case *ast.SelectorExpr:
		return &ast.SelectorExpr{X: clonePathExpr(x.X), Sel: ast.NewIdent(x.Sel.Name)}
	default:
		return e
	}
}

// hidden reports that something declared under a node has the name of a variable the
// expression reads, so that writing the expression there might read the other one.
func (r *refiner) hidden(e ast.Expr, under ast.Node) bool {
	for {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			break
		}
		e = sel.X
	}
	root, ok := e.(*ast.Ident)
	if !ok {
		return true
	}
	found := false
	ast.Inspect(under, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == root.Name && r.info.Defs[id] != nil {
			found = true
		}
		return !found
	})
	return found
}
