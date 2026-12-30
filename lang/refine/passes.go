// The rewrites. Each states what it needs to be true before it changes anything.
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// eachList visits every statement list, outermost first, and lets f rebuild it.
func eachList(file *ast.File, f func([]ast.Stmt) []ast.Stmt) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch b := n.(type) {
		case *ast.BlockStmt:
			b.List = f(b.List)
		case *ast.CaseClause:
			b.Body = f(b.Body)
		}
		return true
	})
}

// object is the variable or function a name stands for, or nil for anything that is not a plain name.
func (r *refiner) object(e ast.Expr) types.Object {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	if o := r.info.Uses[id]; o != nil {
		return o
	}
	return r.info.Defs[id]
}

// walk calls f with every node under root and the chain of its parents.
func walk(root ast.Node, f func(n ast.Node, parents []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		f(n, stack)
		stack = append(stack, n)
		return true
	})
}

// inside reports whether any enclosing node is a T, such as a loop or a function literal.
func inside[T ast.Node](parents []ast.Node) bool {
	for _, p := range parents {
		if _, ok := p.(T); ok {
			return true
		}
	}
	return false
}

// ---- copy propagation: `x := y` where x can simply be y ----

// propagateCopies removes `x := y` aliases that fused pipelines leave behind, which would look like sharing.
func (r *refiner) propagateCopies(file *ast.File) {
	eachList(file, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i < len(list); i++ {
			def, ok := list[i].(*ast.AssignStmt)
			if !ok || def.Tok != token.DEFINE || len(def.Lhs) != 1 || len(def.Rhs) != 1 {
				continue
			}
			x, y := r.object(def.Lhs[0]), r.object(def.Rhs[0])
			if x == nil || y == nil {
				continue
			}
			if _, local := y.(*types.Var); !local || !types.Identical(x.Type(), y.Type()) || y.Parent() == y.Pkg().Scope() {
				continue
			}
			rest := &ast.BlockStmt{List: list[i+1:]}
			safe := true
			type writeInfo struct {
				node    ast.Node
				parents []ast.Node
			}
			var writes []writeInfo // assignments to y after the copy
			walk(rest, func(n ast.Node, parents []ast.Node) {
				switch n := n.(type) {
				case *ast.AssignStmt:
					for _, l := range n.Lhs {
						if r.object(l) == x {
							safe = false
						}
						if r.object(l) == y {
							writes = append(writes, writeInfo{n, slices.Clone(parents)})
							if inside[*ast.ForStmt](parents) || inside[*ast.RangeStmt](parents) || inside[*ast.FuncLit](parents) {
								safe = false
							}
						}
					}
				case *ast.UnaryExpr:
					if n.Op == token.AND && (r.object(n.X) == x || r.object(n.X) == y) {
						safe = false
					}
				case *ast.Ident:
					if r.info.Uses[n] == x && inside[*ast.FuncLit](parents) {
						safe = false
					}
					if r.info.Defs[n] != nil && n.Name == y.Name() {
						safe = false // y is shadowed below
					}
				}
			})
			// No read of x may be reachable from a write to y. Because writes inside loops/closures
			// are already rejected above, a write inside a terminating branch (`if c { y = ...; continue/return/break }`)
			// or a mutually exclusive if/else/switch arm cannot reach a read of x after/in the sibling arm.
			walk(rest, func(n ast.Node, rParents []ast.Node) {
				if id, ok := n.(*ast.Ident); ok && r.info.Uses[id] == x {
					for _, w := range writes {
						if writeCanReachRead(w.node, w.parents, id, rParents) {
							safe = false
						}
					}
				}
			})
			if !safe {
				continue
			}
			walk(rest, func(n ast.Node, _ []ast.Node) {
				if id, ok := n.(*ast.Ident); ok && r.info.Uses[id] == x {
					id.Name = y.Name()
					r.info.Uses[id] = y
				}
			})
			list = append(list[:i:i], list[i+1:]...)
			r.counts["copies"]++
			i--
		}
		return list
	})
}

