// Checks about code that does nothing, is done twice, or could be shaped better.
package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// only is the single statement of a block, or nil.
func only(b *ast.BlockStmt) ast.Stmt {
	if b != nil && len(b.List) == 1 {
		return b.List[0]
	}
	return nil
}

// returnsBool reports `return true` or `return false`.
func (u *unit) returnsBool(s ast.Stmt) bool {
	r, ok := s.(*ast.ReturnStmt)
	return ok && len(r.Results) == 1 && u.value(r.Results[0]) != nil && u.value(r.Results[0]).Kind() == constant.Bool
}

// terminates reports a statement nothing runs after.
func (u *unit) terminates(s ast.Stmt) bool {
	switch x := s.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return x.Tok != token.FALLTHROUGH
	case *ast.ExprStmt:
		return u.named(x.X, "panic", "os.Exit")
	}
	return false
}

// pure reports an expression that can be dropped or done once: no call but a known one.
func (u *unit) pure(e ast.Expr) bool {
	return !contains(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			return !u.info.Types[x.Fun].IsType() && !u.named(x, "len", "cap", "strings.", "strconv.", "math.", "rt.List.Len", "rt.List.At", "rt.List.Get", "rt.Int.")
		case *ast.UnaryExpr:
			return x.Op == token.ARROW
		}
		return false
	})
}

// fields lists a function's parameter objects in order.
func (u *unit) params(f *ast.FuncDecl) (out []types.Object) {
	for _, field := range f.Type.Params.List {
		for _, name := range field.Names {
			out = append(out, u.info.Defs[name])
		}
	}
	return out
}

// recursiveCalls are the calls of a function to itself.
func (u *unit) recursiveCalls(f *ast.FuncDecl) (out []*ast.CallExpr) {
	self, _ := u.info.Defs[f.Name].(*types.Func)
	for _, c := range u.calls[self] {
		if c.Pos() >= f.Pos() && c.End() <= f.End() {
			out = append(out, c)
		}
	}
	return out
}

// tail reports a call whose result is returned as it is.
func (u *unit) tail(c *ast.CallExpr) bool {
	switch p := u.parent[c].(type) {
	case *ast.ReturnStmt:
		return len(p.Results) == 1
	case *ast.ExprStmt:
		list := body(u.parent[p])
		i := slices.Index(list, ast.Stmt(p))
		return i >= 0 && i+1 < len(list) && u.terminates(list[i+1])
	}
	return false
}

// comparisons collects the constants one `if` chain compares a single expression with.
func (u *unit) chain(s *ast.IfStmt) (n int) {
	of := ""
	for ; s != nil; s, _ = s.Else.(*ast.IfStmt) {
		b, ok := s.Cond.(*ast.BinaryExpr)
		if !ok || b.Op != token.EQL || u.value(b.Y) == nil || of != "" && text(b.X) != of {
			return n
		}
		of, n = text(b.X), n+1
	}
	return n
}

