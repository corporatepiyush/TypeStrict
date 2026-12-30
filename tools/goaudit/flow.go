// Allocations along the ways a loop's turn can go: through its branches, taking the heaviest,
// and into every function it can be seen to call, in this package or another that was loaded.
// Which of them reach the heap is still the compiler's answer.
package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"maps"
	"slices"
	"strings"
)

// way is what one path allocates: how many times each site, and by which calls it was reached.
type way struct {
	times  map[*site]int
	via    map[*site]string
	unseen int // calls on it that cannot be followed: through an interface or a function value
}

// then adds what comes after on the same path.
func (w way) then(next way) way {
	if len(next.times) == 0 {
		w.unseen += next.unseen
		return w
	}
	out := way{maps.Clone(w.times), maps.Clone(w.via), w.unseen + next.unseen}
	if out.times == nil {
		out.times, out.via = map[*site]int{}, map[*site]string{}
	}
	for s, n := range next.times {
		out.times[s] += n
		out.via[s] = next.via[s]
	}
	return out
}

// weight is how many allocations the path makes.
func (w way) weight() (n int) {
	for _, times := range w.times {
		n += times
	}
	return n
}

// heavier is the branch that allocates most: the one a slab would have to be sized for.
func heavier(ways ...way) (most way) {
	for _, w := range ways {
		if w.weight() > most.weight() || most.times == nil && w.unseen > most.unseen {
			most = w
		}
	}
	return most
}

// declared is a function with a body, and the package it is in.
type declared struct {
	u    *unit
	decl *ast.FuncDecl
}

// reports are the names of functions whose call is the report of a failure.
var reports = map[string]bool{"fail": true, "failf": true, "fatal": true, "fatalf": true, "Fatal": true, "Fatalf": true, "Fatalln": true, "Panic": true, "Panicf": true, "panicf": true, "Errorf": true, "errorf": true}

// recursive are the functions that can reach themselves. What one of them allocates depends on
// how deep it goes, so a caller cannot be given a number for it.
func (f *flows) recursive() map[string]bool {
	calls := map[string][]string{}
	for name, d := range f.bodies {
		ast.Inspect(d.decl.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if fn, ok := d.u.calledFunction(c); ok && !reports[fn.Name()] {
					calls[name] = append(calls[name], fn.FullName())
				}
			}
			return true
		})
	}
	out := map[string]bool{}
	for name := range f.bodies {
		seen := map[string]bool{}
		next := slices.Clone(calls[name])
		for len(next) > 0 && !out[name] {
			to := next[len(next)-1]
			next = next[:len(next)-1]
			if to == name {
				out[name] = true
			} else if !seen[to] {
				seen[to] = true
				next = append(next, calls[to]...)
			}
		}
	}
	return out
}

// flows follows calls across the loaded packages.
type flows struct {
	bodies map[string]declared // by the function's full name, the same however it was imported
	at     map[ast.Node]*site
	known  map[string]way
	deep   map[string]bool // recursive, and so not summed
}

// called is the function a call names, where the name says which body runs.
func (u *unit) calledFunction(c *ast.CallExpr) (*types.Func, bool) {
	fun := ast.Unparen(c.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = index.X
	}
	var name *ast.Ident
	switch f := fun.(type) {
	case *ast.Ident:
		name = f
	case *ast.SelectorExpr:
		name = f.Sel
		if s := u.info.Selections[f]; s != nil && types.IsInterface(s.Recv()) {
			return nil, false
		}
	default:
		return nil, false
	}
	fn, ok := u.info.Uses[name].(*types.Func)
	if !ok {
		return nil, false
	}
	return fn.Origin(), true
}

// function is the heaviest path through a function's body.
func (f *flows) function(name string) way {
	if w, ok := f.known[name]; ok {
		return w
	}
	d, ok := f.bodies[name]
	if !ok {
		return way{}
	}
	w := f.walk(d.u, d.decl.Body)
	f.known[name] = w
	return w
}