// stmtAlwaysExits reports whether s unconditionally terminates control flow (return, break,
// continue, or panic/Unreachable) without falling through to any following statement.
func stmtAlwaysExits(s ast.Stmt) bool {
	switch x := s.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return x.Tok == token.CONTINUE || x.Tok == token.BREAK
	case *ast.BlockStmt:
		return blockAlwaysExits(x)
	case *ast.IfStmt:
		return x.Else != nil && blockAlwaysExits(x.Body) && stmtAlwaysExits(x.Else)
	}
	return false
}

func blockAlwaysExits(b *ast.BlockStmt) bool {
	if b == nil || len(b.List) == 0 {
		return false
	}
	return stmtAlwaysExits(b.List[len(b.List)-1])
}

// writeCanReachRead reports whether a write w to y (not inside a loop or closure within the
// current statement list) can execute before and still reach read id of x.
func writeCanReachRead(w ast.Node, wParents []ast.Node, id *ast.Ident, rParents []ast.Node) bool {
	if id.Pos() < w.End() {
		return false
	}
	inSubtree := func(n, sub ast.Node) bool {
		return sub != nil && n.Pos() >= sub.Pos() && n.End() <= sub.End()
	}
	for k := len(wParents) - 1; k >= 0; k-- {
		switch p := wParents[k].(type) {
		case *ast.IfStmt:
			inThen := inSubtree(w, p.Body)
			inElse := p.Else != nil && inSubtree(w, p.Else)
			if !inThen && !inElse {
				continue
			}
			// Mutually exclusive branches of the same `if`.
			if inThen && p.Else != nil && inSubtree(id, p.Else) {
				return false
			}
			if inElse && inSubtree(id, p.Body) {
				return false
			}
			// Read is after the entire `if`, and the write's branch always exits (return/continue/break).
			if id.Pos() >= p.End() {
				if inThen && blockAlwaysExits(p.Body) {
					return false
				}
				if inElse && stmtAlwaysExits(p.Else) {
					return false
				}
			}
		case *ast.CaseClause:
			if !inSubtree(id, p) {
				// Find enclosing switch.
				for m := k - 1; m >= 0; m-- {
					var sw ast.Node
					switch s := wParents[m].(type) {
					case *ast.SwitchStmt:
						sw = s
					case *ast.TypeSwitchStmt:
						sw = s
					}
					if sw == nil {
						continue
					}
					// No fallthrough in generated switches; distinct case arms are mutually exclusive.
					hasFallthrough := false
					for _, st := range p.Body {
						if br, ok := st.(*ast.BranchStmt); ok && br.Tok == token.FALLTHROUGH {
							hasFallthrough = true
						}
					}
					if !hasFallthrough {
						if inSubtree(id, sw) {
							return false
						}
						if id.Pos() >= sw.End() && blockAlwaysExits(&ast.BlockStmt{List: p.Body}) {
							return false
						}
					}
					break
				}
			}
		}
	}
	_ = rParents
	return true
}

// ---- accumulators: a value that a loop only ever extends is built in place ----

// kindOf says which accumulator a variable can become (string, list, dictionary), or none.
func (r *refiner) kindOf(o types.Object) string {
	if b, ok := o.Type().(*types.Basic); ok && b.Kind() == types.String {
		return "string"
	}
	if named, ok := o.Type().(*types.Named); ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "lang/rt" {
		return named.Obj().Name() // List or Dict
	}
	return ""
}

// method returns the receiver object and method name of a call like x.M(...).
func (r *refiner) method(e ast.Expr) (types.Object, string, *ast.CallExpr) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, "", nil
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, "", nil
	}
	return r.object(sel.X), sel.Sel.Name, call
}