func init() {
	// ---- redundancy: work that changes nothing ----
	on("dead", "blank-of-used", "`_ = x` for a variable that is used anyway", func(u *unit, a *ast.AssignStmt) bool {
		if len(a.Lhs) != 1 || len(a.Rhs) != 1 || text(a.Lhs[0]) != "_" || a.Tok != token.ASSIGN {
			return false
		}
		o := u.object(a.Rhs[0])
		return o != nil && len(u.reads(o)) > 0
	})
	on("dead", "discarded-pure-call", "a result nobody takes, from a call with no effect", func(u *unit, s *ast.ExprStmt) bool {
		return u.named(s.X, "strings.", "strconv.", "math.", "slices.Clone", "slices.Sorted", "append", "len")
	})
	on("dead", "copy-alias", "one variable is only another name for a second", func(u *unit, a *ast.AssignStmt) bool {
		if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return false
		}
		from, ok := u.object(a.Rhs[0]).(*types.Var)
		to := u.object(a.Lhs[0])
		return ok && to != nil && len(u.writes[to]) == 1 && from.Parent() != u.pkg.Scope() && len(u.writes[from]) <= 1
	})
	on("dead", "self-assignment", "a value assigned to itself", func(u *unit, a *ast.AssignStmt) bool {
		return a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 && text(a.Lhs[0]) == text(a.Rhs[0]) && u.pure(a.Lhs[0])
	})
	on("dead", "written-never-read", "a variable is assigned and its value never used", func(u *unit, a *ast.AssignStmt) bool {
		if a.Tok != token.DEFINE {
			return false
		}
		return slices.ContainsFunc(a.Lhs, func(l ast.Expr) bool {
			v, ok := u.object(l).(*types.Var)
			return ok && len(u.reads(v)) == 0
		})
	})
	on("dead", "parameter-unused", "a parameter nothing reads", func(u *unit, f *ast.FuncDecl) bool {
		return f.Body != nil && f.Recv == nil && slices.ContainsFunc(u.params(f), func(o types.Object) bool {
			return o != nil && o.Name() != "_" && len(u.reads(o)) == 0
		})
	})
	on("dead", "function-unused", "a function nothing calls", func(u *unit, f *ast.FuncDecl) bool {
		o := u.info.Defs[f.Name]
		return f.Recv == nil && o != nil && f.Name.Name != "main" && f.Name.Name != "init" && len(u.uses[o]) <= 1
	})
	on("dead", "result-ignored", "every caller throws the result away", func(u *unit, f *ast.FuncDecl) bool {
		o, ok := u.info.Defs[f.Name].(*types.Func)
		if !ok || f.Type.Results == nil || len(u.calls[o]) == 0 {
			return false
		}
		return !slices.ContainsFunc(u.calls[o], func(c *ast.CallExpr) bool {
			_, dropped := u.parent[c].(*ast.ExprStmt)
			return !dropped
		})
	})
	on("dead", "branches-identical", "both arms of an if do the same", func(u *unit, s *ast.IfStmt) bool {
		other, ok := s.Else.(*ast.BlockStmt)
		if !ok || len(other.List) != len(s.Body.List) || len(other.List) == 0 {
			return false
		}
		return sameStatements(u, s.Body.List, other.List)
	})
	on("dead", "condition-constant", "a condition known while compiling", func(u *unit, s *ast.IfStmt) bool { return u.value(s.Cond) != nil })
	on("dead", "condition-repeated", "an else-if asks what was already asked", func(u *unit, s *ast.IfStmt) bool {
		seen := map[string]bool{}
		for ; s != nil; s, _ = s.Else.(*ast.IfStmt) {
			if seen[text(s.Cond)] {
				return true
			}
			seen[text(s.Cond)] = true
		}
		return false
	})
	on("dead", "compare-with-bool", "comparing with true or false", func(u *unit, b *ast.BinaryExpr) bool {
		if b.Op != token.EQL && b.Op != token.NEQ {
			return false
		}
		return text(b.X) == "true" || text(b.Y) == "true" || text(b.X) == "false" || text(b.Y) == "false"
	})
	on("dead", "if-returns-bool", "`if c { return true }; return false` is `return c`", func(u *unit, b *ast.BlockStmt) bool {
		for i := 0; i+1 < len(b.List); i++ {
			s, ok := b.List[i].(*ast.IfStmt)
			if ok && s.Else == nil && s.Init == nil && u.returnsBool(only(s.Body)) && u.returnsBool(b.List[i+1]) {
				return true
			}
		}
		return false
	})
	on("shape", "else-after-return", "else after a branch that always leaves", func(u *unit, s *ast.IfStmt) bool {
		return s.Else != nil && len(s.Body.List) > 0 && u.terminates(s.Body.List[len(s.Body.List)-1])
	})
	on("dead", "double-negation", "!!x", func(u *unit, x *ast.UnaryExpr) bool {
		y, ok := ast.Unparen(x.X).(*ast.UnaryExpr)
		return ok && x.Op == token.NOT && y.Op == token.NOT
	})
	on("dead", "negated-comparison", "!(a < b) is a >= b", func(u *unit, x *ast.UnaryExpr) bool {
		b, ok := ast.Unparen(x.X).(*ast.BinaryExpr)
		return ok && x.Op == token.NOT && slices.Contains([]token.Token{token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ}, b.Op) && u.is(b.X, types.IsInteger)
	})
	on("dead", "conversion-to-same", "converting a value to the type it has", func(u *unit, c *ast.CallExpr) bool {
		if len(c.Args) != 1 || !u.info.Types[c.Fun].IsType() || u.value(c.Args[0]) != nil {
			return false
		}
		from, to := u.typeOf(c.Args[0]), u.typeOf(c)
		return from != nil && to != nil && types.Identical(from, to)
	})
	on("dead", "length-never-negative", "len(x) compared as if it could be below zero", func(u *unit, b *ast.BinaryExpr) bool {
		v := u.value(b.Y)
		return u.named(b.X, "len", "cap") && v != nil && v.String() == "0" && (b.Op == token.LSS || b.Op == token.GEQ)
	})
	on("dead", "arithmetic-identity", "adding 0 or multiplying by 1", func(u *unit, b *ast.BinaryExpr) bool {
		v := u.value(b.Y)
		if v == nil || u.value(b.X) != nil || !u.is(b, types.IsInteger) {
			return false
		}
		return v.String() == "0" && (b.Op == token.ADD || b.Op == token.SUB) || v.String() == "1" && (b.Op == token.MUL || b.Op == token.QUO)
	})
	on("dead", "call-repeated", "the same pure call twice in one block: keep its result", func(u *unit, b *ast.BlockStmt) bool {
		return repeatedIn(b, func(c *ast.CallExpr) bool {
			return len(c.Args) > 0 && u.named(c, "strings.", "strconv.", "math.", "rt.List.At") && u.pure(c) &&
				!slices.ContainsFunc(c.Args, func(a ast.Expr) bool { o, ok := u.root(a).(*types.Var); return ok && len(u.writes[o]) > 1 })
		}, 2)
	})
	on("dead", "map-looked-up-twice", "checked, then fetched again: keep what the check returned", func(u *unit, s *ast.IfStmt) bool {
		init, ok := s.Init.(*ast.AssignStmt)
		if !ok || len(init.Rhs) != 1 || len(init.Lhs) != 2 || text(init.Lhs[0]) != "_" {
			return false
		}
		i, ok := init.Rhs[0].(*ast.IndexExpr)
		return ok && contains(s.Body, func(n ast.Node) bool { x, ok := n.(*ast.IndexExpr); return ok && text(x) == text(i) })
	})
	on("dead", "map-double-hash", "m[k] = m[k] + 1 hashes k twice: use +=", func(u *unit, a *ast.AssignStmt) bool {
		i, ok := a.Lhs[0].(*ast.IndexExpr)
		if !ok || a.Tok != token.ASSIGN || u.typeOf(i.X) == nil {
			return false
		}
		if _, m := u.typeOf(i.X).Underlying().(*types.Map); !m {
			return false
		}
		b, ok := a.Rhs[0].(*ast.BinaryExpr)
		return ok && text(b.X) == text(i)
	})
	// ---- shape: control flow the compiler handles less well ----
	on("shape", "type-switch-small", "a type switch with one or two cases: an assertion is cheaper", func(u *unit, s *ast.TypeSwitchStmt) bool { return len(s.Body.List) <= 2 })
	on("shape", "type-switch-in-loop", "a type switch each turn is hashed: an integer tag can jump", func(u *unit, s *ast.TypeSwitchStmt) bool { return u.inLoop(s) })
	on("shape", "string-switch-in-loop", "strings are compared each turn: switch on a small integer", func(u *unit, s *ast.SwitchStmt) bool {
		return s.Tag != nil && u.is(s.Tag, types.IsString) && u.inLoop(s)
	})
	on("shape", "if-chain-of-constants", "three or more equality tests of one value: a switch can use a table", func(u *unit, s *ast.IfStmt) bool {
		if p, ok := u.parent[s].(*ast.IfStmt); ok && p.Else == ast.Stmt(s) {
			return false
		}
		return u.chain(s) >= 3
	})
	on("shape", "argument-always-same", "every caller passes the same constant: specialise", func(u *unit, f *ast.FuncDecl) bool {
		o, ok := u.info.Defs[f.Name].(*types.Func)
		if !ok || o.Signature().Variadic() {
			return false
		}
		var outside []*ast.CallExpr
		for _, c := range u.calls[o] {
			if c.Pos() < f.Pos() || c.End() > f.End() {
				outside = append(outside, c)
			}
		}
		if len(outside) < 2 {
			return false
		}
		for i := range outside[0].Args {
			first := u.value(outside[0].Args[i])
			if first != nil && !slices.ContainsFunc(outside[1:], func(c *ast.CallExpr) bool {
				v := u.value(c.Args[i])
				return v == nil || v.ExactString() != first.ExactString()
			}) {
				return true
			}
		}
		return false
	})
	on("shape", "parameter-only-passed-on", "a parameter only handed to the recursive call", func(u *unit, f *ast.FuncDecl) bool {
		calls := u.recursiveCalls(f)
		if len(calls) == 0 {
			return false
		}
		for i, o := range u.params(f) {
			reads := u.reads(o)
			if o == nil || len(reads) == 0 {
				continue
			}
			passed := !slices.ContainsFunc(reads, func(id *ast.Ident) bool {
				c, ok := u.parent[id].(*ast.CallExpr)
				return !ok || !slices.Contains(calls, c) || i >= len(c.Args) || c.Args[i] != ast.Expr(id)
			})
			if passed {
				return true
			}
		}
		return false
	})
	on("shape", "recursion-not-tail", "recursion with work left after the call grows the stack", func(u *unit, f *ast.FuncDecl) bool {
		return slices.ContainsFunc(u.recursiveCalls(f), func(c *ast.CallExpr) bool { return !u.tail(c) })
	})
	on("shape", "tail-call-not-looped", "a self tail call left as a call", func(u *unit, f *ast.FuncDecl) bool {
		return slices.ContainsFunc(u.recursiveCalls(f), func(c *ast.CallExpr) bool { return u.tail(c) && !u.inLoop(c) })
	})
	on("shape", "mutual-recursion", "two functions call each other: neither can be inlined or looped", func(u *unit, f *ast.FuncDecl) bool {
		self, ok := u.info.Defs[f.Name].(*types.Func)
		return ok && slices.ContainsFunc(u.callees[self], func(g *types.Func) bool {
			return g != self && slices.Contains(u.callees[g], self)
		})
	})
	on("shape", "copying-recursion", "a copying update on the way down the recursion: quadratic unless owned", func(u *unit, c *ast.CallExpr) bool {
		if !u.named(c, "rt.List.Set", "rt.List.Append", "rt.List.Swap", "rt.List.Concat", "rt.Dict.Set") {
			return false
		}
		for p := u.parent[c]; p != nil; p = u.parent[p] {
			if f, ok := p.(*ast.FuncDecl); ok {
				return len(u.recursiveCalls(f)) > 0
			}
		}
		return false
	})
	on("shape", "hot-function-too-big", "called in a loop and too large to inline: split off the common path", func(u *unit, f *ast.FuncDecl) bool {
		o, ok := u.info.Defs[f.Name].(*types.Func)
		if !ok || f.Body == nil || !slices.ContainsFunc(u.calls[o], func(c *ast.CallExpr) bool { return u.inLoop(c) }) {
			return false
		}
		n := 0
		ast.Inspect(f.Body, func(m ast.Node) bool {
			if m != nil {
				n++
			}
			return true
		})
		return n > 80
	})
	on("shape", "tiny-function-with-check", "a small function that formats its panic cannot be inlined", func(u *unit, c *ast.CallExpr) bool {
		x := inner(c, 0)
		return u.named(c, "panic") && x != nil && u.named(x, "fmt.Sprintf", "fmt.Errorf", "errors.New")
	})
	on("shape", "power-small-integer", "math.Pow with a small whole exponent: multiply", func(u *unit, c *ast.CallExpr) bool {
		if !u.named(c, "math.Pow", "rt.Pow") || u.value(c.Args[len(c.Args)-1]) == nil {
			return false
		}
		v := u.value(c.Args[len(c.Args)-1]).String()
		return v == "2" || v == "3" || v == "4"
	})
	on("shape", "signed-power-of-two", "signed % or / by a power of two needs a sign fix: unsigned if never negative", func(u *unit, b *ast.BinaryExpr) bool {
		v := u.value(b.Y)
		if (b.Op != token.REM && b.Op != token.QUO) || v == nil || u.value(b.X) != nil || !u.is(b, types.IsInteger) || u.is(b, types.IsUnsigned) {
			return false
		}
		n, ok := constant.Int64Val(constant.ToInt(v))
		return ok && n > 1 && n&(n-1) == 0
	})
	on("shape", "case-bodies-identical", "two cases of a switch do the same", func(u *unit, s *ast.BlockStmt) bool {
		var arms [][]ast.Stmt
		for _, c := range s.List {
			cc, ok := c.(*ast.CaseClause)
			if !ok {
				return false
			}
			if len(cc.Body) > 0 && slices.ContainsFunc(arms, func(a []ast.Stmt) bool { return sameStatements(u, a, cc.Body) }) {
				return true
			}
			arms = append(arms, cc.Body)
		}
		return false
	})
	on("shape", "deep-nesting", "four or more nested ifs: hard to predict and to read", func(u *unit, s *ast.IfStmt) bool {
		depth := 0
		for p := u.parent[s]; p != nil; p = u.parent[p] {
			if i, ok := p.(*ast.IfStmt); ok && !strings.HasPrefix(text(i.Cond), "nil") {
				depth++
			}
			if _, fn := p.(*ast.FuncDecl); fn {
				break
			}
		}
		return depth == 4
	})
}