// walk is the heaviest path through a piece of code. A loop inside is not gone into: it is a
// workflow of its own, reported for itself.
func (f *flows) walk(u *unit, n ast.Node) way {
	var here way
	if s := f.at[n]; s != nil && !u.failing(n) {
		here = way{map[*site]int{s: 1}, map[*site]string{s: ""}, 0}
	}
	switch x := n.(type) {
	case nil:
		return way{}
	case *ast.ForStmt:
		return here.then(f.walk(u, x.Init))
	case *ast.RangeStmt:
		return here.then(f.walk(u, x.X))
	case *ast.FuncLit:
		return here // making it is here; running it is not
	case *ast.BlockStmt:
		p := f.sequence(u, x.List)
		return here.then(heavier(p.on, p.off))
	}
	children(n, func(c ast.Node) { here = here.then(f.walk(u, c)) })
	call, ok := n.(*ast.CallExpr)
	if !ok || u.info.Types[call.Fun].IsType() || u.failing(n) {
		return here
	}
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok { // run where it is written
		return here.then(f.walk(u, lit.Body))
	}
	fn, ok := u.calledFunction(call)
	if !ok {
		if id, builtin := ast.Unparen(call.Fun).(*ast.Ident); !builtin || u.info.Uses[id] != types.Universe.Lookup(id.Name) {
			here.unseen++
		}
		return here
	}
	if reports[fn.Name()] {
		return here
	}
	if f.deep[fn.FullName()] {
		here.unseen++
		return here
	}
	inner := f.function(fn.FullName())
	if len(inner.times) > 0 {
		via := map[*site]string{}
		for s := range inner.times {
			via[s] = strings.TrimSuffix(fn.Name()+" → "+inner.via[s], " → ")
		}
		inner.via = via
	}
	return here.then(inner)
}

// paths are the heaviest ways through some statements: the one that goes on to what follows,
// and the one that leaves early. They are kept apart, so what is after a `return` is not added
// to the branch that returned.
type paths struct {
	on, off way
	ends    bool // nothing goes on
}

// sequence follows statements in their order.
func (f *flows) sequence(u *unit, list []ast.Stmt) (p paths) {
	for _, s := range list {
		q := f.run(u, s)
		p.off = heavier(p.off, p.on.then(q.off))
		if q.ends {
			p.ends = true
			return p
		}
		p.on = p.on.then(q.on)
	}
	return p
}

// run follows one statement.
func (f *flows) run(u *unit, s ast.Stmt) paths {
	switch x := s.(type) {
	case nil:
		return paths{}
	case *ast.BlockStmt:
		return f.sequence(u, x.List)
	case *ast.LabeledStmt:
		return f.run(u, x.Stmt)
	case *ast.ReturnStmt:
		return paths{off: f.walk(u, x), ends: true}
	case *ast.BranchStmt:
		// an unlabelled `break` in a clause goes on after the switch
		if x.Tok == token.FALLTHROUGH || x.Tok == token.BREAK && x.Label == nil && u.breaksSwitch(x) {
			return paths{}
		}
		return paths{ends: true}
	case *ast.IfStmt:
		return either(f.walk(u, x.Init).then(f.walk(u, x.Cond)), f.sequence(u, x.Body.List), f.run(u, x.Else))
	case *ast.SwitchStmt:
		return either(f.walk(u, x.Init).then(f.walk(u, x.Tag)), f.clauses(u, x.Body)...)
	case *ast.TypeSwitchStmt:
		return either(f.walk(u, x.Init).then(f.walk(u, x.Assign)), f.clauses(u, x.Body)...)
	case *ast.SelectStmt:
		return either(way{}, f.clauses(u, x.Body)...)
	}
	return paths{on: f.walk(u, s)}
}

// clauses follows each clause of a switch or select, and the way past all of them where there
// is no `default`.
func (f *flows) clauses(u *unit, body *ast.BlockStmt) (out []paths) {
	all := false
	for _, clause := range body.List {
		switch c := clause.(type) {
		case *ast.CaseClause:
			all = all || c.List == nil
			var head way
			for _, e := range c.List {
				head = head.then(f.walk(u, e))
			}
			p := f.sequence(u, c.Body)
			out = append(out, paths{head.then(p.on), head.then(p.off), p.ends})
		case *ast.CommClause:
			all = true // a select waits for one of its clauses
			head := f.walk(u, c.Comm)
			p := f.sequence(u, c.Body)
			out = append(out, paths{head.then(p.on), head.then(p.off), p.ends})
		}
	}
	if !all {
		out = append(out, paths{})
	}
	return out
}

