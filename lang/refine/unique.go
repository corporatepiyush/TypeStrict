// Updating in place what only one holder can see.
//
// The program's lists are immutable: `x.Set(i, v)` copies. Where this pass can prove that
// nobody will ever read `x` again and that nothing else holds its storage, the copy is not
// observable, and `Set` becomes `SetOwned`. Anything it cannot prove stays a copy, so a gap
// here costs speed and never meaning.
//
// It works on whole paths: a list variable `x`, or a list field `s.f` of a struct variable.
//   - liveness says whether a path is read again after a point;
//   - a use that keeps the value (storing, returning, passing to a function that keeps it)
//     while the path is still live makes it shared, for good;
//   - a path is owned if every value that reaches it is new, or was owned and let go of.
//
// Function parameters are owned if every call in the program passes such a value, which the
// pass can know because it sees the whole program.
package refine

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"slices"
	"strings"
)

// ownPath names a list or dictionary that may be owned: a variable, or one field of it.
type ownPath struct {
	v     types.Object
	field string // "" for a list itself
}

// useKind says what a use does with a value: only reads it, keeps it, or updates it.
type useKind int

const (
	borrowed useKind = iota // read, nothing kept
	kept                    // the value goes somewhere that holds on to it
	updated                 // the receiver of a persistent update
)

// use is one appearance of an owned value, which decides whether an update may write in place.
type use struct {
	path  ownPath
	kind  useKind
	call  *ast.CallExpr // for an update
	in    string        // the function it is in
	fn    *ownFunc
	after bool // read again afterwards, on some path
}

// usePlace ties a use to its spot in the code, so liveness can be asked there.
type usePlace struct {
	node ast.Node
	path ownPath
}

// where names a function in REFINE_EXPLAIN messages about why a copy remains.
func (f *ownFunc) where() string {
	if f.name != nil {
		return "`" + f.name.Name() + "`"
	}
	return "a function literal"
}

// ownFunc is a declared function or a function literal.
type ownFunc struct {
	name    types.Object // nil for a literal
	params  []types.Object
	body    *ast.BlockStmt
	literal *ast.FuncLit
	around  *ast.FuncLit // for a literal run on the spot: the function it is part of, if that is a literal
}

// assignment records where a value came from, so ownership can be followed back through it.
type assignment struct {
	to   ownPath
	from ast.Expr
	// for a struct source or a call: which field of it
	field string
}

// ownership is the whole-program analysis proving which updates nobody else can observe.
type ownership struct {
	r       *refiner
	funcs   []*ownFunc
	byName  map[types.Object]*ownFunc
	structs map[*types.Struct][]string // struct types and their list fields

	uses    []*use
	useAt   map[usePlace]*use
	defs    []assignment
	returns map[*ownFunc][]ast.Expr
	calls   []*ast.CallExpr
	inside  map[*ast.CallExpr]*ownFunc

	shared     map[ownPath]bool             // false until something says otherwise
	stale      map[*ownFunc]map[string]bool // results that are not new
	mutates    map[types.Object]bool        // parameters some update or keeper is applied to
	retains    map[types.Object]bool
	readsField map[ownPath]bool      // parameter fields actually read/used inside their callee
	asValue    map[types.Object]bool // functions passed around: their callers are unknown
	giveUp     bool                  // the code has a shape this pass does not follow
	why        map[ownPath]string    // what first made a path shared, for `REFINE_EXPLAIN=1`
	whyStale   map[*ownFunc]map[string]string
	calling    *callGraph
	// arguments that may be handed over as a copy, and whether the caller still wants them
	boundary map[argument]bool
	// steps of folds written in place: the total they are given is the start, then what they
	// gave back last, and nobody else's
	folds map[*ast.FuncLit]ast.Expr
	// functions written where they are passed to an operation that runs them and lets go
	lent map[*ast.FuncLit]bool
	// function-typed parameters of top-level wrappers that run/forward their callback
	// without letting it escape and before mutating any caller-visible state
	lends map[types.Object]bool
	// literals called where they are written, which is what a conditional expression becomes
	inline map[*ast.FuncLit]*ownFunc
}

// immediate is the literal a call runs on the spot, with no arguments.
func immediate(call *ast.CallExpr) *ast.FuncLit {
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok && len(call.Args) == 0 && len(lit.Type.Params.List) == 0 {
		return lit
	}
	return nil
}

// methods that give a new list and keep nothing of the receiver
var readsOnly = map[string]bool{"Len": true, "Get": true, "GetOr": true, "At": true, "Head": true, "Last": true, "Find": true,
	"All": true, "Any": true, "Count": true, "Fold": true, "Map": true, "Filter": true, "FlatMap": true,
	"SortBy": true, "Reverse": true, "Max": true, "Min": true, "Reduce": true, "Enumerate": true,
	"Chunk": true, "Unique": true, "Partition": true, "GroupBy": true, "Clone": true, "Contains": true,
	"Size": true, "Keys": true, "KeysBetween": true, "FirstKey": true, "LastKey": true, "FloorKey": true, "CeilingKey": true}

// operations that run the function they are given before they return, and do not keep it
var runs = map[string]bool{"Fold": true, "Map": true, "Filter": true, "FlatMap": true, "Find": true,
	"All": true, "Any": true, "Count": true, "Update": true}

// persistent updates that always return storage of their own
var copies = map[string]bool{"ReversePrefix": true, "RotateLeftPrefix": true, "Set": true, "Swap": true, "Update": true, "InsertAt": true, "RemoveAt": true, "Remove": true, "Reverse": true, "SortBy": true, "SortedNumbers": true}

// methods of the library's other types that always give a list of its own
var builds = map[string]bool{"ToList": true, "Keys": true, "KeysBetween": true}

// rtBorrowsArgs lists `lang/rt` functions that only read their arguments and never retain
// any backing slice/tree pointer after returning. Treating their arguments as `borrowed`
// instead of `kept` unlocks in-place ownership across Idris `Vec.check(i)` (`rt.CheckIndex`),
// structural equality/formatting (`rt.Equal`, `rt.Show`), joins, and numeric compute kernels.
var rtBorrowsArgs = map[string]bool{
	"CheckIndex":   true,
	"Equal":        true,
	"Show":         true,
	"Join":         true,
	"SumInts":      true,
	"SumFloats":    true,
	"Minimum":      true,
	"Maximum":      true,
	"DotProduct":   true,
	"L2Norm":       true,
	"PrefixSums":   true,
	"Mean":         true,
	"Variance":     true,
	"Histogram":    true,
	"PackBytes":    true,
	"SearchSorted": true,
	"SortInts":     true,
	"SortFloats":   true,
	"SameLength":   true,
}

// inPlaceMutates are void accumulator methods emitted by Stage 2's `accumulators` /
// `preallocate` passes (`Push`, `PushAll`, `Reserve`, `Put`). They mutate the receiver's
// private storage without creating any external alias, so subsequent loop iterations or
// a trailing `return acc` do NOT mark a freshly-cloned accumulator shared.
var inPlaceMutates = map[string]bool{"Push": true, "PushAll": true, "Reserve": true, "Put": true}

// methods whose result may share or mutate the receiver's storage in place
// (includes `*Owned` methods so a second `inPlace` pass after `firstCopy` still sees
// already-rewritten mutations as mutating/keeping their receiver!).
var shares = map[string]bool{
	"Append": true, "DropLast": true, "Take": true, "Drop": true,
	"AppendOwned": true, "ConcatOwned": true, "SetOwned": true, "SwapOwned": true, "UpdateOwned": true,
	"InsertAtOwned": true, "RemoveAtOwned": true, "DropLastOwned": true, "TakeOwned": true, "RemoveOwned": true,
	"ReverseOwned": true, "ReversePrefixOwned": true, "RotateLeftPrefixOwned": true, "SortByOwned": true, "SortedOwned": true,
	"ChangeOwned": true,
}

