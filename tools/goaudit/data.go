// Data-oriented checks: how memory is laid out against how it is walked. None can be read off
// one node. Three facts about the whole program are worked out first, each until it stops
// changing:
//
//   - which functions run many times: called from a loop, or from one that does, or recursive;
//   - for each function, which fields of each struct parameter it touches, including through
//     the functions it passes that parameter on to;
//   - for each loop over a slice, which fields of its elements are touched on any turn.
//
// From these: which fields are hot and which only take up room, and which walks jump about.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// access is what is done with a struct value: the fields touched, or all of it.
type access struct {
	fields map[int]bool
	whole  bool
}

func (a *access) add(b access) (grew bool) {
	if b.whole && !a.whole {
		a.whole, grew = true, true
	}
	for f := range b.fields {
		if !a.fields[f] {
			if a.fields == nil {
				a.fields = map[int]bool{}
			}
			a.fields[f], grew = true, true
		}
	}
	return grew
}

type program struct {
	u      *unit
	hot    map[fnBody]bool        // declarations and literals that run many times
	params map[*types.Var]*access // by parameter or receiver
}

// structOf is the struct a value is, or points to.
func structOf(t types.Type) *types.Struct {
	if t == nil {
		return nil
	}
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	s, _ := t.Underlying().(*types.Struct)
	return s
}

// declared is the function declaration around n.
func (u *unit) declared(n ast.Node) *types.Func {
	for p := n; p != nil; p = u.parent[p] {
		if f, ok := p.(*ast.FuncDecl); ok {
			o, _ := u.info.Defs[f.Name].(*types.Func)
			return o
		}
	}
	return nil
}

// callee is the program's own function or method a call runs.
func (u *unit) callee(c *ast.CallExpr) *types.Func {
	fun := ast.Unparen(c.Fun)
	switch x := fun.(type) {
	case *ast.IndexExpr:
		fun = x.X
	case *ast.IndexListExpr:
		fun = x.X
	}
	var id *ast.Ident
	switch x := fun.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	default:
		return nil
	}
	if f, ok := u.info.Uses[id].(*types.Func); ok && u.funcs[f.Origin()] != nil {
		return f.Origin()
	}
	return nil
}

// runsOften reports code that runs many times: in a loop, or in a hot function.
func (p *program) runsOften(n ast.Node) bool {
	return p.u.inLoop(n) || p.inHot(n)
}

// inHot reports code inside a function that runs many times.
func (p *program) inHot(n ast.Node) bool {
	f := p.u.function(n)
	return f != nil && p.hot[f]
}

// kept reports that what an expression gives outlives the function: returned, or stored in
// something that does. `except` is one assignment not to count.
func (u *unit) kept(e ast.Expr, except ast.Node) bool {
	return u.follows(e, except, map[types.Object]bool{})
}

// follows is kept, remembering the names already followed: two may be assigned from each other.
func (u *unit) follows(e ast.Expr, except ast.Node, seen map[types.Object]bool) bool {
	switch x := u.parent[e].(type) {
	case *ast.ParenExpr:
		return u.follows(x, except, seen)
	case *ast.SliceExpr:
		return x.X == e && u.follows(x, except, seen)
	case *ast.ReturnStmt, *ast.CompositeLit, *ast.KeyValueExpr, *ast.SendStmt:
		return true
	case *ast.CallExpr:
		if u.named(x, "append") {
			return x.Args[0] != e || u.follows(x, except, seen)
		}
		// an appender hands back what it was given: follow the result
		in, out := u.typeOf(e), u.typeOf(x)
		return x.Fun != e && in != nil && out != nil && types.Identical(in, out) && u.follows(x, except, seen)
	case *ast.AssignStmt:
		i := slices.Index(x.Rhs, e)
		if i < 0 || len(x.Lhs) != len(x.Rhs) || ast.Node(x) == except || text(x.Lhs[i]) == "_" {
			return false
		}
		o := u.object(x.Lhs[i])
		if o == nil || x.Tok != token.DEFINE {
			return true
		}
		return u.followName(o, except, seen)
	}
	return false
}

