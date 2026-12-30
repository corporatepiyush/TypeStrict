// Checks about what can go wrong at run time: lost values, races, aliasing and order.
package main

import (
	"bytes"
	"go/ast"
	"go/constant"
	"go/printer"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// sameStatements compares two lists of statements as written.
func sameStatements(u *unit, a, b []ast.Stmt) bool {
	write := func(list []ast.Stmt) string {
		var out bytes.Buffer
		for _, s := range list {
			printer.Fprint(&out, u.fset, s)
			out.WriteByte('\n')
		}
		return out.String()
	}
	return len(a) == len(b) && write(a) == write(b)
}

// parameterSlice is the parameter of the enclosing function that e is, if it is a slice.
func (u *unit) parameterSlice(e ast.Expr, at ast.Node) types.Object {
	o, ok := u.object(e).(*types.Var)
	if !ok {
		return nil
	}
	if _, slice := o.Type().Underlying().(*types.Slice); !slice {
		return nil
	}
	f, ok := u.function(at).(*ast.FuncDecl)
	if !ok || !slices.Contains(u.params(f), types.Object(o)) {
		return nil
	}
	return o
}

// isError reports the error type.
func isError(t types.Type) bool {
	return t != nil && types.Identical(t, types.Universe.Lookup("error").Type())
}

// bits is the width of an integer type and whether it has no sign.
func bits(t types.Type) (width int64, unsigned bool) {
	b, ok := t.Underlying().(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 {
		return 0, false
	}
	return size(t) * 8, b.Info()&types.IsUnsigned != 0
}

// narrowing registers a check on conversions between integer types.
func narrowing(id, says string, bad func(fromWidth, toWidth int64, fromUnsigned, toUnsigned bool) bool) {
	on("hazard", id, says, func(u *unit, c *ast.CallExpr) bool {
		if len(c.Args) != 1 || !u.info.Types[c.Fun].IsType() || u.value(c.Args[0]) != nil {
			return false
		}
		from, to := u.typeOf(c.Args[0]), u.typeOf(c)
		if from == nil || to == nil {
			return false
		}
		fw, fu := bits(from)
		tw, tu := bits(to)
		return fw > 0 && tw > 0 && bad(fw, tw, fu, tu) && !(tu && (u.length(c.Args[0]) || u.rangeTest(c)))
	})
}

// rangeTest reports a conversion to unsigned that is compared with another of a length or a
// constant: a negative number is then past any end, which is what is being asked.
func (u *unit) rangeTest(c *ast.CallExpr) bool {
	b, ok := u.parent[c].(*ast.BinaryExpr)
	if !ok || b.Op != token.LSS && b.Op != token.LEQ && b.Op != token.GTR && b.Op != token.GEQ {
		return false
	}
	other := b.Y
	if ast.Unparen(b.Y) == ast.Expr(c) {
		other = b.X
	}
	if u.value(other) != nil || u.length(other) {
		return true
	}
	wrapped, ok := ast.Unparen(other).(*ast.CallExpr)
	return ok && len(wrapped.Args) == 1 && u.info.Types[wrapped.Fun].IsType() && (u.length(wrapped.Args[0]) || u.value(wrapped.Args[0]) != nil)
}

// goroutine is the literal started by a go statement.
func goroutine(g *ast.GoStmt) *ast.FuncLit {
	f, _ := g.Call.Fun.(*ast.FuncLit)
	return f
}

func init() {
	// ---- hazards: values lost or changed ----
	narrowing("integer-truncated", "a conversion to fewer bits drops the high ones", func(f, t int64, _, _ bool) bool { return t < f })
	narrowing("sign-lost", "a negative number becomes a huge unsigned one", func(f, t int64, fu, tu bool) bool { return !fu && tu && t >= f })
	narrowing("sign-gained", "a large unsigned number becomes negative", func(f, t int64, fu, tu bool) bool { return fu && !tu && t == f })
	on("hazard", "assertion-unchecked", "a type assertion that panics if wrong", func(u *unit, a *ast.TypeAssertExpr) bool {
		if a.Type == nil {
			return false
		}
		p, ok := u.parent[a].(*ast.AssignStmt)
		return !ok || len(p.Lhs) != 2
	})
	on("hazard", "index-unchecked-constant", "a fixed index with no length test in sight", func(u *unit, i *ast.IndexExpr) bool {
		t := u.typeOf(i.X)
		if t == nil || u.value(i.Index) == nil {
			return false
		}
		if _, slice := t.Underlying().(*types.Slice); !slice {
			return false
		}
		f := u.function(i)
		return f != nil && !contains(f, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			return ok && u.named(c, "len") && text(c.Args[0]) == text(i.X) || ok && u.named(c, "make")
		})
	})
	on("hazard", "string-indexed-by-byte", "indexing text gives bytes, not characters", func(u *unit, i *ast.IndexExpr) bool {
		return u.is(i.X, types.IsString) && u.value(i.X) == nil
	})
	on("hazard", "string-sliced", "slicing text can cut a character in half", func(u *unit, s *ast.SliceExpr) bool { return u.is(s.X, types.IsString) })
	on("hazard", "map-order-escapes", "map order is random, and this output depends on it", func(u *unit, r *ast.RangeStmt) bool {
		t := u.typeOf(r.X)
		if t == nil {
			return false
		}
		if _, m := t.Underlying().(*types.Map); !m {
			return false
		}
		sorted := false
		if f := u.function(r); f != nil {
			sorted = contains(f, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				return ok && u.named(c, "slices.Sort", "slices.SortFunc", "sort.Strings", "sort.Ints", "sort.Slice")
			})
		}
		return !sorted && contains(r.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			return ok && u.named(c, "append", "fmt.Print", "fmt.Println", "fmt.Printf", "strings.Builder.WriteString")
		})
	})
	on("hazard", "float-equality", "floating point numbers compared exactly", func(u *unit, b *ast.BinaryExpr) bool {
		return (b.Op == token.EQL || b.Op == token.NEQ) && u.is(b.X, types.IsFloat) && u.value(b.Y) == nil && u.value(b.X) == nil
	})
	on("hazard", "divide-then-multiply", "dividing first throws away what multiplying would keep", func(u *unit, b *ast.BinaryExpr) bool {
		q, ok := ast.Unparen(b.X).(*ast.BinaryExpr)
		return ok && b.Op == token.MUL && q.Op == token.QUO && u.is(b, types.IsInteger)
	})
	on("hazard", "shift-unbounded", "a shift by an unchecked amount gives zero past the width", func(u *unit, b *ast.BinaryExpr) bool {
		if b.Op != token.SHL && b.Op != token.SHR || u.value(b.Y) != nil {
			return false
		}
		return !u.named(b.Y, "shift", "min")
	})
	on("hazard", "integer-overflow", "plain arithmetic wraps on a type that names its wrapping operations apart", func(u *unit, b *ast.BinaryExpr) bool {
		t := u.typeOf(b)
		if t == nil || u.value(b) != nil || b.Op != token.ADD && b.Op != token.SUB && b.Op != token.MUL {
			return false
		}
		if !namesWrapping(t) {
			return false
		}
		// inside one of those operations wrapping is what is asked for
		if d, ok := u.function(b).(*ast.FuncDecl); ok && strings.HasSuffix(d.Name.Name, "Wrapping") {
			return false
		}
		return !(b.Op == token.SUB && u.length(b.X) && u.value(b.Y) != nil && constant.Sign(u.value(b.Y)) >= 0)
	})
	on("hazard", "slice-of-parameter-written", "writes into a slice the caller still holds", func(u *unit, a *ast.AssignStmt) bool {
		return slices.ContainsFunc(a.Lhs, func(l ast.Expr) bool {
			i, ok := l.(*ast.IndexExpr)
			return ok && u.parameterSlice(i.X, a) != nil
		})
	})
	on("hazard", "append-to-part", "appending to s[:n] can overwrite what follows n", func(u *unit, c *ast.CallExpr) bool {
		if !u.named(c, "append") {
			return false
		}
		s, ok := c.Args[0].(*ast.SliceExpr)
		return ok && s.High != nil && !s.Slice3
	})
	on("hazard", "part-of-parameter-returned", "returns part of the caller's slice, so both see changes", func(u *unit, r *ast.ReturnStmt) bool {
		return slices.ContainsFunc(r.Results, func(e ast.Expr) bool {
			s, ok := e.(*ast.SliceExpr)
			return ok && u.parameterSlice(s.X, r) != nil
		})
	})
	on("hazard", "append-to-parameter-lost", "appends to a parameter the caller never sees", func(u *unit, a *ast.AssignStmt) bool {
		if len(a.Rhs) != 1 || !u.named(a.Rhs[0], "append") {
			return false
		}
		o := u.parameterSlice(a.Lhs[0], a)
		if o == nil {
			return false
		}
		f := u.function(a)
		return !contains(f, func(n ast.Node) bool { r, ok := n.(*ast.ReturnStmt); return ok && u.mentions(r, o) })
	})
	on("hazard", "error-ignored", "an error assigned to _", func(u *unit, a *ast.AssignStmt) bool {
		if len(a.Rhs) != 1 || len(a.Lhs) < 2 || text(a.Lhs[len(a.Lhs)-1]) != "_" {
			return false
		}
		t, ok := u.typeOf(a.Rhs[0]).(*types.Tuple)
		return ok && isError(t.At(t.Len()-1).Type())
	})
	on("hazard", "error-dropped", "a call whose error nobody reads", func(u *unit, s *ast.ExprStmt) bool {
		c, ok := s.X.(*ast.CallExpr)
		if !ok || u.named(c, "fmt.", "strings.Builder.", "bytes.Buffer.") {
			return false
		}
		switch t := u.typeOf(c).(type) {
		case *types.Tuple:
			return t.Len() > 0 && isError(t.At(t.Len()-1).Type())
		default:
			return isError(t)
		}
	})
	on("hazard", "goroutine-unwaited", "nothing here waits for this goroutine", func(u *unit, g *ast.GoStmt) bool {
		f := u.function(g)
		return f != nil && !contains(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.UnaryExpr:
				return x.Op == token.ARROW
			case *ast.SelectStmt:
				return true
			case *ast.CallExpr:
				return u.named(x, "sync.WaitGroup.Wait")
			}
			return false
		})
	})
	on("hazard", "goroutine-writes-outer", "a goroutine writes a variable others can read", func(u *unit, g *ast.GoStmt) bool {
		f := goroutine(g)
		if f == nil {
			return false
		}
		return contains(f.Body, func(n ast.Node) bool {
			return slices.ContainsFunc(written(n), func(l ast.Expr) bool {
				_, element := l.(*ast.IndexExpr)
				v, ok := u.root(l).(*types.Var)
				return ok && !element && (v.Pos() < f.Pos() || v.Pos() > f.End())
			})
		})
	})
	on("hazard", "waitgroup-add-inside", "Add inside the goroutine can run after Wait", func(u *unit, g *ast.GoStmt) bool {
		f := goroutine(g)
		return f != nil && contains(f.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			return ok && u.named(c, "sync.WaitGroup.Add")
		})
	})
	on("hazard", "goroutine-without-recover", "a panic in this goroutine ends the whole program", func(u *unit, g *ast.GoStmt) bool {
		f := goroutine(g)
		return f != nil && !contains(f.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			return ok && u.named(c, "recover")
		})
	})
	on("hazard", "channel-closed-in-loop", "a channel closed inside a loop is closed twice", func(u *unit, c *ast.CallExpr) bool { return u.named(c, "close") && u.inLoop(c) })
	on("hazard", "receive-without-escape", "waits on one channel with no way to give up", func(u *unit, x *ast.UnaryExpr) bool {
		if x.Op != token.ARROW {
			return false
		}
		for p := u.parent[x]; p != nil; p = u.parent[p] {
			if _, ok := p.(*ast.CommClause); ok {
				return false
			}
		}
		return true
	})
	on("hazard", "send-without-escape", "blocks for ever if nobody receives", func(u *unit, s *ast.SendStmt) bool {
		_, selected := u.parent[s].(*ast.CommClause)
		return !selected
	})
	on("hazard", "sleep-to-wait", "sleeping is not synchronisation", func(u *unit, c *ast.CallExpr) bool { return u.named(c, "time.Sleep") })
	on("hazard", "exit-skips-defers", "os.Exit runs no deferred call", func(u *unit, c *ast.CallExpr) bool {
		if !u.named(c, "os.Exit") {
			return false
		}
		f := u.function(c)
		return f != nil && contains(f, func(n ast.Node) bool { _, ok := n.(*ast.DeferStmt); return ok })
	})
	on("hazard", "recover-discarded", "a recovered panic is thrown away", func(u *unit, s *ast.ExprStmt) bool { return u.named(s.X, "recover") })
	on("hazard", "global-written", "a package variable is changed: shared state", func(u *unit, a *ast.AssignStmt) bool {
		return a.Tok != token.DEFINE && slices.ContainsFunc(a.Lhs, func(l ast.Expr) bool {
			v, ok := u.root(l).(*types.Var)
			return ok && !v.IsField() && v.Parent() == u.pkg.Scope()
		})
	})
}

// namesWrapping reports a defined integer type with a method called something `Wrapping`: its
// author told wrapping apart, so a plain operator that wraps is not what was meant.
func namesWrapping(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	if b, ok := n.Underlying().(*types.Basic); !ok || b.Info()&types.IsInteger == 0 {
		return false
	}
	for i := range n.NumMethods() {
		if strings.HasSuffix(n.Method(i).Name(), "Wrapping") {
			return true
		}
	}
	return false
}