// concat splits `acc + a + b` into the parts appended to acc.
func (r *refiner) concat(e ast.Expr, acc types.Object) ([]ast.Expr, bool) {
	if r.object(e) == acc {
		return nil, true
	}
	b, ok := ast.Unparen(e).(*ast.BinaryExpr)
	if !ok || b.Op != token.ADD {
		return nil, false
	}
	left, ok := r.concat(b.X, acc)
	return append(left, b.Y), ok
}

var extends = map[string]string{"List.Append": "Push", "List.Concat": "PushAll", "Dict.Set": "Put"}
var reads = map[string]bool{"Get": true, "Len": true, "Size": true}

// uses reports whether the node reads the variable anywhere.
func (r *refiner) uses(n ast.Node, o types.Object) (found bool) {
	ast.Inspect(n, func(m ast.Node) bool {
		if id, ok := m.(*ast.Ident); ok && r.info.Uses[id] == o {
			found = true
		}
		return !found
	})
	return found
}

// onlyExtends proves that inside loop, acc is written only by extending it, is read only
// through calls that keep no reference to it, and is never captured.
func (r *refiner) onlyExtends(loop ast.Stmt, acc types.Object, kind string) bool {
	ok, extended := true, 0
	walk(loop, func(n ast.Node, parents []ast.Node) {
		id, isIdent := n.(*ast.Ident)
		if !isIdent || r.info.Uses[id] != acc {
			return
		}
		if inside[*ast.FuncLit](parents) {
			ok = false
			return
		}
		parent := parents[len(parents)-1]
		// a read such as acc.Get(k)
		if sel, is := parent.(*ast.SelectorExpr); is && kind != "string" && reads[sel.Sel.Name] {
			if call, is := parents[len(parents)-2].(*ast.CallExpr); is && call.Fun == sel {
				return
			}
		}
		if a, is := parent.(*ast.AssignStmt); is && r.discards(a, acc) {
			return // `_ = acc` does nothing
		}
		// otherwise it must belong to a statement `acc = <extension of acc>`
		var assign *ast.AssignStmt
		for i := len(parents) - 1; i >= 0 && assign == nil; i-- {
			assign, _ = parents[i].(*ast.AssignStmt)
		}
		if assign == nil || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || r.object(assign.Lhs[0]) != acc {
			ok = false
			return
		}
		rhs := assign.Rhs[0]
		if r.object(rhs) == acc {
			return // acc = acc
		}
		if kind == "string" {
			parts, is := r.concat(rhs, acc)
			for _, p := range parts {
				is = is && !r.uses(p, acc)
			}
			ok = ok && is
			extended++
			return
		}
		recv, name, call := r.method(rhs)
		if recv != acc || extends[kind+"."+name] == "" {
			ok = false
			return
		}
		for _, a := range call.Args {
			walk(a, func(m ast.Node, up []ast.Node) {
				if x, is := m.(*ast.Ident); is && r.info.Uses[x] == acc {
					if len(up) == 0 { // the accumulator itself is what is added
						ok = false
						return
					}
					sel, is := up[len(up)-1].(*ast.SelectorExpr)
					ok = ok && is && reads[sel.Sel.Name]
				}
			})
		}
		extended++
	})
	return ok && extended > 0
}

// ident makes a name node for generated code.
func ident(name string) *ast.Ident { return ast.NewIdent(name) }

// call makes `recv.method(args)` for generated code.
func call(recv, method string, args ...ast.Expr) *ast.CallExpr {
	return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(recv), Sel: ident(method)}, Args: args}
}

// assign makes `lhs = rhs` for generated code.
func assign(lhs string, rhs ast.Expr) ast.Stmt {
	return &ast.AssignStmt{Lhs: []ast.Expr{ident(lhs)}, Tok: token.ASSIGN, Rhs: []ast.Expr{rhs}}
}