func (u *unit) keptName(o types.Object, except ast.Node) bool {
	return u.followName(o, except, map[types.Object]bool{})
}

func (u *unit) followName(o types.Object, except ast.Node, seen map[types.Object]bool) bool {
	if seen[o] {
		return false
	}
	seen[o] = true
	return slices.ContainsFunc(u.uses[o], func(id *ast.Ident) bool {
		return u.info.Defs[id] == nil && u.follows(id, except, seen)
	})
}

// cold reports code on the way out when something is wrong: a panic's argument, or a branch
// that ends by leaving.
func (u *unit) cold(n ast.Node) bool {
	for p := n; p != nil; p = u.parent[p] {
		switch x := p.(type) {
		case *ast.CallExpr:
			if u.named(x, "panic") {
				return true
			}
		case *ast.BlockStmt:
			if _, branch := u.parent[x].(*ast.IfStmt); branch && len(x.List) > 0 && u.terminates(x.List[len(x.List)-1]) {
				return true
			}
		case *ast.FuncDecl, *ast.FuncLit:
			return false
		}
	}
	return false
}

// use says what one appearance of a struct value does with it.
func (p *program) use(e ast.Expr) (a access) {
	u := p.u
	parent := u.parent[e]
	switch x := parent.(type) {
	case *ast.ParenExpr:
		return p.use(x)
	case *ast.StarExpr:
		return p.use(x)
	case *ast.SelectorExpr:
		if x.X != e {
			break
		}
		s := u.info.Selections[x]
		if s == nil {
			break
		}
		if s.Kind() == types.FieldVal {
			return access{fields: map[int]bool{s.Index()[0]: true}}
		}
		// a method: whatever it does with its receiver
		if f, ok := s.Obj().(*types.Func); ok && u.funcs[f.Origin()] != nil {
			if known := p.params[f.Origin().Signature().Recv()]; known != nil {
				return *known
			}
			return access{}
		}
	case *ast.CallExpr:
		i := slices.Index(x.Args, e)
		if u.named(x, "len", "cap") {
			return access{}
		}
		if f := u.callee(x); f != nil && i >= 0 {
			params := f.Signature().Params()
			if i < params.Len() && !f.Signature().Variadic() {
				if known := p.params[params.At(i)]; known != nil {
					return *known
				}
				if structOf(params.At(i).Type()) != nil {
					return access{}
				}
			}
		}
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			// `p := &s[i]` is followed through p
			if a, ok := u.parent[x].(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == len(a.Rhs) {
				if o := u.object(a.Lhs[slices.Index(a.Rhs, ast.Expr(x))]); o != nil {
					return p.uses(o, u.function(a))
				}
			}
			return p.use(x)
		}
	case *ast.AssignStmt:
		if slices.Contains(x.Lhs, e) {
			return access{} // written over, not read
		}
		if len(x.Lhs) == len(x.Rhs) {
			to := x.Lhs[slices.Index(x.Rhs, e)]
			if text(to) == "_" {
				return access{}
			}
			if o := u.object(to); o != nil && x.Tok == token.DEFINE {
				return p.uses(o, u.function(x)) // another name for it
			}
		}
	case *ast.RangeStmt:
		return access{}
	}
	return access{whole: true}
}

// uses adds up every appearance of a variable within a node.
func (p *program) uses(o types.Object, within ast.Node) (all access) {
	for _, id := range p.u.uses[o] {
		if within != nil && (id.Pos() < within.Pos() || id.End() > within.End()) || p.u.info.Defs[id] != nil {
			continue
		}
		all.add(p.use(id))
	}
	return all
}

