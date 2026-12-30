// The registry of checks, and those about what happens once per turn of a loop.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
)

// check is one thing that could be better or go wrong.
type check struct {
	group, id, says string
	at              reflect.Type // the one kind of node it reads, or nil for any
	marked          bool         // decided by the path passes, which mark the nodes themselves
	fires           func(*unit, ast.Node) bool
}

// index finds the checks to ask about a node without asking all of them.
type index struct {
	kinds map[reflect.Type][]*check
	any   []*check
	marks map[string]*check
}

// indexed sorts the checks by what they read.
func indexed() *index {
	x := &index{kinds: map[reflect.Type][]*check{}, marks: map[string]*check{}}
	for _, c := range checks {
		switch {
		case c.marked:
			x.marks[c.id] = c
		case c.at == nil:
			x.any = append(x.any, c)
		default:
			x.kinds[c.at] = append(x.kinds[c.at], c)
		}
	}
	return x
}

// checks is every check, in the order they were written.
var checks []*check

// on registers a check asked about each node of one kind.
func on[N ast.Node](group, id, says string, f func(*unit, N) bool) {
	at := reflect.TypeFor[N]()
	if at.Kind() == reflect.Interface { // any expression or statement
		at = nil
	}
	checks = append(checks, &check{group: group, id: id, says: says, at: at, fires: func(u *unit, n ast.Node) bool {
		x, ok := n.(N)
		return ok && f(u, x)
	}})
}

// inLoopCall registers a call that should not be made on every turn.
func inLoopCall(id, says string, names ...string) {
	on("loop", id, says, func(u *unit, c *ast.CallExpr) bool { return u.inLoop(c) && u.named(c, names...) })
}

// loopBody is the statements of either kind of loop.
func loopBody(n ast.Node) *ast.BlockStmt {
	switch x := n.(type) {
	case *ast.ForStmt:
		return x.Body
	case *ast.RangeStmt:
		return x.Body
	}
	return nil
}

// declaredOutside reports a variable that lives across the turns of the loop.
func declaredOutside(o types.Object, loop ast.Node) bool {
	return o != nil && (o.Pos() < loop.Pos() || o.Pos() > loop.End())
}

// selfUpdate matches `x = f(x, ...)` or `x = x.M(...)` in a loop, x declared outside it.
func (u *unit) selfUpdate(a *ast.AssignStmt, names ...string) bool {
	l := u.loop(a)
	if l == nil || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return false
	}
	o := u.object(a.Lhs[0])
	call, ok := a.Rhs[0].(*ast.CallExpr)
	return ok && declaredOutside(o, l) && u.named(call, names...) && u.mentions(call, o)
}

// emptySlice reports a variable declared as a slice with nothing reserved.
func (u *unit) emptySlice(o types.Object) bool {
	if o == nil {
		return false
	}
	for _, id := range u.uses[o] {
		switch p := u.parent[id].(type) {
		case *ast.ValueSpec:
			if len(p.Values) == 0 {
				_, ok := o.Type().Underlying().(*types.Slice)
				return ok
			}
		case *ast.AssignStmt:
			if p.Tok == token.DEFINE && len(p.Rhs) == 1 {
				lit, ok := p.Rhs[0].(*ast.CompositeLit)
				if ok && len(lit.Elts) == 0 {
					_, slice := o.Type().Underlying().(*types.Slice)
					return slice
				}
				return false
			}
		}
	}
	return false
}

// repeatedIn counts how often each expression of one kind is written under a node.
func repeatedIn[N ast.Expr](n ast.Node, keep func(N) bool, times int) bool {
	count := map[string]int{}
	found := false
	ast.Inspect(n, func(m ast.Node) bool {
		if x, ok := m.(N); ok && keep(x) {
			count[text(x)]++
			found = found || count[text(x)] >= times
		}
		return !found
	})
	return found
}