// rewrite replaces each `acc = ...` inside the loop with in-place statements.
func (r *refiner) rewrite(loop ast.Stmt, acc types.Object, kind, builder string) {
	ast.Inspect(loop, func(n ast.Node) bool {
		var list *[]ast.Stmt
		switch b := n.(type) {
		case *ast.BlockStmt:
			list = &b.List
		case *ast.CaseClause:
			list = &b.Body
		default:
			return true
		}
		var out []ast.Stmt
		for _, s := range *list {
			a, ok := s.(*ast.AssignStmt)
			if ok && r.discards(a, acc) {
				continue
			}
			if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || r.object(a.Lhs[0]) != acc {
				out = append(out, s)
				continue
			}
			switch {
			case r.object(a.Rhs[0]) == acc:
			case kind == "string":
				parts, _ := r.concat(a.Rhs[0], acc)
				for _, p := range parts {
					out = append(out, &ast.ExprStmt{X: call(builder, "WriteString", p)})
				}
			default:
				_, name, c := r.method(a.Rhs[0])
				out = append(out, &ast.ExprStmt{X: call(acc.Name(), extends[kind+"."+name], c.Args...)})
			}
		}
		*list = out
		return true
	})
}

// addImport adds a package the rewritten code now needs, once.
func addImport(file *ast.File, path string) {
	for _, imp := range file.Imports {
		if imp.Path.Value == strconv.Quote(path) {
			return
		}
	}
	spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(path)}}
	decl := &ast.GenDecl{Tok: token.IMPORT, Specs: []ast.Spec{spec}}
	file.Imports = append(file.Imports, spec)
	file.Decls = append([]ast.Decl{decl}, file.Decls...)
}

// accumulators turns "build a new string or collection each turn" loops into one growing buffer.
// The loop may stand in a block inside the one that declares the variable, as a fused one does.
func (r *refiner) accumulators(file *ast.File) {
	needStrings := false
	taken := map[types.Object]bool{} // already grown by a loop around this one
	var grow func(list []ast.Stmt, declared []types.Object) []ast.Stmt
	// functions written inside a statement start afresh: what is around them is not theirs
	literals := func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			if f, ok := n.(*ast.FuncLit); ok {
				f.Body.List = grow(f.Body.List, nil)
				return false
			}
			return true
		})
	}
	var within func(s ast.Stmt, declared []types.Object)
	within = func(s ast.Stmt, declared []types.Object) {
		switch s := s.(type) {
		case *ast.BlockStmt:
			s.List = grow(s.List, declared)
		case *ast.LabeledStmt:
			within(s.Stmt, declared)
		case *ast.IfStmt:
			literals(s.Cond)
			s.Body.List = grow(s.Body.List, declared)
			if s.Else != nil {
				within(s.Else, declared)
			}
		case *ast.ForStmt:
			s.Body.List = grow(s.Body.List, declared)
		case *ast.RangeStmt:
			literals(s.X)
			s.Body.List = grow(s.Body.List, declared)
		case *ast.SwitchStmt:
			for _, c := range s.Body.List {
				c.(*ast.CaseClause).Body = grow(c.(*ast.CaseClause).Body, declared)
			}
		case *ast.TypeSwitchStmt:
			for _, c := range s.Body.List {
				c.(*ast.CaseClause).Body = grow(c.(*ast.CaseClause).Body, declared)
			}
		default:
			literals(s)
		}
	}
	grow = func(list []ast.Stmt, outer []types.Object) []ast.Stmt {
		declared := slices.Clip(outer)
		var out []ast.Stmt
		for _, s := range list {
			loop := s
			if labelled, ok := s.(*ast.LabeledStmt); ok {
				loop = labelled.Stmt
			}
			switch loop.(type) {
			case *ast.RangeStmt, *ast.ForStmt:
				var before, after []ast.Stmt
				var mine []types.Object
				for _, acc := range declared {
					kind := r.kindOf(acc)
					if kind == "" || taken[acc] || !r.onlyExtends(loop, acc, kind) {
						continue
					}
					builder := ""
					if kind == "string" {
						r.temps++
						builder = "b__" + strconv.Itoa(r.temps)
						needStrings = true
						before = append(before,
							&ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ident(builder)}, Type: &ast.SelectorExpr{X: ident("strings"), Sel: ident("Builder")}}}}},
							&ast.ExprStmt{X: call(builder, "WriteString", ident(acc.Name()))})
						after = append(after, assign(acc.Name(), call(builder, "String")))
					} else {
						before = append(before, assign(acc.Name(), call(acc.Name(), "Clone")))
					}
					r.rewrite(loop, acc, kind, builder)
					taken[acc], mine = true, append(mine, acc)
					r.counts["accumulators."+strings.ToLower(kind)]++
				}
				within(s, declared)
				for _, acc := range mine {
					delete(taken, acc)
				}
				out = append(out, before...)
				out = append(out, s)
				out = append(out, after...)
				continue
			}
			within(s, declared)
			ast.Inspect(s, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.BlockStmt, *ast.FuncLit:
					return false
				case *ast.Ident:
					if v, ok := r.info.Defs[n].(*types.Var); ok {
						declared = append(declared, v)
					}
				}
				return true
			})
			out = append(out, s)
		}
		return out
	}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			fn.Body.List = grow(fn.Body.List, nil)
		} else {
			literals(d)
		}
	}
	if needStrings {
		addImport(file, "strings")
	}
}