// isList reports a collection this pass can update in place: a list or a dictionary.
func isList(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "lang/rt" && (named.Obj().Name() == "List" || named.Obj().Name() == "Dict")
}

// record is the struct a type of the program's own stands for, or a single-payload
// wrapper `rt.Result[T]` / `rt.Option[T]` whose `.Value` field may carry an owned
// list, dictionary, or record containing lists/dictionaries.
func record(t types.Type) *types.Struct {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return nil
	}
	pkg := named.Obj().Pkg()
	if pkg.Name() == "main" || (pkg.Path() == "lang/rt" && (named.Obj().Name() == "Result" || named.Obj().Name() == "Option")) {
		s, _ := named.Underlying().(*types.Struct)
		return s
	}
	return nil
}

// isResultOrOption reports whether t is `lang/rt.Result[...]` or `lang/rt.Option[...]`.
func isResultOrOption(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "lang/rt" &&
		(named.Obj().Name() == "Result" || named.Obj().Name() == "Option")
}

// join appends one field path to another.
func join(prefix, rest string) string {
	if prefix == "" || rest == "" {
		return prefix + rest
	}
	return prefix + "." + rest
}

// fields lists the paths a value of type t has: itself if a list, and if a record (or
// Result/Option wrapper), the lists in it at any depth, as `queue.ring` or `Value.Out`.
// A record cannot contain itself but through a list.
func (o *ownership) fields(t types.Type) []string {
	if isList(t) {
		return []string{""}
	}
	s := record(t)
	if s == nil {
		return nil
	}
	// asked for every variable-like expression in every round, so worked out once
	if known, ok := o.structs[s]; ok {
		return known
	}
	onlyValue := isResultOrOption(t)
	var out []string
	for field := range s.Fields() {
		if onlyValue && field.Name() != "Value" {
			continue
		}
		for _, rest := range o.fields(field.Type()) {
			out = append(out, join(field.Name(), rest))
		}
	}
	o.structs[s] = slices.Clip(out)
	return o.structs[s]
}

// local is the variable inside this function that an expression names, or nil.
func (o *ownership) local(e ast.Expr) types.Object {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	obj := o.r.object(id)
	v, ok := obj.(*types.Var)
	if !ok || v.IsField() || v.Parent() == nil || v.Parent().Parent() == types.Universe {
		return nil // not a variable of a function
	}
	return v
}

// chain reads an expression as a variable and the record fields selected from it.
func (o *ownership) chain(e ast.Expr) (types.Object, string, bool) {
	e = ast.Unparen(e)
	if v := o.local(e); v != nil {
		return v, "", true
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return nil, "", false
	}
	v, prefix, ok := o.chain(sel.X)
	if !ok {
		return nil, "", false
	}
	if t, ok := o.r.info.Types[sel.X]; ok {
		if s := record(t.Type); s != nil {
			for field := range s.Fields() {
				if field.Name() == sel.Sel.Name {
					return v, join(prefix, sel.Sel.Name), true
				}
			}
		}
	}
	return nil, "", false
}

// pathsOf gives the paths an expression names directly: `x`, `s.f`, `s.f.g`.
func (o *ownership) pathsOf(e ast.Expr) []ownPath {
	v, prefix, ok := o.chain(e)
	if !ok {
		return nil
	}
	var out []ownPath
	for _, f := range o.fields(v.Type()) {
		if prefix == "" || f == prefix || strings.HasPrefix(f, prefix+".") {
			out = append(out, ownPath{v, f})
		}
	}
	return out
}

// callee is the program function a call names, if it is one.
func (o *ownership) callee(call *ast.CallExpr) *ownFunc {
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = index.X
	}
	if index, ok := fun.(*ast.IndexListExpr); ok {
		fun = index.X
	}
	if id, ok := fun.(*ast.Ident); ok {
		return o.byName[o.r.info.Uses[id]]
	}
	return nil
}

// listMethod reports a call of a method on a list.
func (o *ownership) listMethod(call *ast.CallExpr) (ast.Expr, string, bool) {
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok { // a method with type arguments
		fun = index.X
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return nil, "", false
	}
	if t, ok := o.r.info.Types[sel.X]; ok && isList(t.Type) {
		return sel.X, sel.Sel.Name, true
	}
	// `rt.SortedNumbers(xs)` is `sorted()` written as a function: its argument is the list copied
	if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "rt" && sel.Sel.Name == "SortedNumbers" && len(call.Args) == 1 {
		return call.Args[0], sel.Sel.Name, true
	}
	return nil, "", false
}

// ---- liveness, walking backwards through a body in the order it is evaluated ----

// liveSet holds the values still to be read later; updating one of those in place would be visible.
type liveSet map[ownPath]bool

// clone copies the set before two branches are followed separately.
func (s liveSet) clone() liveSet {
	out := liveSet{}
	for k := range s {
		out[k] = true
	}
	return out
}

// add merges another branch's live values, reporting growth so loops can iterate until stable.
func (s liveSet) add(other liveSet) (grew bool) {
	for k := range other {
		if !s[k] {
			s[k], grew = true, true
		}
	}
	return grew
}

// flow walks a function backwards, tracking what is still needed after each statement.
type flow struct {
	o                   *ownership
	in                  *ownFunc
	onBreak, onContinue liveSet
	label               string                 // of the loop about to be walked
	labels              map[string]*[2]liveSet // where `break L` and `continue L` lead
	exit                liveSet                // inside a literal that is run on the spot: what is live after it
}

// read records a use and makes the path live before it.
func (f *flow) read(node ast.Node, p ownPath, kind useKind, call *ast.CallExpr, live liveSet, makesLive bool) {
	at := usePlace{node, p}
	u := f.o.useAt[at]
	if u == nil {
		u = &use{path: p, call: call, in: f.in.where(), fn: f.in}
		f.o.uses = append(f.o.uses, u)
		f.o.useAt[at] = u
	}
	u.kind = max(u.kind, kind)
	u.after = u.after || live[p]
	if makesLive {
		live[p] = true
	}
}