// either is the heaviest of branches, of which one runs, after what comes before all of them.
func either(head way, branches ...paths) paths {
	p := paths{ends: true}
	for _, b := range branches {
		p.off = heavier(p.off, head.then(b.off))
		if !b.ends {
			p.on, p.ends = heavier(p.on, b.on), false
		}
	}
	p.on = head.then(p.on)
	return p
}

// breaksSwitch reports a `break` whose nearest thing to leave is a switch or select.
func (u *unit) breaksSwitch(n ast.Node) bool {
	for p := u.parent[n]; p != nil; p = u.parent[p] {
		switch p.(type) {
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			return true
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			return false
		}
	}
	return false
}

// children visits the nodes directly under one.
func children(n ast.Node, visit func(ast.Node)) {
	ast.Inspect(n, func(c ast.Node) bool {
		if c == n {
			return true
		}
		if c != nil {
			visit(c)
		}
		return false
	})
}

// throughCalls prints, for each loop, what one turn allocates along its heaviest way where
// part of it is in the functions it calls, the most frequent first.
func throughCalls(units []*unit, found map[*unit][]site, often map[place]int64, out io.Writer) {
	f := &flows{bodies: map[string]declared{}, at: map[ast.Node]*site{}, known: map[string]way{}}
	for _, u := range units {
		for i := range found[u] {
			s := &found[u][i]
			s.objects = often[s.told]
			f.at[s.node] = s
		}
		for _, file := range u.files {
			for _, d := range file.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
					if o, ok := u.info.Defs[fn.Name].(*types.Func); ok {
						f.bodies[o.FullName()] = declared{u, fn}
					}
				}
			}
		}
	}
	f.deep = f.recursive()
	type flow struct {
		objects      int64
		count, bytes int
		at           token.Position
		said         string
	}
	var all []flow
	for _, u := range units {
		for _, file := range u.files {
			ast.Inspect(file, func(n ast.Node) bool {
				var body *ast.BlockStmt
				switch l := n.(type) {
				case *ast.ForStmt:
					body = l.Body
				case *ast.RangeStmt:
					body = l.Body
				default:
					return true
				}
				w := f.walk(u, body)
				sites := slices.SortedFunc(maps.Keys(w.times), func(a, b *site) int {
					return cmp.Or(cmp.Compare(b.objects, a.objects), cmp.Compare(a.file, b.file), a.line-b.line)
				})
				var parts []string
				count, bytes, objects, called := 0, 0, int64(0), false
				for _, s := range sites {
					if s.bytes <= 0 || s.bytes > smallObject || s.kind == "closure" || s.kind == "boxed" {
						continue
					}
					count, bytes, objects = count+w.times[s], bytes+w.times[s]*int(s.bytes), objects+s.objects
					through := ""
					if w.via[s] != "" {
						through, called = " via "+w.via[s], true
					}
					if len(parts) < 4 {
						parts = append(parts, fmt.Sprintf("%d× %s %d B at %s:%d%s", w.times[s], s.what, s.bytes, s.file[strings.LastIndexByte(s.file, '/')+1:], s.line, through))
					}
				}
				// one allocation in the loop itself is already said; this is what the calls add
				if count < 2 || !called {
					return true
				}
				at := u.fset.PositionFor(n.Pos(), false)
				unfollowed := ""
				if w.unseen > 0 {
					unfollowed = fmt.Sprintf("; %d calls not followed", w.unseen)
				}
				all = append(all, flow{objects, count, bytes, at, fmt.Sprintf("a turn makes up to %d fixed-size allocations, %d bytes, through calls: %s%s", count, bytes, strings.Join(parts, "; "), unfollowed)})
				return true
			})
		}
	}
	slices.SortFunc(all, func(a, b flow) int {
		return cmp.Or(cmp.Compare(b.objects, a.objects), b.count-a.count, cmp.Compare(a.at.Filename, b.at.Filename), a.at.Line-b.at.Line)
	})
	fmt.Fprintf(out, "%d loops allocate several times a turn through what they call\n", len(all))
	for _, x := range all[:min(len(all), 25)] {
		count := ""
		if often != nil {
			count = fmt.Sprintf("  [%d objects in the run]", x.objects)
		}
		fmt.Fprintf(out, "%s:%d: %s%s\n", x.at.Filename, x.at.Line, x.said, count)
	}
}