// summarise finds what each function touches of its struct parameters, repeating while the
// answer for one function changes what another is found to do.
func (p *program) accessSummaries() {
	var params []*types.Var
	for f := range p.u.funcs {
		sig := f.Signature()
		all := []*types.Var{}
		if sig.Recv() != nil {
			all = append(all, sig.Recv())
		}
		for v := range sig.Params().Variables() {
			all = append(all, v)
		}
		for _, v := range all {
			if structOf(v.Type()) != nil {
				params = append(params, v)
				p.params[v] = &access{}
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, v := range params {
			if p.params[v].add(p.uses(v, nil)) {
				changed = true
			}
		}
	}
}

// walked is the slice a loop goes through element by element, and the names its elements have.
func (u *unit) walked(loop ast.Node) (slice ast.Expr, index, value types.Object) {
	switch x := loop.(type) {
	case *ast.RangeStmt:
		t := u.typeOf(x.X)
		if t == nil {
			return nil, nil, nil
		}
		if _, ok := t.Underlying().(*types.Slice); !ok {
			return nil, nil, nil
		}
		if x.Key != nil {
			index = u.object(x.Key)
		}
		if x.Value != nil {
			value = u.object(x.Value)
		}
		return x.X, index, value
	case *ast.ForStmt:
		cond, ok := x.Cond.(*ast.BinaryExpr)
		if !ok || cond.Op != token.LSS {
			return nil, nil, nil
		}
		c, ok := cond.Y.(*ast.CallExpr)
		if !ok || !u.named(c, "len") {
			return nil, nil, nil
		}
		// `len` is also asked of strings, arrays and maps, whose elements are not these
		t := u.typeOf(c.Args[0])
		if t == nil {
			return nil, nil, nil
		}
		if _, ok := t.Underlying().(*types.Slice); !ok {
			return nil, nil, nil
		}
		return c.Args[0], u.object(cond.X), nil
	}
	return nil, nil, nil
}

// induction is the variable a loop steps.
func (u *unit) induction(loop ast.Node) types.Object {
	switch x := loop.(type) {
	case *ast.ForStmt:
		switch post := x.Post.(type) {
		case *ast.IncDecStmt:
			return u.object(post.X)
		case *ast.AssignStmt:
			return u.object(post.Lhs[0])
		}
	case *ast.RangeStmt:
		if x.Key != nil {
			if t := u.typeOf(x.X); t != nil {
				if _, isMap := t.Underlying().(*types.Map); !isMap {
					return u.object(x.Key)
				}
			}
		}
	}
	return nil
}

// elements says what a loop touches of the elements of the slice it walks.
func (p *program) elements(loop ast.Node) (elem types.Type, all access, ok bool) {
	u := p.u
	slice, index, value := u.walked(loop)
	if slice == nil {
		return nil, all, false
	}
	elem = u.typeOf(slice).Underlying().(*types.Slice).Elem()
	if structOf(elem) == nil {
		return nil, all, false
	}
	body := loopBody(loop)
	if value != nil {
		all.add(p.uses(value, body))
	}
	of := text(slice)
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IndexExpr:
			if text(x.X) == of && index != nil && u.object(x.Index) == index {
				all.add(p.use(x))
				return false
			}
		}
		return true
	})
	return elem, all, true
}

// bytesOf adds the sizes of some of a struct's fields.
func bytesOf(s *types.Struct, fields map[int]bool) (n int64) {
	for i := range fields {
		if i < s.NumFields() {
			n += size(s.Field(i).Type())
		}
	}
	return n
}

// layout checks the loops over slices of structs, then each struct type as a whole.
func (p *program) layout() {
	u := p.u
	hot := map[*types.Struct]*access{}
	note := func(s *types.Struct, a access) {
		if hot[s] == nil {
			hot[s] = &access{}
		}
		hot[s].add(a)
	}
	for loop := range u.loopSet {
		elem, touched, ok := p.elements(loop)
		if !ok {
			continue
		}
		s := structOf(elem)
		note(s, touched)
		_, pointers := elem.Underlying().(*types.Pointer)
		total := size(s)
		if !touched.whole && len(touched.fields) > 0 && !pointers && s.NumFields() >= 4 && total >= 32 && bytesOf(s, touched.fields)*3 <= total {
			u.mark(loop, "sparse-fields-in-loop")
		}
		if pointers && total > 0 && total <= 32 && p.built(s) {
			u.mark(loop, "slice-of-small-pointers")
		}
	}
	// hot and cold fields of the same struct, over every loop that walks slices of it
	for _, file := range u.files {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok || u.info.Defs[spec.Name] == nil {
				return true
			}
			s := structOf(u.info.Defs[spec.Name].Type())
			if s == nil || hot[s] == nil || hot[s].whole || len(hot[s].fields) == 0 {
				return true
			}
			total := size(s)
			used := bytesOf(s, hot[s].fields)
			if total-used >= 64 && used*2 <= total {
				u.mark(spec, "hot-and-cold-together")
			}
			return true
		})
	}
}