// eval handles an expression whose value is used in the given way. live holds what is read
// after it; on return it holds what is read from its start on.
func (f *flow) eval(e ast.Expr, kind useKind, live liveSet) {
	if e == nil {
		return
	}
	o := f.o
	if paths := o.pathsOf(e); paths != nil {
		for _, p := range paths {
			f.read(e, p, kind, nil, live, true)
		}
		return
	}
	switch x := e.(type) {
	case *ast.ParenExpr:
		f.eval(x.X, kind, live)
	case *ast.SelectorExpr:
		// Reading one field of a record does not read the record's other lists.
		if _, _, ok := o.chain(x.X); ok && !isList(o.r.info.TypeOf(x.X)) {
			if t, ok := o.r.info.Types[x]; ok {
				if _, isFunc := t.Type.Underlying().(*types.Signature); !isFunc {
					return
				}
			}
		}
		inner := borrowed
		if t, ok := o.r.info.Types[x.X]; ok && isList(t.Type) && x.Sel.Name == "Items" {
			inner = kind // the items are read, or held, as whatever asks for them does
		} else if ok && isList(t.Type) {
			inner = kept // a method taken as a value
		} else if t, ok := o.r.info.Types[x]; ok {
			if _, isFunc := t.Type.Underlying().(*types.Signature); isFunc {
				inner = kept
			}
		}
		f.eval(x.X, inner, live)
	case *ast.BinaryExpr:
		f.eval(x.Y, borrowed, live)
		f.eval(x.X, borrowed, live)
	case *ast.UnaryExpr:
		if x.Op == token.AND { // whoever has the address can change what the variable holds
			for _, p := range o.pathsOf(x.X) {
				o.shared[p] = true
			}
		}
		f.eval(x.X, kept, live)
	case *ast.StarExpr:
		f.eval(x.X, borrowed, live)
	case *ast.IndexExpr:
		f.eval(x.Index, borrowed, live)
		of := kept
		if sel, ok := x.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" && isList(o.r.info.TypeOf(sel.X)) {
			of = borrowed // one item is copied out
		}
		f.eval(x.X, of, live)
	case *ast.IndexListExpr: // R7: generic instantiations with multiple type args
		for _, idx := range slices.Backward(x.Indices) {
			f.eval(idx, borrowed, live)
		}
		f.eval(x.X, kept, live)
	case *ast.SliceExpr: // R7: evaluate Low/High/Max bounds expressions
		f.eval(x.Max, borrowed, live)
		f.eval(x.High, borrowed, live)
		f.eval(x.Low, borrowed, live)
		f.eval(x.X, kept, live)
	case *ast.TypeAssertExpr:
		f.eval(x.X, kept, live)
	case *ast.KeyValueExpr: // R7: evaluate Key as well as Value (e.g. map literals)
		f.eval(x.Value, kind, live)
		f.eval(x.Key, kept, live)
	case *ast.CompositeLit:
		f.operands(len(x.Elts), func(i int) ast.Expr { return x.Elts[i] }, func(i int) { f.eval(x.Elts[i], kept, live) })
	case *ast.FuncLit:
		// What a function refers to from outside it, it keeps for as long as it lives: unless
		// it is only lent to an operation, and then what it does inside decides.
		ast.Inspect(x.Body, func(n ast.Node) bool {
			if expr, ok := n.(ast.Expr); ok {
				for _, p := range o.pathsOf(expr) {
					if p.v.Pos() < x.Pos() || p.v.Pos() > x.End() {
						if o.lent[x] {
							f.read(x, p, borrowed, nil, live, true)
						} else {
							f.read(x, p, kept, nil, live, true) // so a parameter so captured is kept
							o.shared[p] = true
						}
					}
				}
				if _, _, ok := o.chain(expr); ok {
					return false
				}
			}
			return true
		})
	case *ast.CallExpr:
		if lit := immediate(x); lit != nil {
			f.runNow(lit, live)
			return
		}
		if id, ok := x.Fun.(*ast.Ident); ok && (id.Name == "len" || id.Name == "cap") && len(x.Args) == 1 {
			if _, builtin := o.r.info.Uses[id].(*types.Builtin); builtin {
				f.eval(x.Args[0], borrowed, live) // only how long it is
				return
			}
		}
		f.call(x, live)
	}
}

// runNow walks a literal as part of the code around it: it runs exactly once, right here, so
// what it reads is read now and nothing is captured. `return` leads to what follows.
func (f *flow) runNow(lit *ast.FuncLit, live liveSet) {
	saved := *f
	f.in = f.o.inline[lit]
	f.in.around = saved.in.around
	if f.in.around == nil {
		f.in.around = saved.in.literal
	}
	f.exit = live.clone()
	f.onBreak, f.onContinue = liveSet{}, liveSet{}
	f.stmts(lit.Body.List, live)
	*f = saved
}

// call records what a call keeps, changes or returns of the values passed to it.
func (f *flow) call(x *ast.CallExpr, live liveSet) {
	o := f.o
	o.calls = append(o.calls, x)
	o.inside[x] = f.in
	if recv, name, ok := o.listMethod(x); ok {
		paths := o.pathsOf(recv)
		// Special handling for `firstCopy` local copy-on-write variable `cur__<param>`:
		// when `cur__p := p` is guarded by `if !mine__p { cur__p = cur__p.Clone(); mine__p = true }`
		// and `cur__p` never escapes `f.in`, mutating `cur__p` never affects `p`!
		if recvId, ok := ast.Unparen(recv).(*ast.Ident); ok && strings.HasPrefix(recvId.Name, "cur__") && strings.HasSuffix(name, "Owned") {
			// Still treat cur__p as updated inside its own function, but `p` was only read at `cur__p := p`
			// when `handOn` sees `cur__p` was guarded — handled in `handOn` below.
		}
		// The method runs after its arguments, so it comes last: first, walking backwards.
		switch {
		case (copies[name] || inPlaceMutates[name]) && paths != nil:
			call := x
			if inPlaceMutates[name] {
				call = nil
			}
			for _, p := range paths {
				f.read(x, p, updated, call, live, true)
			}
		case shares[name] && paths != nil:
			for _, p := range paths {
				call := x
				if ownedForm[name] == "" {
					call = nil
				}
				f.read(x, p, kept, call, live, true)
			}
		case name == "Concat" && paths != nil:
			// Concat may become ConcatOwned when the receiver is unshared and dead;
			// like shares, the receiver is kept (never merely borrowed) across the call.
			for _, p := range paths {
				f.read(x, p, kept, x, live, true)
			}
		case (name == "Len" || name == "Size") && paths != nil:
			// the length is in the value itself: no later update can change what this reads
		}
		// A receiver that will be read is held while the arguments are evaluated.
		if !copies[name] && !inPlaceMutates[name] && !shares[name] && name != "Concat" && name != "Len" && name != "Size" {
			for _, p := range paths {
				live[p] = true
			}
		}
		if name != "SortedNumbers" { // its one argument is the receiver, seen to below
			for _, v := range slices.Backward(x.Args) {
				f.eval(v, kept, live)
			}
		}
		switch {
		case paths != nil && (copies[name] || inPlaceMutates[name] || shares[name] || name == "Concat" || name == "Len" || name == "Size"):
		case paths != nil && readsOnly[name]:
			f.eval(recv, borrowed, live)
		case paths != nil:
			f.eval(recv, kept, live)
		case readsOnly[name] || name == "Len":
			f.eval(recv, borrowed, live)
		default:
			f.eval(recv, kept, live)
		}
		return
	}
	target := o.callee(x)
	rtBorrow := target == nil && rtBorrowsArgs[rtFuncSelName(x.Fun)]
	kinds := make([]useKind, len(x.Args))
	partialBorrow := make([]bool, len(x.Args))
	for i := range x.Args {
		if rtBorrow {
			kinds[i] = borrowed
			continue
		}
		kinds[i] = kept
		// Only a parameter whose lists this pass can follow can be said to borrow them.
		if target != nil && i < len(target.params) {
			p := target.params[i]
			if p != nil && len(o.fields(p.Type())) > 0 && !o.retains[p] && !o.mutates[p] {
				kinds[i] = borrowed
				if paths := o.pathsOf(x.Args[i]); paths != nil {
					_, argPrefix, _ := o.chain(x.Args[i])
					partialBorrow[i] = true
					for _, path := range paths {
						pField := strings.TrimPrefix(strings.TrimPrefix(path.field, argPrefix), ".")
						if o.readsField[ownPath{p, pField}] {
							live[path] = true // held only if callee actually reads this field
						}
					}
				}
			}
		}
	}
	f.operands(len(x.Args), func(i int) ast.Expr { return x.Args[i] }, func(i int) {
		if partialBorrow[i] {
			p := target.params[i]
			_, argPrefix, _ := o.chain(x.Args[i])
			for _, path := range o.pathsOf(x.Args[i]) {
				pField := strings.TrimPrefix(strings.TrimPrefix(path.field, argPrefix), ".")
				if o.readsField[ownPath{p, pField}] {
					f.read(x.Args[i], path, borrowed, nil, live, true)
				}
			}
			return
		}
		if target != nil && i < len(target.params) && o.mayCopyAt(x, target, i) {
			wanted := o.boundary[argument{x, i}] // once on any path round a loop is enough
			for _, p := range o.pathsOf(x.Args[i]) {
				wanted = wanted || live[p]
			}
			o.boundary[argument{x, i}] = wanted
			if wanted {
				kinds[i] = borrowed // the callee gets a copy
			}
		}
		f.eval(x.Args[i], kinds[i], live)
	})
	if target == nil {
		if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
			f.eval(sel.X, kept, live)
		} else {
			f.eval(x.Fun, borrowed, live)
		}
	}
}