// ---- counted loops: a range that is only walked is never built ----

// rangeCall matches `x := rt.Range(from, to)`, a list that exists only to be walked.
func (r *refiner) rangeCall(s ast.Stmt) (types.Object, ast.Expr, ast.Expr) {
	def, ok := s.(*ast.AssignStmt)
	if !ok || def.Tok != token.DEFINE || len(def.Lhs) != 1 || len(def.Rhs) != 1 {
		return nil, nil, nil
	}
	c, ok := def.Rhs[0].(*ast.CallExpr)
	if !ok || len(c.Args) != 2 {
		return nil, nil, nil
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Range" {
		return nil, nil, nil
	}
	if pkg, ok := r.object(sel.X).(*types.PkgName); !ok || pkg.Imported().Path() != "lang/rt" {
		return nil, nil, nil
	}
	return r.object(def.Lhs[0]), c.Args[0], c.Args[1]
}

// length is how many items a counted loop from lo to hi has; rt.Span traps where the list would.
func length(lo, hi ast.Expr) *ast.CallExpr {
	return call("rt", "Span", lo, hi)
}

// countedLoops turns a walk over a range into `for i := from; i < to; i++`, so no list is built.
func (r *refiner) countedLoops(file *ast.File) {
	replaced := map[ast.Stmt]ast.Stmt{}
	swap := func(root ast.Node) {
		ast.Inspect(root, func(n ast.Node) bool {
			var list []ast.Stmt
			switch b := n.(type) {
			case *ast.BlockStmt:
				list = b.List
			case *ast.CaseClause:
				list = b.Body
			}
			for i, s := range list {
				if with, ok := replaced[s]; ok {
					list[i] = with
				}
				if labelled, ok := s.(*ast.LabeledStmt); ok { // a fused loop that steps can leave
					if with, ok := replaced[labelled.Stmt]; ok {
						labelled.Stmt = with
					}
				}
			}
			return true
		})
	}
	eachList(file, func(list []ast.Stmt) []ast.Stmt {
		for i := range list {
			v, from, to := r.rangeCall(list[i])
			if v == nil {
				continue
			}
			// every use of v must be `range v.Items` or `len(v.Items)`
			rest := &ast.BlockStmt{List: list[i+1:]}
			ok, loops := true, 0
			var lengths []*ast.CallExpr
			var discarded []*ast.AssignStmt // `_ = v`
			walk(rest, func(n ast.Node, parents []ast.Node) {
				id, is := n.(*ast.Ident)
				if !is || r.info.Uses[id] != v {
					return
				}
				if a, is := parents[len(parents)-1].(*ast.AssignStmt); is && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
					if left, _ := a.Lhs[0].(*ast.Ident); left != nil && left.Name == "_" {
						discarded = append(discarded, a)
						return
					}
				}
				sel, is := parents[len(parents)-1].(*ast.SelectorExpr)
				if !is || sel.Sel.Name != "Items" {
					ok = false
					return
				}
				switch p := parents[len(parents)-2].(type) {
				case *ast.RangeStmt:
					ok = ok && p.X == sel && p.Value != nil
					loops++
				case *ast.CallExpr:
					f, _ := p.Fun.(*ast.Ident)
					ok = ok && f != nil && f.Name == "len"
					lengths = append(lengths, p)
				default:
					ok = false
				}
			})
			if !ok || loops == 0 {
				continue
			}
			// the bounds are worked out where the range was, under names nothing assigns again
			name := v.Name()
			lo, hi := ident("lo__"+name), ident("hi__"+name)
			ast.Inspect(rest, func(n ast.Node) bool {
				rs, is := n.(*ast.RangeStmt)
				if !is {
					return true
				}
				sel, is := rs.X.(*ast.SelectorExpr)
				if !is || r.object(sel.X) != v {
					return true
				}
				x := rs.Value.(*ast.Ident).Name
				body := rs.Body
				if key, _ := rs.Key.(*ast.Ident); key != nil && key.Name != "_" {
					index := &ast.AssignStmt{Lhs: []ast.Expr{ident(key.Name)}, Tok: token.DEFINE, Rhs: []ast.Expr{
						&ast.CallExpr{Fun: ident("int"), Args: []ast.Expr{&ast.BinaryExpr{X: ident(x), Op: token.SUB, Y: lo}}}}}
					body = &ast.BlockStmt{List: append([]ast.Stmt{index}, body.List...)}
				}
				replaced[rs] = &ast.ForStmt{
					Init: &ast.AssignStmt{Lhs: []ast.Expr{ident(x)}, Tok: token.DEFINE, Rhs: []ast.Expr{lo}},
					Cond: &ast.BinaryExpr{X: ident(x), Op: token.LSS, Y: hi},
					Post: &ast.IncDecStmt{X: ident(x), Tok: token.INC},
					Body: body,
				}
				return true
			})
			for _, c := range lengths {
				n := length(lo, hi)
				c.Fun, c.Args = n.Fun, n.Args
			}
			for _, a := range discarded {
				a.Rhs[0] = lo
			}
			swap(rest)
			list[i] = &ast.AssignStmt{Lhs: []ast.Expr{lo, hi}, Tok: token.DEFINE, Rhs: []ast.Expr{from, to}}
			r.counts["counted"]++
		}
		return list
	})
}