// built reports that this program allocates values of the struct one at a time, and never
// compares pointers to it: a compared pointer says which one, or none, and a value cannot.
func (p *program) built(s *types.Struct) bool {
	for _, file := range p.u.files {
		if contains(file, func(n ast.Node) bool {
			b, ok := n.(*ast.BinaryExpr)
			if !ok || b.Op != token.EQL && b.Op != token.NEQ {
				return false
			}
			t := p.u.typeOf(b.X)
			if t == nil {
				return false
			}
			ptr, ok := t.Underlying().(*types.Pointer)
			return ok && ptr.Elem().Underlying() == s
		}) {
			return false
		}
	}
	for _, file := range p.u.files {
		if contains(file, func(n ast.Node) bool {
			x, ok := n.(*ast.UnaryExpr)
			if !ok || x.Op != token.AND {
				return false
			}
			lit, ok := x.X.(*ast.CompositeLit)
			return ok && structOf(p.u.typeOf(lit)) == s
		}) {
			return true
		}
	}
	return false
}

// outer is the loop around a loop.
func (u *unit) outer(loop ast.Node) ast.Node {
	if loop == nil {
		return nil
	}
	return u.loop(loop)
}

// multiplied reports that a variable appears in a product inside an index, so that stepping it
// jumps a whole row.
func (u *unit) multiplied(e ast.Expr, o types.Object) bool {
	return contains(e, func(n ast.Node) bool {
		b, ok := n.(*ast.BinaryExpr)
		return ok && b.Op == token.MUL && u.mentions(b, o)
	})
}

// walks checks how indexes move as nested loops turn.
func (p *program) walks() {
	u := p.u
	for _, file := range u.files {
		ast.Inspect(file, func(n ast.Node) bool {
			x, ok := n.(*ast.IndexExpr)
			if !ok {
				return true
			}
			t := u.typeOf(x.X)
			if t == nil {
				return true
			}
			if _, isMap := t.Underlying().(*types.Map); isMap {
				return true
			}
			loop := u.loop(x)
			if loop == nil {
				return true
			}
			inner, outer := u.induction(loop), u.induction(u.outer(loop))
			// data[order[i]]: each load is wherever the other array says
			// a byte as index reads a table that fits in the cache
			narrow := false
			if it := u.typeOf(x.Index); it != nil {
				b, ok := it.Underlying().(*types.Basic)
				narrow = ok && b.Kind() == types.Uint8
			}
			if at, ok := x.Index.(*ast.IndexExpr); ok && !narrow && inner != nil && u.object(at.Index) == inner {
				u.mark(x, "indirect-indexing")
			}
			if inner == nil || outer == nil {
				return true
			}
			// m[j][i] with j the fast loop, or a[j*width+i]
			if row, ok := x.X.(*ast.IndexExpr); ok && u.mentions(row.Index, inner) && !u.mentions(x.Index, inner) && u.mentions(x.Index, outer) {
				u.mark(x, "column-order-walk")
			}
			if _, sum := x.Index.(*ast.BinaryExpr); sum && u.multiplied(x.Index, inner) && u.mentions(x.Index, outer) && !u.multiplied(x.Index, outer) {
				u.mark(x, "column-order-walk")
			}
			return true
		})
	}
}

// outside reports a variable declared outside a node.
func outside(o types.Object, n ast.Node) bool {
	return o != nil && (o.Pos() < n.Pos() || o.Pos() > n.End())
}