// stmts walks statements from last to first, since liveness is about what comes afterwards.
func (f *flow) stmts(list []ast.Stmt, live liveSet) {
	for _, l := range slices.Backward(list) {
		f.stmt(l, live)
	}
}

// define forgets what is assigned and records where it came from.
func (f *flow) define(lhs ast.Expr, rhs ast.Expr, live liveSet) {
	o := f.o
	v := o.local(lhs)
	if v == nil {
		return
	}
	for _, field := range o.fields(v.Type()) {
		p := ownPath{v, field}
		delete(live, p)
		o.defs = append(o.defs, assignment{to: p, from: rhs, field: field})
	}
}

// operands walks values that are all taken before anything is done with them. Plain
// variables go first, as if read last: an update of one in another operand then sees it is
// still wanted, and copies. Reads in the other operands are over by then, and do not count.
func (f *flow) operands(n int, operand func(int) ast.Expr, eval func(int)) {
	for _, plain := range []bool{true, false} {
		for i := n - 1; i >= 0; i-- {
			e := operand(i)
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				e = kv.Value
			}
			if (f.o.pathsOf(e) != nil) == plain {
				eval(i)
			}
		}
	}
}

// handOn says how `to = from` uses `from`. A variable that takes over another that is not
// read again keeps nothing: what matters is what becomes of the new one.
// A `firstCopy`-guarded copy-on-write local `cur__<param>` that clones before any owned
// write and never escapes only borrows its source parameter `from`.
func (f *flow) handOn(to types.Object, from ast.Expr, live liveSet) useKind {
	paths := f.o.pathsOf(from)
	if to == nil || paths == nil {
		return kept
	}
	if strings.HasPrefix(to.Name(), "cur__") && f.o.isFirstCopyLocal(f.in, to) {
		return borrowed
	}
	if f.o.retains[to] || f.o.mutates[to] {
		return kept
	}
	for _, p := range paths {
		if live[p] {
			return kept
		}
	}
	return borrowed
}

// isFirstCopyLocal reports whether local `cur__<x>` in fn is a `firstCopy` copy-on-write
// variable (paired with `mine__<x>`, cloned before every `*Owned` mutation, and never
// returned, stored, or captured by a closure). Such a local strictly borrows its source.
func (o *ownership) isFirstCopyLocal(fn *ownFunc, v types.Object) bool {
	if fn == nil || fn.body == nil || !strings.HasPrefix(v.Name(), "cur__") {
		return false
	}
	mineName := "mine__" + strings.TrimPrefix(v.Name(), "cur__")
	hasMine, hasClone, escapes := false, false, false
	ast.Inspect(fn.body, func(n ast.Node) bool {
		if escapes {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE && len(x.Lhs) == 1 {
				if id, ok := x.Lhs[0].(*ast.Ident); ok && id.Name == mineName {
					hasMine = true
				}
			}
			if x.Tok == token.ASSIGN && len(x.Lhs) == 1 && len(x.Rhs) == 1 && o.r.object(x.Lhs[0]) == v {
				if c, ok := x.Rhs[0].(*ast.CallExpr); ok {
					if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Clone" && o.r.object(sel.X) == v {
						hasClone = true
					}
				}
			}
		case *ast.ReturnStmt:
			if o.r.uses(x, v) {
				escapes = true
			}
		case *ast.FuncLit:
			if o.r.uses(x, v) {
				escapes = true
			}
		}
		return !escapes
	})
	return hasMine && hasClone && !escapes
}

// blank reports the `_` name, which keeps nothing.
func blank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "_"
}

// isDivergingCall reports calls that never return (`panic`, `rt.Unreachable`, `rt.Trap`).
func (o *ownership) isDivergingCall(c *ast.CallExpr) bool {
	switch fun := ast.Unparen(c.Fun).(type) {
	case *ast.Ident:
		_, isBuiltin := o.r.info.Uses[fun].(*types.Builtin)
		return isBuiltin && fun.Name == "panic"
	case *ast.SelectorExpr:
		if pkg, ok := o.r.object(fun.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
			return fun.Sel.Name == "Unreachable" || fun.Sel.Name == "Trap"
		}
	}
	return false
}