// ---- preallocation: a filter's output is at most as long as its input ----

// preallocate gives a slice its final capacity before the loop that fills it, so it never grows.
func (r *refiner) preallocate(file *ast.File) {
	eachList(file, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i+1 < len(list); i++ {
			if room := r.reserve(list[i], list[i+1]); room != nil {
				list = slices.Insert(list, i+1, room)
				r.counts["preallocated"]++
				i++
				continue
			}
			decl, ok := list[i].(*ast.DeclStmt)
			if !ok {
				continue
			}
			gen, ok := decl.Decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
				continue
			}
			spec := gen.Specs[0].(*ast.ValueSpec)
			slice, ok := spec.Type.(*ast.ArrayType)
			if !ok || slice.Len != nil || len(spec.Values) != 0 || len(spec.Names) != 1 {
				continue
			}
			var size ast.Expr
			switch loop := list[i+1].(type) {
			case *ast.RangeStmt:
				if _, simple := ast.Unparen(loop.X).(*ast.SelectorExpr); simple {
					size = &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{loop.X}}
				}
			case *ast.ForStmt:
				size = countedSize(loop)
			}
			if size == nil {
				continue
			}
			list[i] = &ast.AssignStmt{Lhs: []ast.Expr{ident(spec.Names[0].Name)}, Tok: token.DEFINE, Rhs: []ast.Expr{
				&ast.CallExpr{Fun: ident("make"), Args: []ast.Expr{slice, &ast.BasicLit{Kind: token.INT, Value: "0"}, size}},
			}}
			r.counts["preallocated"]++
		}
		return list
	})
}