// goroutines are the literals that run beside their starter.
func (u *unit) goroutines(file *ast.File) (out []*ast.FuncLit) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			if f := goroutine(x); f != nil {
				out = append(out, f)
			}
		case *ast.CallExpr:
			if u.named(x, "sync.WaitGroup.Go") && len(x.Args) == 1 {
				if f, ok := x.Args[0].(*ast.FuncLit); ok {
					out = append(out, f)
				}
			}
		}
		return true
	})
	return out
}

// sharing checks what goroutines write to over and over that others share a cache line with.
func (p *program) sharing() {
	u := p.u
	for _, file := range u.files {
		for _, f := range u.goroutines(file) {
			ast.Inspect(f.Body, func(n ast.Node) bool {
				loop := loopBody(n)
				if loop == nil {
					return true
				}
				ast.Inspect(loop, func(m ast.Node) bool {
					if c, ok := m.(*ast.CallExpr); ok {
						if u.named(c, "atomic.AddInt64", "atomic.AddInt32", "atomic.AddUint64", "atomic.Int64.Add", "atomic.Int32.Add", "atomic.Uint64.Add", "sync.Mutex.Lock") {
							var shared types.Object
							if recv, _ := methodOn(c); recv != nil && u.named(c, "atomic.Int64.", "atomic.Int32.", "atomic.Uint64.", "sync.Mutex.") {
								shared = u.root(recv)
							} else if x, ok := c.Args[0].(*ast.UnaryExpr); ok {
								shared = u.root(x.X)
							}
							if outside(shared, f) {
								u.mark(c, "contended-in-goroutines")
							}
						}
						return true
					}
					for _, l := range written(m) {
						i, ok := l.(*ast.IndexExpr)
						if !ok || !outside(u.root(i.X), f) || !u.invariant(i.Index, n) {
							continue
						}
						if t := u.typeOf(i.X); t != nil {
							if _, slice := t.Underlying().(*types.Slice); slice {
								u.mark(m, "false-sharing")
							}
						}
					}
					return true
				})
				return true
			})
		}
	}
}

// systemCall reports calls that reach the operating system each time.
func (u *unit) systemCall(c *ast.CallExpr) bool {
	recv, method := methodOn(c)
	if recv != nil && slices.Contains([]string{"Write", "WriteString", "Read", "ReadAt", "WriteAt"}, method) {
		if t := typeName(u.typeOf(recv)); t == "os.File" || t == "net.Conn" || t == "net.TCPConn" {
			return true
		}
	}
	if u.named(c, "fmt.Println", "fmt.Printf", "fmt.Print") {
		return true
	}
	if u.named(c, "fmt.Fprint", "fmt.Fprintf", "fmt.Fprintln") && len(c.Args) > 0 {
		t := typeName(u.typeOf(c.Args[0]))
		return (t == "os.File" || t == "net.Conn") && text(c.Args[0]) != "os.Stderr"
	}
	return false
}

// constantArm reports a case that only gives back a constant.
func (u *unit) constantArm(c *ast.CaseClause) bool {
	if len(c.Body) != 1 || slices.ContainsFunc(c.List, func(e ast.Expr) bool { return u.value(e) == nil }) {
		return false
	}
	switch s := c.Body[0].(type) {
	case *ast.ReturnStmt:
		return len(s.Results) == 1 && u.value(s.Results[0]) != nil
	case *ast.AssignStmt:
		return s.Tok == token.ASSIGN && len(s.Rhs) == 1 && u.value(s.Rhs[0]) != nil
	}
	return false
}