// stmt updates the live set across one statement, including branches and loops.
func (f *flow) stmt(s ast.Stmt, live liveSet) {
	o := f.o
	switch x := s.(type) {
	case *ast.AssignStmt:
		if len(x.Lhs) == 1 && blank(x.Lhs[0]) {
			if o.pathsOf(x.Rhs[0]) == nil {
				f.eval(x.Rhs[0], borrowed, live)
			}
			return
		}
		for i, v := range slices.Backward(x.Lhs) {
			var from ast.Expr
			if len(x.Lhs) == len(x.Rhs) {
				from = x.Rhs[i]
			}
			if o.local(v) != nil {
				f.define(v, from, live)
			} else if paths := o.pathsOf(v); paths != nil {
				_, prefix, _ := o.chain(v)
				for _, p := range paths { // `s.items = value`
					delete(live, p)
					o.defs = append(o.defs, assignment{to: p, from: from, field: strings.TrimPrefix(strings.TrimPrefix(p.field, prefix), ".")})
				}
			} else if !blank(v) {
				f.eval(v, borrowed, live)
			}
		}
		// Operands that are plain variables are walked first, as if read last: an update of
		// one of them in another operand then sees that it is still wanted, and copies. Reads
		// in the other operands are over before the assignment, so they do not count.
		after := live.clone()
		for _, plain := range []bool{true, false} {
			for i, v := range slices.Backward(x.Rhs) {
				if (o.pathsOf(v) != nil) != plain {
					continue
				}
				var to types.Object
				if len(x.Lhs) == len(x.Rhs) {
					to = o.local(x.Lhs[i])
				}
				kind := kept
				if plain {
					kind = f.handOn(to, v, after)
					for _, p := range o.pathsOf(v) {
						after[p] = true // the same variable handed on twice is kept
					}
				}
				f.eval(v, kind, live)
			}
		}
	case *ast.DeclStmt:
		if decl, ok := x.Decl.(*ast.GenDecl); ok && decl.Tok == token.VAR {
			for _, spec := range decl.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, v := range slices.Backward(vs.Names) {
					var from ast.Expr
					if i < len(vs.Values) {
						from = vs.Values[i]
						f.define(v, from, live)
						f.eval(from, f.handOn(o.local(v), from, live), live)
					}
				}
			}
		}
	case *ast.ExprStmt:
		// Execution never continues past `panic(...)`, `rt.Unreachable()`, or `rt.Trap(...)`.
		// Clearing `live` here prevents unreachable `default:` arms of exhaustive switches inside
		// TCO loops from falsely carrying loop-head variables live back across the switch.
		if c, ok := ast.Unparen(x.X).(*ast.CallExpr); ok && o.isDivergingCall(c) {
			clear(live)
		}
		f.eval(x.X, borrowed, live)
	case *ast.ReturnStmt:
		clear(live)
		// Also from a literal run on the spot: what it hands back may be the list itself,
		// which whatever is evaluated beside it must then not change.
		if f.exit != nil {
			live.add(f.exit)
		}
		f.operands(len(x.Results), func(i int) ast.Expr { return x.Results[i] }, func(i int) {
			if !slices.Contains(o.returns[f.in], x.Results[i]) {
				o.returns[f.in] = append(o.returns[f.in], x.Results[i])
			}
			f.eval(x.Results[i], kept, live)
		})
	case *ast.IfStmt:
		other := live.clone()
		f.stmts(x.Body.List, live)
		if x.Else != nil {
			f.stmt(x.Else, other)
		}
		live.add(other)
		f.eval(x.Cond, borrowed, live)
		if x.Init != nil {
			f.stmt(x.Init, live)
		}
	case *ast.BlockStmt:
		f.stmts(x.List, live)
	case *ast.ForStmt:
		held := liveSet{}
		if x.Post != nil {
			ast.Inspect(x.Post, func(n ast.Node) bool {
				if e, ok := n.(ast.Expr); ok {
					for _, p := range o.pathsOf(e) {
						held[p] = true
					}
				}
				return true
			})
		}
		f.loop(live, held, func(body liveSet) {
			if x.Post != nil {
				f.stmt(x.Post, body)
			}
			f.stmts(x.Body.List, body)
			f.eval(x.Cond, borrowed, body)
		})
		if x.Init != nil {
			f.stmt(x.Init, live)
		}
	case *ast.RangeStmt:
		// what is being ranged over is read on every turn
		held := liveSet{}
		ast.Inspect(x.X, func(n ast.Node) bool {
			if e, ok := n.(ast.Expr); ok {
				for _, p := range o.pathsOf(e) {
					held[p] = true
				}
			}
			return true
		})
		f.loop(live, held, func(body liveSet) {
			f.stmts(x.Body.List, body)
			for _, v := range []ast.Expr{x.Key, x.Value} {
				if v != nil {
					f.define(v, nil, body)
				}
			}
		})
		live.add(held)
		f.eval(x.X, borrowed, live)
	case *ast.BranchStmt:
		if x.Tok != token.BREAK && x.Tok != token.CONTINUE || x.Label != nil && f.labels[x.Label.Name] == nil {
			o.giveUp = true // a jump this pass does not follow
			return
		}
		to := [2]liveSet{f.onBreak, f.onContinue}
		if x.Label != nil {
			to = *f.labels[x.Label.Name]
		}
		clear(live)
		if x.Tok == token.BREAK {
			live.add(to[0])
		} else {
			live.add(to[1])
		}
	case *ast.SwitchStmt:
		f.cases(x.Body, live)
		f.eval(x.Tag, borrowed, live)
		if x.Init != nil {
			f.stmt(x.Init, live)
		}
	case *ast.TypeSwitchStmt:
		f.cases(x.Body, live)
		f.stmt(x.Assign, live)
		if x.Init != nil {
			f.stmt(x.Init, live)
		}
	case *ast.LabeledStmt:
		f.label = x.Label.Name
		f.stmt(x.Stmt, live)
	case *ast.IncDecStmt: // R7: evaluate index/base subexpressions of x.X
		f.eval(x.X, borrowed, live)
	case *ast.EmptyStmt:
	case *ast.GoStmt: // R7: concurrent call runs asynchronously; every referenced path escapes
		f.escapeCall(x.Call, live)
	case *ast.DeferStmt: // R7: deferred call runs at function exit; every referenced path stays live/shared
		f.escapeCall(x.Call, live)
	case *ast.SendStmt: // R7: evaluate channel expression too
		f.eval(x.Value, kept, live)
		f.eval(x.Chan, borrowed, live)
	default:
		o.giveUp = true
	}
}

// escapeCall records a `go` or `defer` call: every path referenced anywhere in call
// must be treated as kept and shared so later statements cannot mutate it in place (R7).
func (f *flow) escapeCall(call *ast.CallExpr, live liveSet) {
	o := f.o
	ast.Inspect(call, func(n ast.Node) bool {
		if expr, ok := n.(ast.Expr); ok {
			for _, p := range o.pathsOf(expr) {
				f.read(call, p, kept, nil, live, true)
				o.note(p, "passed to a deferred or concurrent call")
				o.shared[p] = true
			}
			if _, _, ok := o.chain(expr); ok {
				return false
			}
		}
		return true
	})
	f.eval(call, kept, live)
}

// cases follows each arm of a switch and merges what any of them still needs (R6).
// Non-default `case` expressions are evaluated top-to-bottom until one matches, and if none
// match execution enters `default:` (or falls past the switch if no `default:` exists).
// Walking clauses backwards with `later` guarantees reads in later `case` expressions, later
// bodies, or `default:` are live while earlier `case` expressions execute.
func (f *flow) cases(body *ast.BlockStmt, live liveSet) {
	after := live.clone()
	later := after.clone()
	var nonDefault []*ast.CaseClause
	for _, c := range body.List {
		clause := c.(*ast.CaseClause)
		if len(clause.List) == 0 {
			// `default:` arm: if no `case` matches, execution takes this arm (cannot bypass switch).
			defLive := after.clone()
			saved := f.onBreak
			f.onBreak = after
			f.stmts(clause.Body, defLive)
			f.onBreak = saved
			later = defLive
			continue
		}
		nonDefault = append(nonDefault, clause)
	}
	for _, clause := range slices.Backward(nonDefault) {
		branch := after.clone()
		saved := f.onBreak
		f.onBreak = after
		f.stmts(clause.Body, branch)
		f.onBreak = saved
		// While evaluating `case e1, e2:`, if an expression doesn't match, execution proceeds
		// to the next expression / next case / default (`later`).
		for _, e := range slices.Backward(clause.List) {
			branch.add(later)
			f.eval(e, borrowed, branch)
			later = branch.clone()
		}
	}
	clear(live)
	live.add(later)
}

// loop finds what is live at the head of a loop by going round until nothing is added.
func (f *flow) loop(live, held liveSet, body func(liveSet)) {
	saveBreak, saveContinue := f.onBreak, f.onContinue
	name := f.label
	f.label = ""
	head := live.clone()
	head.add(held)
	for {
		f.onBreak, f.onContinue = live, head
		if name != "" {
			if f.labels == nil {
				f.labels = map[string]*[2]liveSet{}
			}
			f.labels[name] = &[2]liveSet{live, head}
		}
		at := head.clone()
		at.add(live) // a condition may end the loop
		body(at)
		if !head.add(at) {
			break
		}
	}
	f.onBreak, f.onContinue = saveBreak, saveContinue
	live.add(head)
}

// ---- the whole program ----

