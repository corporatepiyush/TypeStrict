// Removes what stage one writes to be safe and turns out not to need. Stage one writes
// `_ = x` after every declaration, because a name a program never reads would otherwise stop
// the Go compiling; here it is known which names are read, so only those keep it.
//
// Every removal here leaves what compiles compiling, so nothing is checked again.
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// tidy drops needless discards and self-assignments, and the `else` after a branch that left.
func tidy(file *ast.File, info *types.Info) (changed int) {
	// read holds the variables some expression looks at: not as the target of an assignment,
	// not only to be discarded, and not solely as the RHS of a self-assignment `x = x`.
	written, discarded, selfRhs := map[*ast.Ident]bool{}, map[*ast.Ident]bool{}, map[*ast.Ident]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if id, ok := l.(*ast.Ident); ok {
					written[id] = true
				}
			}
			if discards(x) {
				discarded[x.Rhs[0].(*ast.Ident)] = true
			}
			if x.Tok == token.ASSIGN && len(x.Lhs) == len(x.Rhs) {
				for idx := range x.Lhs {
					l, lok := x.Lhs[idx].(*ast.Ident)
					r, rok := x.Rhs[idx].(*ast.Ident)
					if lok && rok && info.Uses[l] != nil && info.Uses[l] == info.Uses[r] {
						selfRhs[r] = true
					}
				}
			}
		case *ast.IncDecStmt:
			if id, ok := x.X.(*ast.Ident); ok {
				written[id] = true
			}
		}
		return true
	})
	read := map[types.Object]bool{}
	for id, o := range info.Uses {
		if !written[id] && !discarded[id] && !selfRhs[id] {
			read[o] = true
		}
	}
	// a parameter or a package's variable need not be read at all
	free := map[types.Object]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if f, ok := n.(*ast.FuncType); ok && f.Params != nil {
			for _, field := range f.Params.List {
				for _, name := range field.Names {
					free[info.Defs[name]] = true
				}
			}
		}
		return true
	})
	// a name assigned again must keep being declared
	assigned := map[types.Object]bool{}
	for id := range written {
		if o := info.Uses[id]; o != nil {
			assigned[o] = true
		}
	}
	dropped := map[types.Object]bool{} // names turned into `_`, whose discards go too
	needless := func(s ast.Stmt) bool {
		a, ok := s.(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return false
		}
		from, ok := a.Rhs[0].(*ast.Ident)
		if !ok {
			return false
		}
		o, variable := info.Uses[from].(*types.Var)
		if discards(a) && variable && dropped[o] {
			return true
		}
		if discards(a) {
			return variable && (read[o] || free[o] || o.Parent() == o.Pkg().Scope())
		}
		to, ok := a.Lhs[0].(*ast.Ident)
		return ok && variable && info.Uses[to] == o && (read[o] || free[o] || o.Parent() == o.Pkg().Scope()) // x = x
	}
	rewrite := func(list []ast.Stmt) []ast.Stmt {
		out := list[:0:0]
		for _, s := range list {
			if needless(s) {
				changed++
				continue
			}
			// Drop no-op self-assignment lanes from multi-assignments:
			// `a, b, c = a, b + 1, c` -> `b = b + 1`.
			if a, ok := s.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && len(a.Lhs) == len(a.Rhs) && len(a.Lhs) > 1 {
				lhsCount := map[types.Object]int{}
				for _, l := range a.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						if o := info.Uses[id]; o != nil {
							lhsCount[o]++
						}
					}
				}
				var keepL, keepR []ast.Expr
				droppedLane := false
				for idx := range a.Lhs {
					l, lok := a.Lhs[idx].(*ast.Ident)
					r, rok := a.Rhs[idx].(*ast.Ident)
					o := info.Uses[l]
					if lok && rok && o != nil && o == info.Uses[r] && lhsCount[o] == 1 {
						// Only drop a self-assign lane when the variable is a parameter, package global,
						// or still read elsewhere (avoiding Go "declared and not used" on dead locals).
						if v, ok := o.(*types.Var); ok && (free[o] || read[o] || v.Parent() == v.Pkg().Scope()) {
							droppedLane = true
							changed++
							continue
						}
					}
					keepL = append(keepL, a.Lhs[idx])
					keepR = append(keepR, a.Rhs[idx])
				}
				if droppedLane {
					if len(keepL) == 0 {
						continue
					}
					a.Lhs, a.Rhs = keepL, keepR
				}
			}
			if branch, ok := s.(*ast.IfStmt); ok && branch.Init == nil && leaves(branch.Body) {
				switch other := branch.Else.(type) {
				case *ast.BlockStmt:
					// only if nothing it declares would then meet another of the same name
					if !declares(other.List) {
						branch.Else = nil
						out = append(append(out, branch), other.List...)
						changed++
						continue
					}
				case *ast.IfStmt:
					branch.Else = nil
					out = append(out, branch, other)
					changed++
					continue
				}
			}
			out = append(out, s)
		}
		return out
	}
	// `a, b := f()` with a never read is `_, b := f()`, if something is still declared
	ast.Inspect(file, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) < 2 {
			return true
		}
		var unused []*ast.Ident
		kept := 0
		for _, l := range a.Lhs {
			id, ok := l.(*ast.Ident)
			if !ok || id.Name == "_" {
				continue
			}
			if o := info.Defs[id]; o != nil && !read[o] && !assigned[o] {
				unused = append(unused, id)
			} else if o != nil {
				kept++
			}
		}
		if kept > 0 {
			for _, id := range unused {
				dropped[info.Defs[id]] = true
				id.Name = "_"
				changed++
			}
		}
		return true
	})
	// inner blocks first, so that what moves out of an `else` is already tidy
	var nodes []ast.Node
	ast.Inspect(file, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			nodes = append(nodes, n)
		}
		return true
	})
	for _, node := range slices.Backward(nodes) {
		switch x := node.(type) {
		case *ast.BlockStmt:
			x.List = rewrite(x.List)
		case *ast.CaseClause:
			x.Body = rewrite(x.Body)
		case *ast.CommClause:
			x.Body = rewrite(x.Body)
		}
	}
	return changed
}