// shapes checks single constructs, knowing which code runs often.
func (p *program) shapes() {
	u := p.u
	for _, file := range u.files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ForStmt:
				p.chase(x)
				p.window(x)
				p.loopShape(x, x.Body)
			case *ast.RangeStmt:
				p.loopShape(x, x.Body)
			case *ast.CallExpr:
				p.hotCall(x)
			case *ast.IndexExpr:
				t := u.typeOf(x.X)
				if t == nil || !p.runsOften(x) {
					return true
				}
				if _, isMap := t.Underlying().(*types.Map); !isMap {
					return true
				}
				built, _ := x.Index.(*ast.BinaryExpr)
				call, _ := x.Index.(*ast.CallExpr)
				if built != nil && built.Op == token.ADD && u.is(built, types.IsString) && u.value(built) == nil || call != nil && u.named(call, "fmt.Sprintf", "fmt.Sprint") {
					u.mark(x, "map-key-built")
				}
			case *ast.SwitchStmt:
				arms := x.Body.List
				if x.Tag != nil && p.runsOften(x) && len(arms) >= 4 && !slices.ContainsFunc(arms, func(s ast.Stmt) bool {
					c := s.(*ast.CaseClause)
					return !u.constantArm(c)
				}) {
					u.mark(x, "switch-is-a-table")
				}
			case *ast.CompositeLit:
				if t := u.typeOf(x); t != nil && p.runsOften(x) && len(x.Elts) > 0 && len(x.Elts) <= 8 {
					if _, isMap := t.Underlying().(*types.Map); isMap && !slices.ContainsFunc(x.Elts, func(e ast.Expr) bool {
						kv := e.(*ast.KeyValueExpr)
						return u.value(kv.Key) == nil || u.value(kv.Value) == nil
					}) {
						u.mark(x, "small-constant-map")
					}
				}
			case *ast.StructType:
				p.atomics(x)
			}
			return true
		})
	}
}

// chase finds `p = p.next`: each load waits for the one before it.
func (p *program) chase(f *ast.ForStmt) {
	u := p.u
	follows := func(s ast.Node) bool {
		a, ok := s.(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return false
		}
		sel, ok := a.Rhs[0].(*ast.SelectorExpr)
		o := u.object(a.Lhs[0])
		if !ok || o == nil || u.object(sel.X) != o {
			return false
		}
		_, pointer := o.Type().Underlying().(*types.Pointer)
		return pointer
	}
	if f.Post != nil && follows(f.Post) || contains(f.Body, follows) {
		u.mark(f, "pointer-chasing")
	}
}

// window finds an inner loop that adds up `k` neighbours again for every position.
func (p *program) window(f *ast.ForStmt) {
	u := p.u
	i := u.induction(u.outer(f))
	init, ok := f.Init.(*ast.AssignStmt)
	cond, ok2 := f.Cond.(*ast.BinaryExpr)
	if i == nil || !ok || !ok2 || !u.mentions(init.Rhs[0], i) || !u.mentions(cond.Y, i) {
		return
	}
	j := u.object(init.Lhs[0])
	for _, s := range f.Body.List {
		a, ok := s.(*ast.AssignStmt)
		if ok && (a.Tok == token.ADD_ASSIGN) && u.is(a.Lhs[0], types.IsNumeric) && contains(a.Rhs[0], func(n ast.Node) bool {
			x, ok := n.(*ast.IndexExpr)
			return ok && u.object(x.Index) == j
		}) && !u.mentions(a.Rhs[0], i) {
			u.mark(f, "window-recomputed")
		}
	}
}

// allocates reports `&T{...}` and `new(T)`.
func (u *unit) allocates(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.UnaryExpr:
		_, literal := x.X.(*ast.CompositeLit)
		return x.Op == token.AND && literal
	case *ast.CallExpr:
		return u.named(x, "new")
	}
	return false
}