// collect gathers every function and literal, with its parameters, before any is analysed.
func (o *ownership) collect(file *ast.File) {
	add := func(name types.Object, params *ast.FieldList, body *ast.BlockStmt, literal *ast.FuncLit) *ownFunc {
		f := &ownFunc{name: name, body: body, literal: literal}
		for _, field := range params.List {
			if len(field.Names) == 0 {
				f.params = append(f.params, nil)
			}
			for _, n := range field.Names {
				f.params = append(f.params, o.r.info.Defs[n])
			}
		}
		o.funcs = append(o.funcs, f)
		return f
	}
	called := map[*ast.Ident]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Body != nil {
				name := o.r.info.Defs[x.Name]
				f := add(name, x.Type.Params, x.Body, nil)
				if x.Recv == nil {
					o.byName[name] = f
				}
			}
		case *ast.FuncLit:
			if o.inline[x] == nil {
				add(nil, x.Type.Params, x.Body, x)
			}
		case *ast.CallExpr:
			if _, name, ok := o.listMethod(x); ok && name == "Fold" && len(x.Args) == 2 {
				if step, ok := ast.Unparen(x.Args[1]).(*ast.FuncLit); ok {
					o.folds[step] = x.Args[0]
				}
			}
			if _, name, ok := o.listMethod(x); ok && runs[name] {
				// R2: ONLY the callback argument is lent — NEVER `Fold`'s Args[0] initial
				// accumulator value, which is returned and escapes!
				var cbArg ast.Expr
				switch {
				case (name == "Fold" || name == "Update") && len(x.Args) == 2:
					cbArg = x.Args[1]
				case name != "Fold" && name != "Update" && len(x.Args) == 1:
					cbArg = x.Args[0]
				}
				if cbArg != nil {
					if lit, ok := ast.Unparen(cbArg).(*ast.FuncLit); ok {
						o.lent[lit] = true
					}
				}
			}
			if lit := immediate(x); lit != nil { // seen before the literal itself is
				o.inline[lit] = &ownFunc{body: lit.Body, literal: lit}
			}
			fun := ast.Unparen(x.Fun)
			switch index := fun.(type) {
			case *ast.IndexExpr:
				fun = index.X
			case *ast.IndexListExpr:
				fun = index.X
			}
			if id, ok := fun.(*ast.Ident); ok {
				called[id] = true
			}
		}
		return true
	})
	for id, obj := range o.r.info.Uses {
		if o.byName[obj] != nil && !called[id] {
			o.asValue[obj] = true
		}
	}
	o.findLends(file)
}

// findLends proves which function-typed parameters of top-level wrappers are lent:
// never escaping, invoked at most once, and with no mutating operation before the call
// (such as `updateVar(w, id, f)` forwarding `f` directly to `w.Vars.Update(id, f)`).
// Any function literal passed to a lent parameter is marked in o.lent so read-only
// captures inside it do not spuriously mark outer records/lists shared.
func (o *ownership) findLends(file *ast.File) {
	// Pre-check which functions have no loops or concurrency constructs that could
	// run a callback after a mutation or on another goroutine.
	safeShape := map[*ownFunc]bool{}
	for _, fn := range o.funcs {
		if fn.name == nil || fn.body == nil {
			continue
		}
		ok := true
		ast.Inspect(fn.body, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.ForStmt, *ast.RangeStmt, *ast.GoStmt, *ast.DeferStmt:
				ok = false
				return false
			}
			return true
		})
		safeShape[fn] = ok
	}
	// Fixed-point over top-level functions: propagate lends through wrapper chains.
	for changed := true; changed; {
		changed = false
		for _, fn := range o.funcs {
			if !safeShape[fn] {
				continue
			}
			for _, p := range fn.params {
				if p == nil || o.lends[p] {
					continue
				}
				if _, isSig := p.Type().Underlying().(*types.Signature); !isSig {
					continue
				}
				if o.paramIsLent(fn, p) {
					o.lends[p] = true
					changed = true
				}
			}
		}
	}
	// Mark every function literal passed to a proven-lent parameter.
	ast.Inspect(file, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if target := o.callee(c); target != nil {
			for i, arg := range c.Args {
				if i < len(target.params) && o.lends[target.params[i]] {
					if lit, ok := ast.Unparen(arg).(*ast.FuncLit); ok {
						o.lent[lit] = true
					}
				}
			}
		}
		return true
	})
}

// paramIsLent checks that function-typed parameter p of fn never escapes, is invoked
// at most once, and that fn performs no other mutating or opaque calls that could
// mutate caller-captured storage before p runs.
func (o *ownership) paramIsLent(fn *ownFunc, p types.Object) bool {
	valid := true
	var pCall *ast.CallExpr
	pUses := 0
	walk(fn.body, func(n ast.Node, parents []ast.Node) {
		if !valid {
			return
		}
		id, ok := n.(*ast.Ident)
		if !ok || o.r.info.Uses[id] != p {
			return
		}
		// Captured inside a non-inline closure: may escape.
		for _, anc := range parents {
			if lit, isLit := anc.(*ast.FuncLit); isLit && o.inline[lit] == nil {
				valid = false
				return
			}
		}
		parent := parents[len(parents)-1]
		// Blank discard `_ = p` is harmless.
		if a, ok := parent.(*ast.AssignStmt); ok && len(a.Lhs) == 1 && blank(a.Lhs[0]) && a.Rhs[0] == id {
			return
		}
		// Direct call `p(...)` or forwarded argument to a `runs` method or `lends` callee.
		if c, ok := parent.(*ast.CallExpr); ok {
			if ast.Unparen(c.Fun) == id {
				pUses++
				pCall = c
				return
			}
			if _, name, isListCall := o.listMethod(c); isListCall && runs[name] {
				for _, a := range c.Args {
					if ast.Unparen(a) == id {
						pUses++
						pCall = c
						return
					}
				}
			}
			if target := o.callee(c); target != nil {
				for i, a := range c.Args {
					if ast.Unparen(a) == id && i < len(target.params) && o.lends[target.params[i]] {
						pUses++
						pCall = c
						return
					}
				}
			}
		}
		valid = false
	})
	if !valid || pUses != 1 || pCall == nil {
		return false
	}
	// Ensure no OTHER call in fn.body can mutate storage before pCall executes:
	// only read-only list/dict methods or inline immediate closures are allowed alongside pCall.
	ast.Inspect(fn.body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		c, ok := n.(*ast.CallExpr)
		if !ok || c == pCall || immediate(c) != nil {
			return true
		}
		if _, name, isListCall := o.listMethod(c); isListCall {
			if readsOnly[name] || name == "Len" || name == "Size" {
				return true
			}
			valid = false
			return false
		}
		// Builtins like len/cap or type conversions (e.g., rt.Int(x)) cannot mutate.
		if tv, ok := o.r.info.Types[ast.Unparen(c.Fun)]; ok && tv.IsType() {
			return true
		}
		if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok {
			if _, builtin := o.r.info.Uses[id].(*types.Builtin); builtin {
				return true
			}
		}
		// Any other call (user function or unknown func value) might mutate caller state.
		valid = false
		return false
	})
	return valid
}

// analyse walks every function once with the current knowledge of who keeps what.
func (o *ownership) analyse() {
	o.uses, o.defs, o.calls = nil, nil, nil
	o.boundary = map[argument]bool{}
	o.useAt = map[usePlace]*use{}
	o.returns = map[*ownFunc][]ast.Expr{}
	o.inside = map[*ast.CallExpr]*ownFunc{}
	for _, f := range o.funcs {
		(&flow{o: o, in: f, onBreak: liveSet{}, onContinue: liveSet{}}).stmts(f.body.List, liveSet{})
	}
}

// classify finds the parameters that are kept or updated, which callers must give up.
func (o *ownership) classify() {
	for {
		o.analyse()
		changed := o.spread()
		for _, u := range o.uses {
			if !o.readsField[u.path] {
				o.readsField[u.path], changed = true, true
			}
			v := u.path.v
			if u.kind == updated && !o.mutates[v] {
				o.mutates[v], changed = true, true
			}
			if u.kind == kept && !o.retains[v] {
				o.retains[v], changed = true, true
			}
		}
		if !changed {
			return
		}
	}
}

// fresh reports that e gives storage nobody else holds, for the given field of its value.
func (o *ownership) captured(e ast.Expr, v types.Object) bool {
	for _, f := range o.funcs {
		if l := f.literal; l != nil && l.Pos() <= e.Pos() && e.End() <= l.End() && (v.Pos() < l.Pos() || v.Pos() > l.End()) {
			return true
		}
	}
	return false
}

