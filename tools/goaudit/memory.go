// Checks about allocation, copying and the size of what is passed around.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// call registers a check on calls of the named functions that pass one more test.
func call(group, id, says string, names []string, also func(*unit, *ast.CallExpr) bool) {
	on(group, id, says, func(u *unit, c *ast.CallExpr) bool { return u.named(c, names...) && (also == nil || also(u, c)) })
}

// inner is the call that is the i-th argument, or the receiver, of a call.
func inner(c *ast.CallExpr, i int) *ast.CallExpr {
	if i < 0 {
		if s, ok := c.Fun.(*ast.SelectorExpr); ok {
			x, _ := ast.Unparen(s.X).(*ast.CallExpr)
			return x
		}
		return nil
	}
	if i >= len(c.Args) {
		return nil
	}
	x, _ := ast.Unparen(c.Args[i]).(*ast.CallExpr)
	return x
}

// definition is the call a variable was defined from, if it was.
func (u *unit) definition(o types.Object) *ast.CallExpr {
	if o == nil {
		return nil
	}
	for _, id := range u.uses[o] {
		if a, ok := u.parent[id].(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 && a.Lhs[0] == ast.Expr(id) {
			c, _ := a.Rhs[0].(*ast.CallExpr)
			return c
		}
	}
	return nil
}

// wrapped looks through rt.ListOf(x...) to x.
func (u *unit) wrapped(e ast.Expr) types.Object {
	if c, ok := ast.Unparen(e).(*ast.CallExpr); ok && u.named(c, "rt.ListOf") && len(c.Args) == 1 {
		e = c.Args[0]
	}
	return u.object(e)
}

// receiver is what a method is called on.
func receiver(c *ast.CallExpr) ast.Expr {
	if s, ok := c.Fun.(*ast.SelectorExpr); ok {
		return s.X
	}
	return nil
}

// consumedOnce reports a local made by one of these calls and read exactly once.
func (u *unit) consumedOnce(a *ast.AssignStmt, names ...string) bool {
	if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 || !u.named(a.Rhs[0], names...) {
		return false
	}
	o := u.object(a.Lhs[0])
	return o != nil && len(u.reads(o)) == 1
}

// signature is a function's type.
func (u *unit) signature(f *ast.FuncDecl) *types.Signature {
	if fn, ok := u.info.Defs[f.Name].(*types.Func); ok {
		return fn.Signature()
	}
	return nil
}

var copying = []string{"rt.List.SortBy", "rt.List.Reverse", "rt.List.Clone", "slices.Clone", "slices.Sorted", "rt.SortedNumbers", "bytes.Clone", "maps.Clone"}

func init() {
	// ---- memory: allocation and copying ----
	on("memory", "length-then-append", "make with a length, then append: the zeros stay in front", func(u *unit, a *ast.AssignStmt) bool {
		if len(a.Rhs) != 1 || !u.named(a.Rhs[0], "append") {
			return false
		}
		o := u.object(a.Lhs[0])
		d := u.definition(o)
		if d == nil || !u.named(d, "make") || len(d.Args) != 2 || u.value(d.Args[1]) != nil && u.value(d.Args[1]).String() == "0" {
			return false
		}
		_, slice := o.Type().Underlying().(*types.Slice)
		return slice
	})
	call("memory", "clone-of-fresh", "a copy of something just made", []string{"slices.Clone", "bytes.Clone", "maps.Clone"}, func(u *unit, c *ast.CallExpr) bool {
		x := inner(c, 0)
		return x != nil && u.named(x, "append", "make", "slices.Clone", "slices.Sorted", "slices.Collect", "maps.Clone", "strings.Split", "strings.Fields")
	})
	on("memory", "clone-never-changed", "cloned, then only read: no copy needed", func(u *unit, a *ast.AssignStmt) bool {
		if a.Tok != token.DEFINE || len(a.Rhs) != 1 || !u.named(a.Rhs[0], "slices.Clone", "maps.Clone") {
			return false
		}
		o := u.object(a.Lhs[0])
		return o != nil && len(u.writes[o]) == 1 && !slices.ContainsFunc(u.uses[o], func(id *ast.Ident) bool {
			_, passed := u.parent[id].(*ast.CallExpr)
			return passed
		})
	})
	on("memory", "enumerate-not-fused", "enumerate builds a list that one loop then walks", func(u *unit, a *ast.AssignStmt) bool { return u.consumedOnce(a, "rt.Enumerate") })
	on("memory", "range-materialized", "a range is built as a list to be walked once", func(u *unit, a *ast.AssignStmt) bool { return u.consumedOnce(a, "rt.Range") })
	on("memory", "pipeline-not-fused", "an intermediate list is made for one consumer", func(u *unit, a *ast.AssignStmt) bool {
		return u.consumedOnce(a, "rt.List.Map", "rt.List.Filter", "rt.List.FlatMap", "rt.Zip", "rt.ZipWith")
	})
	call("memory", "pipeline-chained", "map or filter straight into another list operation", []string{"rt.List.Map", "rt.List.Filter", "rt.List.Fold", "rt.List.Count", "rt.List.All", "rt.List.Any"}, func(u *unit, c *ast.CallExpr) bool {
		x := inner(c, -1)
		return x != nil && u.named(x, "rt.List.Map", "rt.List.Filter", "rt.List.FlatMap")
	})
	call("memory", "single-use-temporary", "a slice made only to be passed once to a call that reads it", []string{"rt.SumInts", "rt.Sum", "rt.SumFloats", "rt.Minimum", "rt.Maximum", "rt.SortedNumbers", "strings.Join", "rt.Join"}, func(u *unit, c *ast.CallExpr) bool {
		o := u.wrapped(c.Args[0])
		d := u.definition(o)
		return d != nil && u.named(d, "make") && !u.readAfter(o, c)
	})
	call("memory", "sprintf-simple", "Sprintf of only %d, %s and %v: strconv or + allocates less", []string{"fmt.Sprintf"}, func(u *unit, c *ast.CallExpr) bool {
		v := u.value(c.Args[0])
		if v == nil {
			return false
		}
		rest := v.String()
		for _, verb := range []string{"%d", "%s", "%v", "%%"} {
			rest = strings.ReplaceAll(rest, verb, "")
		}
		return !strings.Contains(rest, "%")
	})
	call("memory", "sprint-single", "Sprint of one value: convert it directly", []string{"fmt.Sprint"}, func(u *unit, c *ast.CallExpr) bool { return len(c.Args) == 1 })
	call("memory", "writestring-sprintf", "format straight into the writer with Fprintf", []string{"strings.Builder.WriteString", "bytes.Buffer.WriteString", "bufio.Writer.WriteString"}, func(u *unit, c *ast.CallExpr) bool {
		x := inner(c, 0)
		return x != nil && u.named(x, "fmt.Sprintf", "fmt.Sprint")
	})
	on("memory", "bytes-of-sprintf", "[]byte(fmt.Sprintf) copies twice: use fmt.Appendf", func(u *unit, c *ast.CallExpr) bool {
		x := inner(c, 0)
		return x != nil && u.info.Types[c.Fun].IsType() && text(c.Fun) == "[]byte" && u.named(x, "fmt.Sprintf", "fmt.Sprint")
	})
	on("memory", "builder-without-grow", "a Builder written in a loop without Grow", func(u *unit, d *ast.ValueSpec) bool {
		if d.Type == nil || text(d.Type) != "strings.Builder" && text(d.Type) != "bytes.Buffer" {
			return false
		}
		o := u.info.Defs[d.Names[0]]
		grown, looped := false, false
		for _, id := range u.uses[o] {
			if s, ok := u.parent[id].(*ast.SelectorExpr); ok {
				grown = grown || s.Sel.Name == "Grow"
				looped = looped || strings.HasPrefix(s.Sel.Name, "Write") && u.inLoop(s)
			}
		}
		return looped && !grown
	})
	on("memory", "number-to-string-joined", "a string is made per number only to be joined: append to one buffer", func(u *unit, b *ast.BinaryExpr) bool {
		if p, ok := u.parent[b].(*ast.BinaryExpr); ok && p.Op == token.ADD || b.Op != token.ADD || !u.is(b, types.IsString) {
			return false
		}
		n := 0
		ast.Inspect(b, func(m ast.Node) bool {
			if c, ok := m.(*ast.CallExpr); ok && u.named(c, "strconv.Itoa", "strconv.FormatInt", "strconv.FormatFloat", "rt.Int.Show", "rt.Text", "rt.TextOf", "rt.ToFixed") {
				n++
			}
			return true
		})
		return n >= 2
	})
	call("memory", "variadic-in-loop", "a variadic call allocates its slice each turn", []string{"rt.ListOf", "fmt.Println", "rt.Println", "rt.Print"}, func(u *unit, c *ast.CallExpr) bool {
		return u.inLoop(c) && len(c.Args) > 0 && c.Ellipsis == token.NoPos
	})
	on("memory", "explicit-boxing", "a value converted to any is boxed", func(u *unit, c *ast.CallExpr) bool {
		if len(c.Args) != 1 || !u.info.Types[c.Fun].IsType() || !types.IsInterface(u.typeOf(c)) {
			return false
		}
		from := u.typeOf(c.Args[0])
		return from != nil && !types.IsInterface(from)
	})
	on("memory", "address-returned", "the address of a local is returned, so it lives on the heap", func(u *unit, r *ast.ReturnStmt) bool {
		return slices.ContainsFunc(r.Results, func(e ast.Expr) bool {
			x, ok := e.(*ast.UnaryExpr)
			if !ok || x.Op != token.AND {
				return false
			}
			_, lit := x.X.(*ast.CompositeLit)
			return lit || u.object(x.X) != nil
		})
	})
	param := func(id, says string, big func(types.Type) bool) {
		on("memory", id, says, func(u *unit, f *ast.FuncDecl) bool {
			sig := u.signature(f)
			if sig == nil {
				return false
			}
			for v := range sig.Params().Variables() {
				if big(v.Type()) {
					return true
				}
			}
			return false
		})
	}
	param("large-struct-parameter", "a struct over 128 bytes is copied on every call", func(t types.Type) bool {
		_, ok := t.Underlying().(*types.Struct)
		return ok && size(t) > 128
	})
	param("large-array-parameter", "an array over 64 bytes is copied on every call", func(t types.Type) bool {
		_, ok := t.Underlying().(*types.Array)
		return ok && size(t) > 64
	})
	on("memory", "large-struct-result", "a struct over 128 bytes is copied on every return", func(u *unit, f *ast.FuncDecl) bool {
		sig := u.signature(f)
		if sig == nil {
			return false
		}
		for v := range sig.Results().Variables() {
			if _, ok := v.Type().Underlying().(*types.Struct); ok && size(v.Type()) > 128 {
				return true
			}
		}
		return false
	})
	on("memory", "large-value-receiver", "a method takes a struct over 128 bytes by value", func(u *unit, f *ast.FuncDecl) bool {
		sig := u.signature(f)
		return sig != nil && sig.Recv() != nil && size(sig.Recv().Type()) > 128
	})
	on("memory", "padded-struct", "fields in another order would make the struct smaller", func(u *unit, t *ast.TypeSpec) bool {
		o := u.info.Defs[t.Name]
		if o == nil || t.TypeParams != nil {
			return false
		}
		s, ok := o.Type().Underlying().(*types.Struct)
		if !ok {
			return false
		}
		var fields []*types.Var
		for v := range s.Fields() {
			if size(v.Type()) == 0 {
				return false
			}
			fields = append(fields, v)
		}
		slices.SortStableFunc(fields, func(a, b *types.Var) int { return int(sizes.Alignof(b.Type()) - sizes.Alignof(a.Type())) })
		return size(types.NewStruct(fields, nil)) < size(s)
	})
	on("memory", "captured-and-changed", "a closure changes a variable outside it, which moves to the heap", func(u *unit, f *ast.FuncLit) bool {
		return contains(f.Body, func(n ast.Node) bool {
			return slices.ContainsFunc(written(n), func(l ast.Expr) bool {
				v, ok := u.changed(l).(*types.Var)
				return ok && !v.IsField() && v.Parent() != u.pkg.Scope() && (v.Pos() < f.Pos() || v.Pos() > f.End()) && !u.keptOn(v, f)
			})
		})
	})
	on("memory", "wrapper-closure", "a literal that only passes its arguments on: pass the function", func(u *unit, f *ast.FuncLit) bool {
		if len(f.Body.List) != 1 {
			return false
		}
		r, ok := f.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(r.Results) != 1 {
			return false
		}
		c, ok := r.Results[0].(*ast.CallExpr)
		if !ok || u.own(c) == nil {
			return false
		}
		var names []string
		for _, p := range f.Type.Params.List {
			for _, n := range p.Names {
				names = append(names, n.Name)
			}
		}
		if len(names) != len(c.Args) {
			return false
		}
		for i, a := range c.Args {
			if text(a) != names[i] {
				return false
			}
		}
		return true
	})
	on("memory", "immediate-closure", "a literal called where it is written: a plain `if` is cheaper to compile and to read", func(u *unit, c *ast.CallExpr) bool {
		_, ok := c.Fun.(*ast.FuncLit)
		if !ok {
			return false
		}
		switch u.parent[c].(type) {
		case *ast.DeferStmt, *ast.GoStmt:
			return false
		}
		return true
	})
	on("memory", "queue-reslice", "s = s[n:] keeps the whole array alive", func(u *unit, a *ast.AssignStmt) bool {
		if len(a.Rhs) != 1 || a.Tok != token.ASSIGN {
			return false
		}
		s, ok := a.Rhs[0].(*ast.SliceExpr)
		return ok && s.Low != nil && s.High == nil && text(s.X) == text(a.Lhs[0]) && u.inLoop(a)
	})
}