// loopShape checks what a loop's body as a whole does.
func (p *program) loopShape(loop ast.Node, body *ast.BlockStmt) {
	u := p.u
	slice, index, value := u.walked(loop)
	element := func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			return value != nil && u.object(x) == value
		case *ast.IndexExpr:
			return slice != nil && text(x.X) == text(slice) && u.object(x.Index) == index
		}
		return false
	}
	// `if data dependent { sum += ... }` and nothing else
	// neither a call nor a guard against nil can be turned into arithmetic
	calls := func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "nil" {
			return true
		}
		_, call := n.(*ast.CallExpr)
		return call
	}
	if s, ok := only(body).(*ast.IfStmt); ok && s.Else == nil && slice != nil && contains(s.Cond, element) && !contains(s.Cond, calls) {
		switch a := only(s.Body).(type) {
		case *ast.IncDecStmt:
			u.mark(s, "branch-on-data")
		case *ast.AssignStmt:
			if a.Tok == token.ADD_ASSIGN && u.is(a.Lhs[0], types.IsNumeric) {
				u.mark(s, "branch-on-data")
			}
		}
	}
	queue := map[types.Object]int{}
	fresh := map[types.Object]*ast.CallExpr{}
	ast.Inspect(body, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		o := u.object(a.Lhs[0])
		switch r := a.Rhs[0].(type) {
		case *ast.CallExpr:
			if u.named(r, "make") && a.Tok == token.DEFINE && o != nil {
				fresh[o] = r
			}
			if u.named(r, "append") && len(r.Args) >= 2 {
				if o != nil && u.object(r.Args[0]) == o && outside(o, loop) {
					queue[o] |= 1
				}
				// append(s, &T{...}) each turn
				for _, item := range r.Args[1:] {
					if u.allocates(item) {
						u.mark(a, "allocation-per-element")
					}
				}
			}
		case *ast.SliceExpr:
			if o != nil && u.object(r.X) == o && r.Low != nil && r.High == nil && outside(o, loop) {
				queue[o] |= 2
			}
		case *ast.Ident:
			// outer = next, where next was made this turn
			if made := fresh[u.object(r)]; made != nil && a.Tok == token.ASSIGN && outside(o, loop) && !u.keptName(u.object(r), a) {
				u.mark(made, "buffer-per-turn")
			}
		}
		return true
	})
	for _, how := range queue {
		if how == 3 {
			u.mark(loop, "queue-without-ring")
		}
	}
	// comparing a string field of the element against constants, turn after turn
	ast.Inspect(body, func(n ast.Node) bool {
		b, ok := n.(*ast.BinaryExpr)
		if !ok || b.Op != token.EQL && b.Op != token.NEQ || u.value(b.Y) == nil || !u.is(b.X, types.IsString) || slice == nil {
			return true
		}
		if s, ok := b.X.(*ast.SelectorExpr); ok && element(s.X) && u.value(b.Y).String() != `""` {
			u.mark(b, "string-as-tag")
		}
		return true
	})
}

// hotCall checks calls whose cost matters only because they run often.
func (p *program) hotCall(c *ast.CallExpr) {
	u := p.u
	if u.inLoop(c) {
		if u.systemCall(c) {
			u.mark(c, "system-call-per-item")
		}
		if u.named(c, "sql.DB.Query", "sql.DB.QueryRow", "sql.DB.Exec", "sql.DB.QueryContext", "sql.DB.QueryRowContext", "sql.DB.ExecContext", "sql.Tx.Query", "sql.Tx.QueryRow", "sql.Tx.Exec", "sql.Stmt.Exec", "sql.Stmt.Query") {
			u.mark(c, "query-per-item")
		}
		if u.named(c, "time.Now", "time.Since") {
			u.mark(c, "clock-in-loop")
		}
		if recv, _ := methodOn(c); recv != nil {
			if t := u.typeOf(recv); t != nil && types.IsInterface(t) && !errorType(t) && typeName(t) != "context.Context" {
				if s := u.info.Selections[c.Fun.(*ast.SelectorExpr)]; s != nil && s.Kind() == types.MethodVal {
					u.mark(c, "dynamic-call-in-loop")
				}
			}
		}
		return
	}
	if !p.inHot(c) || u.cold(c) {
		return
	}
	// outside any loop of its own, but in a function that loops call
	if u.named(c, "make", "new") && !u.kept(c, nil) {
		u.mark(c, "allocation-in-hot-function")
	}
	if u.named(c, "fmt.Sprintf", "fmt.Sprint", "reflect.ValueOf", "reflect.TypeOf", "regexp.MustCompile", "regexp.Compile") {
		u.mark(c, "slow-call-in-hot-function")
	}
}

// atomics finds counters that will share a cache line.
func (p *program) atomics(s *ast.StructType) {
	u := p.u
	last := false
	for _, f := range s.Fields.List {
		is := strings.HasPrefix(typeName(u.typeOf(f.Type)), "atomic.")
		if is && (last || len(f.Names) > 1) {
			u.mark(s, "atomics-side-by-side")
		}
		last = is
	}
}