// fresh reports that nothing else can reach the value of e, so it may be changed in place.
func (o *ownership) fresh(e ast.Expr, field string) bool {
	if e == nil {
		return false
	}
	e = ast.Unparen(e)
	if paths := o.pathsOf(e); paths != nil {
		v, prefix, _ := o.chain(e)
		wanted := ownPath{v, join(prefix, field)}
		// inside a function, what it takes from outside is never its own to change, however
		// the value reaches the update: through a conditional, say
		return slices.Contains(paths, wanted) && !o.shared[wanted] && !o.captured(e, v)
	}
	switch x := e.(type) {
	case *ast.SelectorExpr:
		// Field selection on a non-variable expression (e.g. `addConstraint(...).World`,
		// `evalNumExpr(...).State`): fresh iff the base expression is fresh for `Sel.field`.
		if t, ok := o.r.info.Types[x.X]; ok && record(t.Type) != nil {
			return o.fresh(x.X, join(x.Sel.Name, field))
		}
	case *ast.StarExpr: // `*new(T)`, the zero value: its lists are empty
		call, ok := x.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		id, ok := call.Fun.(*ast.Ident)
		return ok && o.r.info.Uses[id] == types.Universe.Lookup("new")
	case *ast.CompositeLit:
		if t := o.r.info.Types[x].Type; isList(t) {
			return len(x.Elts) == 0
		}
		head, rest, _ := strings.Cut(field, ".")
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok && id.Name == head {
					return o.fresh(kv.Value, rest)
				}
			}
		}
		return false
	case *ast.CallExpr:
		if lit := immediate(x); lit != nil {
			results := o.returns[o.inline[lit]]
			return len(results) > 0 && !slices.ContainsFunc(results, func(r ast.Expr) bool { return !o.fresh(r, field) })
		}
		if _, name, ok := o.listMethod(x); ok && name == "Fold" && len(x.Args) == 2 {
			// it is the start, or what the step gave back
			step, ok := ast.Unparen(x.Args[1]).(*ast.FuncLit)
			if !ok || !o.fresh(x.Args[0], field) {
				return false
			}
			for _, f := range o.funcs {
				if f.literal == step {
					return !slices.ContainsFunc(o.returns[f], func(r ast.Expr) bool { return !o.fresh(r, field) })
				}
			}
			return false
		}
		if recv, name, ok := o.listMethod(x); ok {
			switch {
			case copies[name], name == "Map", name == "Filter", name == "FlatMap", name == "SortBy", name == "Reverse", name == "Clone":
				return true
			case shares[name]:
				return o.fresh(recv, "")
			case name == "Concat" && len(x.Args) == 1:
				// Persistent Concat returns x.Args[0] directly when recv is empty, so
				// freshness requires both sides fresh (ConcatOwned still fires when recv is owned).
				return o.fresh(recv, "") && o.fresh(x.Args[0], "")
			}
			return false
		}
		if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && builds[sel.Sel.Name] && o.r.info.Selections[sel] != nil {
			return true
		}
		if target := o.callee(x); target != nil {
			// a result of a type parameter's type may be anything that was passed in
			results := target.name.Type().(*types.Signature).Results()
			return results.Len() == 1 && slices.Contains(o.fields(results.At(0).Type()), field) && !o.stale[target][field]
		}
		if rtName := rtFuncSelName(x.Fun); rtName != "" {
			// Unwrap `rt.Ok(v)` / `rt.Some(v)` -> freshness of `v` for the sub-field under `Value`.
			// `rt.Err(e)` / `rt.None()` leave `.Value` at its zero value (empty lists/dicts = fresh).
			if field == "Value" || strings.HasPrefix(field, "Value.") {
				sub := strings.TrimPrefix(strings.TrimPrefix(field, "Value"), ".")
				switch rtName {
				case "Ok", "Some":
					if len(x.Args) == 1 {
						return o.fresh(x.Args[0], sub)
					}
				case "Err", "None":
					return true
				}
			}
		}
		if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
			return o.freshFromLibrary(sel)
		}
		if index, ok := ast.Unparen(x.Fun).(*ast.IndexExpr); ok {
			if sel, ok := index.X.(*ast.SelectorExpr); ok {
				return o.freshFromLibrary(sel)
			}
		}
		if index, ok := ast.Unparen(x.Fun).(*ast.IndexListExpr); ok {
			if sel, ok := index.X.(*ast.SelectorExpr); ok {
				return o.freshFromLibrary(sel)
			}
		}
	}
	return false
}

// note keeps the first reason a value was found shared, to explain it to the programmer.
func (o *ownership) note(p ownPath, why string) {
	if _, ok := o.why[p]; !ok {
		o.why[p] = why
	}
}

// describe writes an expression that is not new, and what made it so.
func (o *ownership) describe(e ast.Expr, field string) string {
	if e == nil {
		return "one of several results of a call"
	}
	text := types.ExprString(e)
	if len(text) > 60 {
		text = text[:60] + "…"
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		if t, ok := o.r.info.Types[x.X]; ok && record(t.Type) != nil {
			return "field " + x.Sel.Name + " of " + o.describe(x.X, join(x.Sel.Name, field))
		}
	case *ast.CompositeLit:
		head, rest, _ := strings.Cut(field, ".")
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok && id.Name == head {
					return "field " + head + " of " + o.describe(kv.Value, rest)
				}
			}
		}
	case *ast.CallExpr:
		if lit := immediate(x); lit != nil {
			for _, r := range o.returns[o.inline[lit]] {
				if !o.fresh(r, field) {
					return "branch " + o.describe(r, field)
				}
			}
		}
		if target := o.callee(x); target != nil && o.whyStale[target][field] != "" {
			return "the result of " + target.where() + ", which is " + o.whyStale[target][field]
		}
		if rtName := rtFuncSelName(x.Fun); (rtName == "Ok" || rtName == "Some") && len(x.Args) == 1 {
			if field == "Value" || strings.HasPrefix(field, "Value.") {
				sub := strings.TrimPrefix(strings.TrimPrefix(field, "Value"), ".")
				return rtName + "(" + o.describe(x.Args[0], sub) + ")"
			}
		}
	}
	if v, prefix, ok := o.chain(e); ok {
		if why := o.why[ownPath{v, join(prefix, field)}]; why != "" {
			return "`" + text + "`, which is shared: " + why
		}
	}
	return "`" + text + "`, which is not known to be new"
}

// explain says of each update that still copies why it does.
func (o *ownership) explain(file *ast.File) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			_, name, ok := o.listMethod(call)
			if !ok || ownedForm[name] == "" {
				return true
			}
			why := "its receiver is not a variable, and not known to be new"
			for _, u := range o.uses {
				if u.call != call {
					continue
				}
				if o.shared[u.path] {
					why = o.why[u.path]
					if why == "" {
						why = "a function captures it"
					}
				} else if u.after {
					why = "the old list is read again later"
				}
			}
			text := types.ExprString(call)
			if len(text) > 70 {
				text = text[:70] + "…"
			}
			fmt.Fprintf(os.Stderr, "copies: %s: `%s`: %s\n", fn.Name.Name, text, why)
			return true
		})
	}
}