func init() {
	// ---- loops: work that is repeated ----
	on("loop", "defer-in-loop", "deferred calls pile up until the function returns", func(u *unit, d *ast.DeferStmt) bool { return u.inLoop(d) })
	on("loop", "goroutine-per-turn", "a goroutine each turn: bound them with workers", func(u *unit, g *ast.GoStmt) bool { return u.inLoop(g) })
	on("loop", "append-unreserved", "append grows a slice with no capacity reserved", func(u *unit, a *ast.AssignStmt) bool {
		return u.selfUpdate(a, "append") && u.emptySlice(u.object(a.Lhs[0]))
	})
	on("loop", "string-grow", "string built by += copies all of it each turn", func(u *unit, a *ast.AssignStmt) bool {
		l := u.loop(a)
		return l != nil && a.Tok == token.ADD_ASSIGN && u.is(a.Lhs[0], types.IsString) && declaredOutside(u.root(a.Lhs[0]), l) && !u.oncePerTurn(a.Lhs[0], l)
	})
	on("loop", "map-unsized", "map filled in a loop with no size given", func(u *unit, a *ast.AssignStmt) bool {
		i, ok := a.Lhs[0].(*ast.IndexExpr)
		if !ok || !u.inLoop(a) {
			return false
		}
		o := u.object(i.X)
		if o == nil {
			return false
		}
		if _, is := o.Type().Underlying().(*types.Map); !is {
			return false
		}
		return slices.ContainsFunc(u.uses[o], func(id *ast.Ident) bool {
			def, ok := u.parent[id].(*ast.AssignStmt)
			if !ok || def.Tok != token.DEFINE || len(def.Rhs) != 1 {
				return false
			}
			if c, ok := def.Rhs[0].(*ast.CallExpr); ok {
				return u.named(c, "make") && len(c.Args) == 1
			}
			lit, ok := def.Rhs[0].(*ast.CompositeLit)
			return ok && len(lit.Elts) == 0
		})
	})
	inLoopCall("make-in-loop", "allocates each turn: reuse one buffer if its use ends with the turn", "make")
	on("loop", "pointer-literal-in-loop", "&T{} each turn is likely a heap object each turn", func(u *unit, x *ast.UnaryExpr) bool {
		_, ok := x.X.(*ast.CompositeLit)
		return ok && x.Op == token.AND && u.inLoop(x)
	})
	on("loop", "slice-literal-in-loop", "a slice or map literal is made each turn", func(u *unit, x *ast.CompositeLit) bool {
		t := u.typeOf(x)
		if t == nil || !u.inLoop(x) {
			return false
		}
		switch t.Underlying().(type) {
		case *types.Slice, *types.Map:
			return true
		}
		return false
	})
	on("loop", "closure-in-loop", "a function literal is made each turn", func(u *unit, f *ast.FuncLit) bool { return u.inLoop(f) })
	inLoopCall("regexp-in-loop", "compile the pattern once, outside the loop", "regexp.Compile", "regexp.MustCompile", "regexp.MatchString")
	inLoopCall("timer-in-loop", "a new timer each turn: reuse one", "time.After", "time.NewTimer", "time.Tick")
	inLoopCall("fmt-in-loop", "fmt reflects and boxes on every call", "fmt.Sprintf", "fmt.Sprint", "fmt.Sprintln", "fmt.Fprintf")
	inLoopCall("sort-in-loop", "sorting every turn: keep it sorted, or sort once", "slices.Sort", "slices.SortFunc", "slices.SortStableFunc", "sort.Slice", "sort.Ints", "sort.Strings", "rt.List.SortBy", "rt.SortedNumbers")
	inLoopCall("linear-search-in-loop", "a linear search each turn is quadratic: index by a map", "slices.Contains", "slices.Index", "slices.ContainsFunc", "rt.List.Any", "rt.List.Find")
	inLoopCall("reflect-in-loop", "reflection each turn", "reflect.")
	inLoopCall("error-in-loop", "an error value is built each turn", "errors.New", "fmt.Errorf")
	inLoopCall("lock-in-loop", "locking each turn: batch the work under one lock", "sync.Mutex.Lock", "sync.RWMutex.Lock", "sync.RWMutex.RLock")
	inLoopCall("list-set-copies", "List.Set copies the whole list each turn", "rt.List.Set", "rt.List.Swap", "rt.List.Update", "rt.List.InsertAt", "rt.List.RemoveAt")
	inLoopCall("dict-set-copies", "Dict.Set copies a path each turn: use the owned form", "rt.Dict.Set", "rt.Dict.Remove")
	on("loop", "list-concat-grows", "a list rebuilt by Concat each turn", func(u *unit, a *ast.AssignStmt) bool { return u.selfUpdate(a, "rt.List.Concat", "slices.Concat") })
	on("loop", "bytes-concat-grows", "bytes rebuilt by Concat each turn: quadratic", func(u *unit, a *ast.AssignStmt) bool { return u.selfUpdate(a, "rt.Bytes.Concat") })
	on("loop", "channel-in-loop", "a channel operation per item: send batches", func(u *unit, s *ast.SendStmt) bool { return u.inLoop(s) })
	on("loop", "conversion-invariant", "the same []byte or string conversion every turn: hoist it", func(u *unit, c *ast.CallExpr) bool {
		l := u.loop(c)
		if l == nil || len(c.Args) != 1 || !u.info.Types[c.Fun].IsType() || u.value(c) != nil {
			return false
		}
		from, to := u.typeOf(c.Args[0]), u.typeOf(c)
		return from != nil && to != nil && !types.Identical(from.Underlying(), to.Underlying()) &&
			(u.is(c, types.IsString) || text(c.Fun) == "[]byte" || text(c.Fun) == "[]rune") && u.invariant(c.Args[0], l)
	})
	on("loop", "call-invariant", "a pure call with the same arguments every turn: hoist it", func(u *unit, c *ast.CallExpr) bool {
		l := u.loop(c)
		if l == nil || len(c.Args) == 0 || !u.named(c, "strings.", "strconv.", "math.", "utf8.") {
			return false
		}
		return !slices.ContainsFunc(c.Args, func(a ast.Expr) bool { return !u.invariant(a, l) })
	})
	on("loop", "map-lookup-invariant", "the same map entry is looked up every turn: hoist it", func(u *unit, i *ast.IndexExpr) bool {
		l := u.loop(i)
		if l == nil || u.typeOf(i.X) == nil {
			return false
		}
		_, ok := u.typeOf(i.X).Underlying().(*types.Map)
		return ok && u.invariant(i, l)
	})
	on("loop", "branch-invariant", "a condition that never changes inside the loop: test it outside", func(u *unit, s *ast.IfStmt) bool {
		l := u.loop(s)
		return l != nil && u.value(s.Cond) == nil && u.invariant(s.Cond, l) && !contains(s.Cond, func(n ast.Node) bool { _, c := n.(*ast.CallExpr); return c })
	})
	on("loop", "divide-invariant", "division by the same value every turn", func(u *unit, b *ast.BinaryExpr) bool {
		l := u.loop(b)
		return l != nil && (b.Op == token.QUO || b.Op == token.REM) && u.value(b.Y) == nil && u.invariant(b.Y, l) && u.is(b, types.IsInteger)
	})
	on("loop", "multiply-induction", "index * stride each turn: keep a running offset", func(u *unit, b *ast.BinaryExpr) bool {
		f, ok := u.loop(b).(*ast.ForStmt)
		if !ok || b.Op != token.MUL || f.Post == nil {
			return false
		}
		post, ok := f.Post.(*ast.IncDecStmt)
		if !ok {
			return false
		}
		i := u.object(post.X)
		return u.object(b.X) == i && u.invariant(b.Y, f) || u.object(b.Y) == i && u.invariant(b.X, f)
	})
	on("loop", "bounds-neighbour", "s[i±1] keeps its bounds check: reslice or compare first", func(u *unit, i *ast.IndexExpr) bool {
		b, ok := i.Index.(*ast.BinaryExpr)
		return ok && u.inLoop(i) && (b.Op == token.ADD || b.Op == token.SUB) && u.value(b.Y) != nil && !u.eliminated(i)
	})
	on("loop", "bounds-second-slice", "a second slice indexed by another's range index keeps its check", func(u *unit, i *ast.IndexExpr) bool {
		r, ok := u.loop(i).(*ast.RangeStmt)
		if !ok || r.Key == nil || u.object(i.Index) == nil || u.object(i.Index) != u.object(r.Key) || u.typeOf(i.X) == nil {
			return false
		}
		if _, slice := u.typeOf(i.X).Underlying().(*types.Slice); !slice {
			return false
		}
		return text(i.X) != text(r.X) && text(r.X) != text(i.X)+".Items" && !u.eliminated(i)
	})
	on("loop", "index-repeated", "the same element is loaded again: keep it in a local", func(u *unit, b *ast.BlockStmt) bool {
		l := u.loop(&ast.BadStmt{})
		if p := u.parent[b]; loopBody(p) == b {
			l = p
		}
		return l != nil && repeatedIn(b, func(i *ast.IndexExpr) bool {
			return u.invariant(i, l) || u.info.Types[i].IsValue() && u.object(i.X) != nil && !u.assigned(l)[u.root(i.X)]
		}, 2)
	})
	on("loop", "field-repeated", "a chain of fields is loaded three times a turn: keep it in a local", func(u *unit, b *ast.BlockStmt) bool {
		p := u.parent[b]
		if loopBody(p) != b {
			return false
		}
		return repeatedIn(b, func(s *ast.SelectorExpr) bool {
			_, deep := s.X.(*ast.SelectorExpr)
			return deep && u.info.Types[s].IsValue() && !u.assigned(p)[u.root(s)]
		}, 3)
	})
	on("loop", "range-copies-struct", "each turn copies a large struct: range over the index", func(u *unit, r *ast.RangeStmt) bool {
		return r.Value != nil && size(u.typeOf(r.Value)) > 64
	})
	on("loop", "box-in-loop", "a value is boxed into an interface each turn", func(u *unit, c *ast.CallExpr) bool {
		sig, ok := u.typeOf(c.Fun).(*types.Signature)
		if !ok || !u.inLoop(c) || u.info.Types[c.Fun].IsType() {
			return false
		}
		for i, a := range c.Args {
			var want types.Type
			switch {
			case sig.Variadic() && i >= sig.Params().Len()-1:
				if s, ok := sig.Params().At(sig.Params().Len() - 1).Type().(*types.Slice); ok && c.Ellipsis == token.NoPos {
					want = s.Elem()
				}
			case i < sig.Params().Len():
				want = sig.Params().At(i).Type()
			}
			got := u.typeOf(a)
			if want == nil || got == nil || u.value(a) != nil {
				continue
			}
			if _, generic := types.Unalias(want).(*types.TypeParam); generic || !types.IsInterface(want) || types.IsInterface(got) {
				continue
			}
			if _, pointer := got.Underlying().(*types.Pointer); !pointer && size(got) > 0 {
				return true
			}
		}
		return false
	})
	on("loop", "copy-by-hand", "element by element copy: use copy", func(u *unit, r *ast.RangeStmt) bool {
		if len(r.Body.List) != 1 || r.Key == nil {
			return false
		}
		if _, isMap := u.typeOf(r.X).Underlying().(*types.Map); isMap {
			return false
		}
		a, ok := r.Body.List[0].(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN {
			return false
		}
		i, ok := a.Lhs[0].(*ast.IndexExpr)
		if !ok || u.object(i.Index) != u.object(r.Key) {
			return false
		}
		if _, isMap := u.typeOf(i.X).Underlying().(*types.Map); isMap {
			return false
		}
		if r.Value != nil && u.object(a.Rhs[0]) == u.object(r.Value) {
			return true
		}
		j, ok := a.Rhs[0].(*ast.IndexExpr)
		return ok && u.object(j.Index) == u.object(r.Key)
	})
	on("loop", "fill-by-hand", "slice filled with one value: slices.Repeat or clear", func(u *unit, r *ast.RangeStmt) bool {
		if len(r.Body.List) != 1 || r.Key == nil {
			return false
		}
		if _, isMap := u.typeOf(r.X).Underlying().(*types.Map); isMap {
			return false
		}
		a, ok := r.Body.List[0].(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN {
			return false
		}
		i, ok := a.Lhs[0].(*ast.IndexExpr)
		if !ok || u.object(i.Index) != u.object(r.Key) {
			return false
		}
		if _, isMap := u.typeOf(i.X).Underlying().(*types.Map); isMap {
			return false
		}
		return u.invariant(a.Rhs[0], r)
	})
	on("loop", "append-by-hand", "appending one by one what append(s, more...) takes at once", func(u *unit, r *ast.RangeStmt) bool {
		if len(r.Body.List) != 1 || r.Value == nil {
			return false
		}
		a, ok := r.Body.List[0].(*ast.AssignStmt)
		if !ok || len(a.Rhs) != 1 || !u.named(a.Rhs[0], "append") {
			return false
		}
		c := a.Rhs[0].(*ast.CallExpr)
		return len(c.Args) == 2 && u.object(c.Args[1]) == u.object(r.Value)
	})
	on("loop", "loops-to-fuse", "two loops in a row over the same range could be one", func(u *unit, b *ast.BlockStmt) bool {
		var last string
		for _, s := range b.List {
			over := ""
			switch x := s.(type) {
			case *ast.RangeStmt:
				over = strings.TrimSuffix(text(x.X), ".Items")
			case *ast.ForStmt:
				if x.Cond != nil {
					over = text(x.Cond)
				}
			}
			if over != "" && over == last {
				return true
			}
			if over != "" {
				last = over
			} else if _, decl := s.(*ast.DeclStmt); !decl {
				if a, ok := s.(*ast.AssignStmt); !ok || a.Tok != token.DEFINE && !u.named(a.Rhs[0], "make") {
					last = ""
				}
			}
		}
		return false
	})
	on("loop", "build-then-consume", "a list is built only for the next loop to walk: fuse them", func(u *unit, r *ast.RangeStmt) bool {
		o := u.root(r.X)
		if o == nil {
			return false
		}
		reads := u.reads(o)
		builtByLoop := slices.ContainsFunc(u.writes[o], func(w ast.Node) bool {
			return u.inLoop(w) && u.loop(w) != ast.Node(r)
		})
		others := 0
		for _, id := range reads {
			if id.Pos() > r.End() {
				others++
			}
		}
		_, slice := o.Type().Underlying().(*types.Slice)
		return builtByLoop && others == 0 && (slice || strings.Contains(o.Type().String(), "rt.List"))
	})
	on("loop", "nested-search", "a loop inside a loop looking for one match: use a map", func(u *unit, s *ast.IfStmt) bool {
		inner, ok := u.loop(s).(*ast.RangeStmt)
		if !ok || u.loop(inner) == nil {
			return false
		}
		b, ok := s.Cond.(*ast.BinaryExpr)
		return ok && b.Op == token.EQL && contains(s.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.BranchStmt:
				return x.Tok == token.BREAK
			case *ast.ReturnStmt:
				return true
			}
			return false
		})
	})
}