// sets finds sets of numbers and flags kept in a shape larger than needed.
func (p *program) sets() {
	u := p.u
	for _, file := range u.files {
		ast.Inspect(file, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok || !u.named(c, "make") {
				return true
			}
			switch t := u.typeOf(c); shape := t.Underlying().(type) {
			case *types.Map:
				key, ok := shape.Key().Underlying().(*types.Basic)
				flag, isFlag := shape.Elem().Underlying().(*types.Basic)
				empty, isEmpty := shape.Elem().Underlying().(*types.Struct)
				if ok && key.Info()&types.IsInteger != 0 && (isFlag && flag.Kind() == types.Bool || isEmpty && empty.NumFields() == 0) {
					u.mark(c, "number-set-as-map")
				}
			case *types.Slice:
				if b, ok := shape.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Bool && len(c.Args) > 1 {
					if v := u.value(c.Args[1]); v != nil {
						if count := v.String(); len(count) >= 5 || len(count) == 4 && count >= "4096" {
							u.mark(c, "large-flag-slice")
						}
					}
				}
			}
			return true
		})
	}
}

// dataPasses runs them all, before any check is asked.
func (u *unit) dataPasses() {
	p := &program{u: u, hot: u.hotBodies(u.follow()), params: map[*types.Var]*access{}}
	p.accessSummaries()
	p.layout()
	p.walks()
	p.sharing()
	p.shapes()
	p.sets()
}

func init() {
	for _, c := range [][2]string{
		{"sparse-fields-in-loop", "the loop touches a third of each struct or less: keep those fields in arrays of their own"},
		{"hot-and-cold-together", "loops use a few fields; the rest of the struct travels with them: split hot from cold"},
		{"slice-of-small-pointers", "a slice of pointers to small structs: a slice of values has no jumps and no objects"},
		{"allocation-per-element", "one heap object per element appended: allocate them in one block"},
		{"pointer-chasing", "walking a linked structure: each load waits for the last"},
		{"column-order-walk", "the inner loop steps a whole row each turn: swap the loops"},
		{"indirect-indexing", "data[order[i]] loads from wherever order says: sort by it or reorder the data"},
		{"number-set-as-map", "a set of integers in a map: a slice or bit set if the numbers are dense"},
		{"large-flag-slice", "thousands of booleans a byte each: a bit set is eight times smaller"},
		{"switch-is-a-table", "a hot switch from constants to constants: index a table"},
		{"small-constant-map", "a small fixed map built on a hot path: a switch or an array"},
		{"branch-on-data", "a branch on the data decides an addition: branch-free code avoids mispredictions"},
		{"contended-in-goroutines", "every goroutine updates one shared counter or lock in its loop: keep a local, add once"},
		{"false-sharing", "goroutines write neighbouring slots over and over: use a local, store once"},
		{"atomics-side-by-side", "adjacent atomic fields share a cache line: pad them apart if written by different cores"},
		{"system-call-per-item", "a system call for each item: buffer them"},
		{"query-per-item", "a database round trip for each item: ask once for all"},
		{"dynamic-call-in-loop", "a call through an interface each turn cannot be inlined"},
		{"buffer-per-turn", "a new buffer each turn replaces the last: keep two and swap them"},
		{"window-recomputed", "neighbours added up again at every position: add what enters, subtract what leaves"},
		{"queue-without-ring", "a queue by append and reslice keeps reallocating: a ring buffer"},
		{"map-key-built", "a string built to look something up: use a struct as the key"},
		{"string-as-tag", "a string compared every turn to tell kinds apart: a small integer"},
		{"clock-in-loop", "reading the clock each turn: time the batch"},
		{"allocation-in-hot-function", "a function that loops call allocates: pass in a buffer"},
		{"slow-call-in-hot-function", "formatting, reflection or compiling in a function that loops call"},
	} {
		pathCheck("data", c[0], c[1])
	}
}