// rtFuncSelName extracts `Name` from `rt.Name`, `rt.Name[T]`, or `rt.Name[T, U]`.
func rtFuncSelName(fun ast.Expr) string {
	fun = ast.Unparen(fun)
	switch ix := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(ix.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(ix.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "rt" {
		return sel.Sel.Name
	}
	return ""
}

// freshFromLibrary reports runtime functions whose result nobody else holds.
func (o *ownership) freshFromLibrary(sel *ast.SelectorExpr) bool {
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "rt" {
		return false
	}
	switch sel.Sel.Name {
	case "ListOf", "Filled", "Generate", "Range", "NewDict":
		return true
	}
	return false
}

// solve starts by believing every path owned and every result new, and takes back whatever
// the program contradicts until nothing changes.
func (o *ownership) solve() {
	for _, u := range o.uses {
		if u.kind == kept && u.after {
			o.note(u.path, "it is kept somewhere while still read later, in "+u.in)
			o.shared[u.path] = true
		}
	}
	// a lent function that does more than read what is around it makes that shared
	for _, u := range o.uses {
		if u.kind == borrowed || u.fn == nil {
			continue
		}
		holder := u.fn.literal
		if u.fn.around != nil {
			holder = u.fn.around
		}
		if holder != nil && o.lent[holder] {
			if v := u.path.v; v.Pos() < holder.Pos() || v.Pos() > holder.End() {
				o.note(u.path, "a function passed to an operation keeps or changes it")
				o.shared[u.path] = true
			}
		}
	}
	given := map[ownPath]bool{}
	for _, d := range o.defs {
		given[d.to] = true
	}
	for _, f := range o.funcs {
		for _, p := range f.params {
			if p != nil {
				for _, field := range o.fields(p.Type()) {
					given[ownPath{p, field}] = true
				}
			}
		}
	}
	for _, u := range o.uses {
		if !given[u.path] { // a `range` variable, or the variable of a type switch
			o.note(u.path, "no assignment gives it a value the pass can see")
			o.shared[u.path] = true
		}
	}
	for _, f := range o.funcs {
		for _, p := range f.params {
			// the callers of a function literal, or of one passed around, are not known
			if start := o.folds[f.literal]; start != nil && len(f.params) > 0 && p == f.params[0] {
				continue // judged below, from the start of the fold and what the step returns
			}
			if p != nil && (f.name == nil || o.byName[f.name] == nil || o.asValue[f.name]) {
				for _, field := range o.fields(p.Type()) {
					o.note(ownPath{p, field}, "it is a parameter of a function value, whose callers are unknown")
					o.shared[ownPath{p, field}] = true
				}
			}
		}
	}
	for changed := true; changed; {
		changed = false
		share := func(p ownPath, because string, from ast.Expr, field string) {
			if !o.shared[p] {
				o.note(p, because+o.describe(from, field))
				o.shared[p], changed = true, true
			}
		}
		for _, d := range o.defs {
			if !o.fresh(d.from, d.field) {
				share(d.to, "assigned from ", d.from, d.field)
			}
		}
		for _, f := range o.funcs {
			start := o.folds[f.literal]
			if start == nil || len(f.params) == 0 || f.params[0] == nil {
				continue
			}
			for _, field := range o.fields(f.params[0].Type()) {
				total := ownPath{f.params[0], field}
				if !o.fresh(start, field) {
					share(total, "the fold starts from ", start, field)
				}
				for _, result := range o.returns[f] {
					if !o.fresh(result, field) {
						share(total, "the step of the fold gives back ", result, field)
					}
				}
			}
		}
		for _, call := range o.calls {
			target := o.callee(call)
			if target == nil {
				continue
			}
			for i, arg := range call.Args {
				if i >= len(target.params) || target.params[i] == nil {
					continue
				}
				for _, field := range o.fields(target.params[i].Type()) {
					if _, copied := o.boundary[argument{call, i}]; !copied && !o.fresh(arg, field) {
						share(ownPath{target.params[i], field}, "a caller passes ", arg, field)
					}
				}
			}
		}
		for f, results := range o.returns {
			if f.name == nil {
				continue // the result of a literal is judged where it is used, or not trusted
			}
			for _, result := range results {
				t, ok := o.r.info.Types[result]
				if !ok {
					continue
				}
				for _, field := range o.fields(t.Type) {
					if !o.fresh(result, field) && !o.stale[f][field] {
						if o.stale[f] == nil {
							o.stale[f] = map[string]bool{}
							o.whyStale[f] = map[string]string{}
						}
						o.whyStale[f][field] = o.describe(result, field)
						o.stale[f][field], changed = true, true
					}
				}
			}
		}
	}
}

var ownedForm = map[string]string{
	"Append": "AppendOwned", "Concat": "ConcatOwned",
	"Set": "SetOwned", "Swap": "SwapOwned", "Update": "UpdateOwned",
	"InsertAt": "InsertAtOwned", "RemoveAt": "RemoveAtOwned", "DropLast": "DropLastOwned", "Take": "TakeOwned", "Remove": "RemoveOwned",
	"Reverse": "ReverseOwned", "ReversePrefix": "ReversePrefixOwned", "RotateLeftPrefix": "RotateLeftPrefixOwned", "SortBy": "SortByOwned", "SortedNumbers": "SortedOwned",
}

// inPlaceQuiet runs inPlace without emitting REFINE_EXPLAIN diagnostics (used for round 1
// before `firstCopy` unlocks additional call sites for round 2).
func (r *refiner) inPlaceQuiet(file *ast.File) { r.inPlaceRun(file, false) }

// inPlace rewrites updates of values proven unshared to write them directly, the main saving of stage two.
func (r *refiner) inPlace(file *ast.File) { r.inPlaceRun(file, true) }

func (r *refiner) inPlaceRun(file *ast.File, explain bool) {
	o := &ownership{r: r, structs: map[*types.Struct][]string{}, byName: map[types.Object]*ownFunc{}, shared: map[ownPath]bool{}, stale: map[*ownFunc]map[string]bool{},
		mutates: map[types.Object]bool{}, retains: map[types.Object]bool{}, readsField: map[ownPath]bool{}, asValue: map[types.Object]bool{},
		inline: map[*ast.FuncLit]*ownFunc{}, folds: map[*ast.FuncLit]ast.Expr{}, lent: map[*ast.FuncLit]bool{}, lends: map[types.Object]bool{}, why: map[ownPath]string{},
		whyStale: map[*ownFunc]map[string]string{}}
	o.collect(file)
	o.graph()
	o.classify()
	if o.giveUp {
		// R13: do not mutate r.counts here — nothing in the AST changed, so incrementing
		// r.counts would trigger a wasted print/parse/typecheck round.
		fmt.Fprintln(os.Stderr, "refine: a pass was discarded: ownership does not follow this program's code, so no update is made in place")
		return
	}
	o.solve()
	copying := o.copiesNeeded()
	// which updates may be done where the value already is
	allowed := map[*ast.CallExpr]bool{}
	for _, u := range o.uses {
		if u.call != nil && !u.after && !o.shared[u.path] {
			allowed[u.call] = true
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		recv, name, ok := o.listMethod(call)
		if !ok || ownedForm[name] == "" {
			return true
		}
		// a receiver that is itself new, as in `x.Set(..).Set(..)`, is seen by nobody
		if allowed[call] || o.pathsOf(recv) == nil && o.fresh(recv, "") {
			// R10: unwrap generic *ast.IndexExpr / *ast.IndexListExpr (e.g. rt.SortedNumbers[rt.Int](xs)).
			fun := ast.Unparen(call.Fun)
			switch idx := fun.(type) {
			case *ast.IndexExpr:
				fun = ast.Unparen(idx.X)
			case *ast.IndexListExpr:
				fun = ast.Unparen(idx.X)
			}
			if sel, ok := fun.(*ast.SelectorExpr); ok {
				sel.Sel = ident(ownedForm[name])
				r.counts["in-place"]++
			}
		}
		return true
	})
	o.insert(copying) // after the rewriting above, which looks calls up by their arguments as they were
	if explain && os.Getenv("REFINE_EXPLAIN") != "" {
		o.explain(file) // what is left calls the persistent forms
	}
}