// reserve gives the statement to put between `x = x.Clone()` and a counted loop that pushes to x
// once on every turn: room for all the pushes, or nil where the two are not that.
func (r *refiner) reserve(before, after ast.Stmt) ast.Stmt {
	a, ok := before.(*ast.AssignStmt)
	loop, counted := after.(*ast.ForStmt)
	if !ok || !counted || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	clone, ok := a.Rhs[0].(*ast.CallExpr)
	if !ok {
		return nil
	}
	sel, ok := clone.Fun.(*ast.SelectorExpr)
	name, plain := a.Lhs[0].(*ast.Ident)
	if !ok || !plain || sel.Sel.Name != "Clone" || countedSize(loop) == nil {
		return nil
	}
	// the one reference in the body is the receiver of a push that every turn reaches
	uses, pushed := 0, false
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name.Name {
			uses++
		}
		return true
	})
	var reached func(list []ast.Stmt)
	reached = func(list []ast.Stmt) {
		for _, s := range list {
			switch s := s.(type) {
			case *ast.BlockStmt:
				reached(s.List)
			case *ast.ExprStmt:
				if c, ok := s.X.(*ast.CallExpr); ok {
					if f, ok := c.Fun.(*ast.SelectorExpr); ok && f.Sel.Name == "Push" {
						x, is := f.X.(*ast.Ident)
						pushed = pushed || is && x.Name == name.Name
					}
				}
			}
		}
	}
	reached(loop.Body.List)
	if !pushed || uses != 1 {
		return nil
	}
	return &ast.ExprStmt{X: call(name.Name, "Reserve", countedSize(loop))}
}

// ---- numbers written into text without a string for each ----

// numbers hands a builder the number itself where it was given the number's text.
func (r *refiner) numbers(file *ast.File) {
	// shown gives the number of `n.Show()`
	shown := func(e ast.Expr) ast.Expr {
		c, ok := e.(*ast.CallExpr)
		if !ok || len(c.Args) != 0 {
			return nil
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Show" || !library(r.info.TypeOf(sel.X), "Int") {
			return nil
		}
		return sel.X
	}
	// write rewrites one call that takes a piece of text, given the number behind the text
	write := func(c *ast.CallExpr, n ast.Expr) bool {
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || n == nil {
			return false
		}
		t := r.info.TypeOf(sel.X)
		switch {
		case sel.Sel.Name == "WriteString" && len(c.Args) == 1 && t != nil && t.String() == "strings.Builder":
			c.Fun, c.Args = &ast.SelectorExpr{X: ident("rt"), Sel: ident("WriteInt")}, []ast.Expr{&ast.UnaryExpr{Op: token.AND, X: sel.X}, n}
		case sel.Sel.Name == "Join" && len(c.Args) == 2 && library(t, "Builder"):
			c.Fun, c.Args[1] = &ast.SelectorExpr{X: sel.X, Sel: ident("JoinInt")}, n
		default:
			return false
		}
		r.counts["numbers"]++
		return true
	}
	eachList(file, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i < len(list); i++ {
			// `var t string; { …; t = n.Show() }; b.Join(s, t)`, as a fused `join` of shown numbers is
			// written: the join moves into the block, and takes the number there
			if i+2 < len(list) {
				if name, block, set := heldText(list[i], list[i+1]); name != "" {
					if s, ok := list[i+2].(*ast.ExprStmt); ok {
						if c, ok := s.X.(*ast.CallExpr); ok && len(c.Args) == 2 {
							_, plain := c.Args[0].(*ast.Ident)
							last, is := c.Args[1].(*ast.Ident)
							if n := shown(set); plain && is && last.Name == name && write(c, n) {
								block.List[len(block.List)-1] = s
								list = slices.Replace(list, i, i+3, ast.Stmt(block))
								continue
							}
						}
					}
				}
			}
			if s, ok := list[i].(*ast.ExprStmt); ok {
				if c, ok := s.X.(*ast.CallExpr); ok && len(c.Args) > 0 {
					write(c, shown(c.Args[len(c.Args)-1]))
				}
			}
		}
		return list
	})
}

