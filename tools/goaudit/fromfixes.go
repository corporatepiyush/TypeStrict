// Checks written from real fixes: each names a mistake that was fixed more than once, or in one
// plainly general way, in the design half of the mined commits. They are in the "fix" group.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// pointerLike reports a type whose value keeps something else alive.
func pointerLike(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Interface, *types.Map, *types.Chan, *types.Signature:
		return true
	}
	return false
}

// field is the struct field a selector names, or nil.
func (u *unit) field(e ast.Expr) *types.Var {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	if s := u.info.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
		v, _ := s.Obj().(*types.Var)
		return v
	}
	return nil
}

// decl is the function declaration around n.
func (u *unit) decl(n ast.Node) *ast.FuncDecl {
	for p := n; p != nil; p = u.parent[p] {
		if f, ok := p.(*ast.FuncDecl); ok {
			return f
		}
	}
	return nil
}

// borrowed reports an expression naming storage that came from outside this function: a
// parameter, or a field of one.
func (u *unit) borrowed(e ast.Expr, at ast.Node) bool {
	root, ok := u.root(e).(*types.Var)
	f := u.decl(at)
	if !ok || f == nil {
		return false
	}
	return slices.Contains(u.parameters(f), types.Object(root)) || u.receiverOf(f) == types.Object(root)
}

// zero reports a value that keeps nothing alive: `nil`, `*new(T)`, or a variable declared
// without a value and never given one.
func (u *unit) zero(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		if x.Name == "nil" {
			return true
		}
		v, ok := u.info.Uses[x].(*types.Var)
		if !ok || len(u.writes[v]) > 0 {
			return false
		}
		return slices.ContainsFunc(u.uses[v], func(id *ast.Ident) bool {
			spec, ok := u.parent[id].(*ast.ValueSpec)
			return ok && len(spec.Values) == 0
		})
	case *ast.StarExpr:
		c, ok := x.X.(*ast.CallExpr)
		return ok && u.named(c, "new")
	}
	return false
}

// receives reports a `<-ch` of this channel under a node.
func (u *unit) receives(n ast.Node, ch types.Object) bool {
	return contains(n, func(m ast.Node) bool {
		x, ok := m.(*ast.UnaryExpr)
		return ok && x.Op == token.ARROW && u.object(x.X) == ch
	})
}

// givesUp reports a receive that is one arm of a select, where some other arm leaves without
// receiving then or later: the sender of an unbuffered channel is then never met.
func (u *unit) givesUp(receive ast.Node, ch types.Object) bool {
	var clause *ast.CommClause
	for p := u.parent[receive]; p != nil && clause == nil; p = u.parent[p] {
		clause, _ = p.(*ast.CommClause)
	}
	if clause == nil {
		return false
	}
	arms, ok := u.parent[clause].(*ast.BlockStmt)
	if !ok {
		return false
	}
	around := u.parent[arms] // the select
	later := contains(u.function(around), func(m ast.Node) bool {
		x, ok := m.(*ast.UnaryExpr)
		return ok && x.Op == token.ARROW && u.object(x.X) == ch && x.Pos() > around.End()
	})
	return !later && slices.ContainsFunc(arms.List, func(s ast.Stmt) bool {
		return s != ast.Stmt(clause) && !u.receives(s, ch)
	})
}

func init() {
	on("fix", "popped-slot-kept", "the slice shrinks but its array still holds the pointer: set the slot to nil first", func(u *unit, a *ast.AssignStmt) bool {
		if a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return false
		}
		s, ok := a.Rhs[0].(*ast.SliceExpr)
		if !ok || s.High == nil || s.Low != nil && u.value(s.Low) == nil {
			return false
		}
		high, ok := s.High.(*ast.BinaryExpr)
		if !ok || high.Op != token.SUB || u.value(high.Y) == nil || u.value(high.Y).String() != "1" {
			return false
		}
		t, ok := u.typeOf(s.X).Underlying().(*types.Slice)
		if !ok || !pointerLike(t.Elem()) || !u.borrowed(a.Lhs[0], a) {
			return false
		}
		// cleared already: some `x[i] = nil`, `x[i] = zero` or `clear` in the same function
		return !contains(u.decl(a), func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && u.named(c, "clear", "slices.Delete") {
				return true
			}
			w, ok := n.(*ast.AssignStmt)
			if !ok || len(w.Lhs) != 1 || len(w.Rhs) != 1 || !u.zero(w.Rhs[0]) {
				return false
			}
			_, element := w.Lhs[0].(*ast.IndexExpr)
			return element
		})
	})
	on("fix", "sender-left-blocked", "the reader may give up, and this unbuffered send then blocks for ever", func(u *unit, a *ast.AssignStmt) bool {
		if a.Tok != token.DEFINE || len(a.Rhs) != 1 || len(a.Lhs) != 1 || !u.named(a.Rhs[0], "make") {
			return false
		}
		c := a.Rhs[0].(*ast.CallExpr)
		if _, ok := u.typeOf(c).Underlying().(*types.Chan); !ok {
			return false
		}
		unbuffered := len(c.Args) == 1
		if len(c.Args) == 2 {
			if v := u.value(c.Args[1]); v != nil && v.String() == "0" {
				unbuffered = true
			}
		}
		if !unbuffered {
			return false
		}
		ch := u.object(a.Lhs[0])
		sent, abandonable := false, false
		for _, id := range u.uses[ch] {
			switch p := u.parent[id].(type) {
			case *ast.SendStmt:
				if p.Chan == ast.Expr(id) {
					if _, arm := u.parent[p].(*ast.CommClause); !arm {
						for f := u.function(p); f != nil; f = u.function(f) {
							if _, ok := u.parent[u.parent[f]].(*ast.GoStmt); ok {
								sent = true
							}
						}
					}
				}
			case *ast.UnaryExpr:
				if p.Op == token.ARROW {
					abandonable = abandonable || u.givesUp(p, ch)
				}
			}
		}
		return sent && abandonable
	})
	on("fix", "write-error-ignored", "Close, Flush or Sync of something written to can report the data was not saved", func(u *unit, s *ast.ExprStmt) bool {
		c, ok := s.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		recv, name := methodOn(c)
		if recv == nil || name != "Flush" && name != "Sync" && name != "Close" || !errorType(u.typeOf(c)) {
			return false
		}
		t := u.typeOf(recv)
		written := types.NewMethodSet(t).Lookup(nil, "Write") != nil
		if _, ptr := t.Underlying().(*types.Pointer); !ptr && !types.IsInterface(t) {
			written = written || types.NewMethodSet(types.NewPointer(t)).Lookup(nil, "Write") != nil
		}
		if !written {
			return false
		}
		if name != "Close" {
			return true
		}
		// closing after reading, or on the way out with an error already, loses nothing
		return !u.cold(s) && contains(u.function(s), func(n ast.Node) bool {
			w, ok := n.(*ast.CallExpr)
			if !ok {
				return false
			}
			on, m := methodOn(w)
			return on != nil && text(on) == text(recv) && strings.HasPrefix(m, "Write")
		})
	})
}