// discards reports `_ = x`.
func discards(a *ast.AssignStmt) bool {
	if a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return false
	}
	blank, ok := a.Lhs[0].(*ast.Ident)
	_, name := a.Rhs[0].(*ast.Ident)
	return ok && blank.Name == "_" && name
}

// leaves reports a block that never reaches its end.
func leaves(b *ast.BlockStmt) bool {
	if len(b.List) == 0 {
		return false
	}
	switch s := b.List[len(b.List)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return s.Tok != token.FALLTHROUGH
	case *ast.ExprStmt:
		c, ok := s.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		id, ok := c.Fun.(*ast.Ident)
		return ok && id.Name == "panic"
	}
	return false
}

// declares reports a name introduced directly in a list of statements.
func declares(list []ast.Stmt) bool {
	for _, s := range list {
		switch x := s.(type) {
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				return true
			}
		case *ast.DeclStmt, *ast.LabeledStmt:
			return true
		}
	}
	return false
}

// chains makes one call of `a.Concat(b).Concat(c)` on bytes, which allocated at each link.
func (r *refiner) chains(file *ast.File) {
	bytes := func(e ast.Expr) bool {
		n, ok := r.info.TypeOf(e).(*types.Named)
		return ok && n.Obj().Name() == "Bytes" && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "lang/rt"
	}
	link := func(e ast.Expr) (ast.Expr, ast.Expr, bool) {
		c, ok := e.(*ast.CallExpr)
		if !ok || len(c.Args) != 1 {
			return nil, nil, false
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Concat" || !bytes(sel.X) {
			return nil, nil, false
		}
		return sel.X, c.Args[0], true
	}
	var replace func(e ast.Expr) ast.Expr
	replace = func(e ast.Expr) ast.Expr {
		var parts []ast.Expr
		at := e
		for {
			before, last, ok := link(at)
			if !ok {
				break
			}
			parts = append(parts, last)
			at = before
		}
		if len(parts) < 2 {
			return e
		}
		parts = append(parts, at)
		slices.Reverse(parts)
		r.counts["joined"]++
		return call("rt", "ConcatBytes", parts...)
	}
	rewriteExprs(file, replace)
}

// tags asks which case a union's value is by its type, where the program asked by the tag's text.
func (r *refiner) tags(file *ast.File) {
	// cases holds, for each union, the unique case type behind each tag (R17: skip blank
	// type specs and mark ambiguous duplicate tags so `tags` never mis-rewrites shared tags).
	cases := map[*types.Interface]map[string]*types.Named{}
	ambiguous := map[*types.Interface]map[string]bool{}
	var unions []*types.Interface
	for _, d := range file.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.TYPE {
			for _, s := range g.Specs {
				ts := s.(*ast.TypeSpec)
				if ts.Name.Name == "_" {
					continue
				}
				def := r.info.Defs[ts.Name]
				if def == nil {
					continue
				}
				if i, ok := def.Type().Underlying().(*types.Interface); ok {
					unions = append(unions, i)
				}
			}
		}
	}
	for _, d := range file.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv == nil || f.Name.Name != "Tag__" || f.Body == nil || len(f.Body.List) != 1 {
			continue
		}
		ret, ok := f.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		lit, ok := ret.Results[0].(*ast.BasicLit)
		method, is := r.info.Defs[f.Name].(*types.Func)
		if !ok || !is {
			continue
		}
		named, ok := method.Signature().Recv().Type().(*types.Named)
		if !ok || named.TypeParams().Len() > 0 {
			continue // a generic union keeps its tag: the case's type arguments are not at hand
		}
		for _, u := range unions {
			if types.Implements(named, u) {
				if cases[u] == nil {
					cases[u] = map[string]*types.Named{}
				}
				if prev, exists := cases[u][lit.Value]; exists && prev != named {
					if ambiguous[u] == nil {
						ambiguous[u] = map[string]bool{}
					}
					ambiguous[u][lit.Value] = true
				} else {
					cases[u][lit.Value] = named
				}
			}
		}
	}
	rewriteExprs(file, func(e ast.Expr) ast.Expr {
		b, ok := e.(*ast.BinaryExpr)
		if !ok || b.Op != token.EQL && b.Op != token.NEQ {
			return e
		}
		c, ok := b.X.(*ast.CallExpr)
		lit, is := b.Y.(*ast.BasicLit)
		if !ok || !is || len(c.Args) != 0 {
			return e
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Tag__" {
			return e
		}
		t := r.info.TypeOf(sel.X)
		if t == nil {
			return e
		}
		u, ok := t.Underlying().(*types.Interface)
		if !ok || cases[u] == nil || cases[u][lit.Value] == nil || ambiguous[u][lit.Value] {
			return e
		}
		r.counts["tags"]++
		test := ast.Expr(&ast.CallExpr{
			Fun:  &ast.IndexExpr{X: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Is")}, Index: ident(cases[u][lit.Value].Obj().Name())},
			Args: []ast.Expr{sel.X},
		})
		if b.Op == token.NEQ {
			test = &ast.UnaryExpr{Op: token.NOT, X: test}
		}
		return test
	})
}