// heldText matches `var t string` followed by a block that ends by setting t, and gives the
// name, the block and the value.
func heldText(first, second ast.Stmt) (string, *ast.BlockStmt, ast.Expr) {
	decl, ok := first.(*ast.DeclStmt)
	block, is := second.(*ast.BlockStmt)
	if !ok || !is || len(block.List) == 0 {
		return "", nil, nil
	}
	gen, ok := decl.Decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return "", nil, nil
	}
	spec := gen.Specs[0].(*ast.ValueSpec)
	a, ok := block.List[len(block.List)-1].(*ast.AssignStmt)
	if !ok || len(spec.Names) != 1 || len(spec.Values) != 0 || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return "", nil, nil
	}
	name := spec.Names[0].Name
	if to, ok := a.Lhs[0].(*ast.Ident); !ok || to.Name != name {
		return "", nil, nil
	}
	uses := 0
	ast.Inspect(block, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			uses++
		}
		return true
	})
	if uses != 1 {
		return "", nil, nil
	}
	return name, block, a.Rhs[0]
}

// library reports the runtime library's type of this name.
func library(t types.Type, name string) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	n, ok := t.(*types.Named)
	return ok && n.Obj().Name() == name && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "lang/rt"
}

// countedSize is the number of turns of a loop countedLoops wrote.
func countedSize(loop *ast.ForStmt) ast.Expr {
	init, _ := loop.Init.(*ast.AssignStmt)
	cond, _ := loop.Cond.(*ast.BinaryExpr)
	if init == nil || cond == nil || len(init.Rhs) != 1 {
		return nil
	}
	lo, _ := init.Rhs[0].(*ast.Ident)
	hi, _ := cond.Y.(*ast.Ident)
	if lo == nil || hi == nil || !strings.HasPrefix(lo.Name, "lo__") || !strings.HasPrefix(hi.Name, "hi__") {
		return nil
	}
	return length(lo, hi)
}

// ---- security: recursion may not take a gigabyte before it fails ----

// boundStack limits the depth of the stack, so that runaway recursion is an error and not a
// gigabyte taken first. Every program gets it: a local function can recurse too.
func (r *refiner) boundStack(file *ast.File) {
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "main" && fn.Recv == nil {
			limit := &ast.ExprStmt{X: call("debug", "SetMaxStack", &ast.BinaryExpr{
				X: &ast.BasicLit{Kind: token.INT, Value: "256"}, Op: token.SHL, Y: &ast.BasicLit{Kind: token.INT, Value: "20"}})}
			fn.Body.List = append([]ast.Stmt{limit}, fn.Body.List...)
			addImport(file, "runtime/debug")
			r.counts["stack-limit"]++
		}
	}
}

// discards reports the statement `_ = o`.
func (r *refiner) discards(a *ast.AssignStmt, o types.Object) bool {
	if a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return false
	}
	id, ok := a.Lhs[0].(*ast.Ident)
	return ok && id.Name == "_" && r.object(a.Rhs[0]) == o
}
