// Checks written from real bugs, soundness traps, and performance cliffs encountered
// in TypeStrict's compiler, Stage-2 refiner, runtime, and 123-program profiling suite
// (Waves 1-10). Every check here encodes a concrete incident so it can never recur silently.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// madeOf is the struct a type, or a pointer to it, is made of, and the type it points to.
func madeOf(t types.Type) (*types.Struct, types.Type) {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	s, _ := t.Underlying().(*types.Struct)
	return s, t
}

// partialCopy reports a literal made of nothing but fields of one value of its own type, that
// leaves some field out and never assigns it: what the field said is lost. It was how a copied
// type forgot the range its number must lie in.
func partialCopy(u *unit, lit *ast.CompositeLit) bool {
	s, t := madeOf(u.typeOf(lit))
	if s == nil || len(lit.Elts) < 2 {
		return false
	}
	set := map[string]bool{}
	from := ""
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := kv.Key.(*ast.Ident)
		sel, copied := kv.Value.(*ast.SelectorExpr)
		if !ok || !copied || sel.Sel.Name != key.Name || from != "" && text(sel.X) != from {
			return false
		}
		if _, source := madeOf(u.typeOf(sel.X)); !types.Identical(source, t) {
			return false
		}
		from, set[key.Name] = text(sel.X), true
	}
	// what is assigned afterwards to the variable the copy is kept in
	var at ast.Node = lit
	if p, ok := u.parent[at].(*ast.UnaryExpr); ok && p.Op == token.AND {
		at = p
	}
	if a, ok := u.parent[at].(*ast.AssignStmt); ok && len(a.Lhs) == len(a.Rhs) {
		if i := slices.IndexFunc(a.Rhs, func(r ast.Expr) bool { return r == at }); i >= 0 {
			if o := u.object(a.Lhs[i]); o != nil {
				for _, use := range u.uses[o] {
					if sel, ok := u.parent[use].(*ast.SelectorExpr); ok && sel.X == use {
						if write, ok := u.parent[sel].(*ast.AssignStmt); ok && slices.ContainsFunc(write.Lhs, func(l ast.Expr) bool { return l == sel }) {
							set[sel.Sel.Name] = true
						}
					}
				}
			}
		}
	}
	for field := range s.Fields() {
		if !set[field.Name()] && field.Name() != "_" && (field.Exported() || field.Pkg() == u.pkg) {
			return true
		}
	}
	return false
}

// firstOfMap reports a return, from inside a range over a map, of the entry that was met first:
// with more than one that qualifies, which is returned changes from run to run. It was how two
// records that matched were told apart by chance.
func firstOfMap(u *unit, r *ast.ReturnStmt) bool {
	var guard *ast.IfStmt
	for n := u.parent[ast.Node(r)]; n != nil; n = u.parent[n] {
		switch x := n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return false
		case *ast.IfStmt:
			if guard == nil {
				guard = x
			}
		case *ast.RangeStmt:
			if _, ok := u.typeOf(x.X).Underlying().(*types.Map); !ok {
				return false // an inner loop decides
			}
			var key, value types.Object
			if x.Key != nil {
				key = u.object(x.Key)
			}
			if x.Value != nil {
				value = u.object(x.Value)
			}
			named := slices.ContainsFunc(r.Results, func(e ast.Expr) bool { return u.mentions(e, key) || u.mentions(e, value) })
			// `if k == name`, or `if v.name == name`, looks up the one entry there is taken to be
			exact := guard != nil && contains(guard.Cond, func(m ast.Node) bool {
				b, ok := m.(*ast.BinaryExpr)
				return ok && b.Op == token.EQL && (key != nil && (u.object(b.X) == key || u.object(b.Y) == key) || u.mentions(b, value))
			})
			return named && !exact
		}
	}
	return false
}

// ---- Wave 1-10 Lessons Learned ----

// evalOrderSliceVsOwnedCall reports sibling expressions (in a multi-assignment RHS,
// function call arguments, or composite literal elements) where one lane calls an
// in-place mutating `*Owned` / `Push` / `Put` method on variable `x` while another
// sibling lane indexes `x` (`x.Items[i]` or `x[i]`).
//
// Wave 8 `deltablue` lesson: per Go's Order of Evaluation spec, function/method calls
// (`xs.DropLastOwned()`) are evaluated BEFORE slice indexing (`xs.Items[i]`), even when
// `xs.Items[i]` is written to the left! `DropLastOwned()` zeroed the popped slot before
// `xs.Items[i]` read it, causing an infinite loop.
func evalOrderSliceVsOwnedCall(u *unit, n ast.Node) bool {
	var siblings []ast.Expr
	switch x := n.(type) {
	case *ast.AssignStmt:
		if len(x.Rhs) < 2 {
			return false
		}
		siblings = x.Rhs
	case *ast.CallExpr:
		if len(x.Args) < 2 {
			return false
		}
		siblings = x.Args
	case *ast.CompositeLit:
		if len(x.Elts) < 2 {
			return false
		}
		siblings = make([]ast.Expr, len(x.Elts))
		for i, e := range x.Elts {
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				siblings[i] = kv.Value
			} else {
				siblings[i] = e
			}
		}
	default:
		return false
	}

	// Collect objects mutated by an in-place owned call in each sibling, and objects
	// indexed in each sibling. Fire if any two distinct siblings touch the same object.
	mutatedIn := make([]map[types.Object]bool, len(siblings))
	indexedIn := make([]map[types.Object]bool, len(siblings))
	for i, sib := range siblings {
		ast.Inspect(sib, func(m ast.Node) bool {
			switch y := m.(type) {
			case *ast.CallExpr:
				if recv, method := methodOn(y); recv != nil && ownedContainerMethods[method] {
					if o := u.root(recv); o != nil {
						if mutatedIn[i] == nil {
							mutatedIn[i] = map[types.Object]bool{}
						}
						mutatedIn[i][o] = true
					}
				}
			case *ast.IndexExpr:
				if o := u.root(y.X); o != nil {
					if indexedIn[i] == nil {
						indexedIn[i] = map[types.Object]bool{}
					}
					indexedIn[i][o] = true
				}
			}
			return true
		})
	}
	for i := range siblings {
		for o := range mutatedIn[i] {
			for j := range siblings {
				if j != i && indexedIn[j][o] {
					return true
				}
			}
		}
	}
	return false
}

// recoverNotInDefer reports `recover()` calls that can never catch a panic under Go's
// spec:
//  1. `defer recover()` directly (recover must be called BY a deferred function, not AS it)
//  2. `recover()` inside a non-deferred FuncLit (e.g. `func() { recover() }()` or `go func()`)
//  3. `recover()` directly inside `main`, `init`, or an unexported function that is never
//     deferred (or is called synchronously without defer).
//
// Wave 10 `goaudit`/`rt` lesson: `recover()` has strict stack-frame depth rules; misplacing
// it silently disables panic recovery.
func recoverNotInDefer(u *unit, c *ast.CallExpr) bool {
	if !u.named(c, "recover") {
		return false
	}
	// Case 1: `defer recover()` directly.
	if d, ok := u.parent[c].(*ast.DeferStmt); ok && d.Call == c {
		return true
	}
	enc := u.function(c)
	switch f := enc.(type) {
	case *ast.FuncLit:
		// Safe when `defer func() { ... recover() ... }()`.
		if call, ok := u.parent[f].(*ast.CallExpr); ok && ast.Unparen(call.Fun) == f {
			if d, ok := u.parent[call].(*ast.DeferStmt); ok && d.Call == call {
				return false
			}
			// Immediately called without defer: never catches panics!
			return true
		}
		// Safe if assigned to a variable that is deferred (`fn := func() { recover() }; defer fn()`).
		if a, ok := u.parent[f].(*ast.AssignStmt); ok {
			for i, r := range a.Rhs {
				if ast.Unparen(r) == f && i < len(a.Lhs) {
					if o := u.object(a.Lhs[i]); o != nil && u.isEverDeferred(o) {
						return false
					}
				}
			}
		}
		return true
	case *ast.FuncDecl:
		if f.Recv == nil && (f.Name.Name == "main" || f.Name.Name == "init") {
			return true
		}
		fnObj, _ := u.info.Defs[f.Name].(*types.Func)
		if fnObj == nil {
			return false
		}
		calls := u.calls[fnObj]
		deferredAny, nonDeferredAny := false, false
		for _, call := range calls {
			if d, ok := u.parent[call].(*ast.DeferStmt); ok && d.Call == call {
				deferredAny = true
			} else {
				nonDeferredAny = true
			}
		}
		// Exported helpers with zero non-deferred internal calls might be deferred by external callers.
		if f.Name.IsExported() {
			return nonDeferredAny && !deferredAny
		}
		// Unexported function: must be deferred somewhere and not called only synchronously.
		return !deferredAny
	}
	return false
}

func (u *unit) isEverDeferred(o types.Object) bool {
	for _, id := range u.uses[o] {
		if call, ok := u.parent[id].(*ast.CallExpr); ok && ast.Unparen(call.Fun) == id {
			if d, ok := u.parent[call].(*ast.DeferStmt); ok && d.Call == call {
				return true
			}
		}
	}
	return false
}

// sliceDeleteResultIgnored reports calling `slices.Delete`, `slices.DeleteFunc`,
// `slices.Compact`, `slices.CompactFunc`, `slices.Clip`, `slices.Grow`, `slices.Insert`,
// `slices.Replace`, `slices.Concat`, or `slices.Clone` as a bare statement whose returned
// slice header is discarded.
//
// Wave 7/8 `flattenClosures`/`sift` AST mutation lesson: `slices.Delete` zeroes the tail
// elements of the backing array and returns a shorter slice header; discarding the return
// value leaves the caller's slice pointing at zeroed tail elements (causing nil AST panics!).
func sliceDeleteResultIgnored(u *unit, s *ast.ExprStmt) bool {
	c, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok {
		return false
	}
	return u.named(c,
		"slices.Delete", "slices.DeleteFunc",
		"slices.Compact", "slices.CompactFunc",
		"slices.Clip", "slices.Grow",
		"slices.Insert", "slices.Replace",
		"slices.Concat", "slices.Clone",
	)
}

func (u *unit) importsPkg(path string) bool {
	quoted := `"` + path + `"`
	for _, f := range u.files {
		for _, imp := range f.Imports {
			if imp.Path.Value == quoted {
				return true
			}
		}
	}
	return false
}

// genericRTFunctions are TypeStrict runtime functions frequently called with explicit
// Go generic type arguments (`rt.Ok[T](...)`, `rt.ListOf[T](...)`, `rt.Filled[T](...)`).
var genericRTFunctions = map[string]bool{
	"Ok":          true,
	"Err":         true,
	"Some":        true,
	"None":        true,
	"ListOf":      true,
	"Filled":      true,
	"NewDict":     true,
	"ZipWith":     true,
	"Zip":         true,
	"Generate":    true,
	"FlatMap":     true,
	"Map":         true,
	"Fold":        true,
	"SortedOwned": true,
}

// genericFunWithoutIndexUnwrap reports Go AST passes (`go/ast`) that type-assert
// `call.Fun.(*ast.SelectorExpr)` to match generic functions (`rt.Ok[T]`, `rt.ListOf[T]`,
// `rt.Filled[T]`, `rt.ZipWith[A,B,C]`, etc.) without unwrapping `*ast.IndexExpr` and
// `*ast.IndexListExpr`.
//
// Wave 9/10 `lang/refine` lesson: explicitly instantiated generic calls wrap the
// SelectorExpr inside `*ast.IndexExpr` (1 type arg) or `*ast.IndexListExpr` (2+ type args).
// Asserting `call.Fun.(*ast.SelectorExpr)` directly silently misses every generic call!
func genericFunWithoutIndexUnwrap(u *unit, ta *ast.TypeAssertExpr) bool {
	if !u.importsPkg("go/ast") || ta.Type == nil {
		return false
	}
	if typeName(u.typeOf(ta.Type)) != "ast.SelectorExpr" {
		return false
	}
	funSel, ok := ast.Unparen(ta.X).(*ast.SelectorExpr)
	if !ok || funSel.Sel.Name != "Fun" || typeName(u.typeOf(funSel.X)) != "ast.CallExpr" {
		return false
	}
	enc := u.function(ta)
	if enc == nil {
		return false
	}
	// If the enclosing function already handles IndexExpr/IndexListExpr, it's safe.
	if contains(enc, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.TypeAssertExpr:
			if x.Type != nil {
				tn := typeName(u.typeOf(x.Type))
				return tn == "ast.IndexExpr" || tn == "ast.IndexListExpr"
			}
		case *ast.CaseClause:
			for _, e := range x.List {
				tn := typeName(u.typeOf(e))
				if tn == "ast.IndexExpr" || tn == "ast.IndexListExpr" {
					return true
				}
			}
		}
		return false
	}) {
		return false
	}
	// Check if the SelectorExpr variable produced by `ta` compares `.Sel.Name` against
	// any known generic function name.
	var selObj types.Object
	if a, ok := u.parent[ta].(*ast.AssignStmt); ok && len(a.Lhs) >= 1 && len(a.Rhs) == 1 && a.Rhs[0] == ast.Expr(ta) {
		selObj = u.object(a.Lhs[0])
	}
	if selObj == nil {
		return false
	}
	return contains(enc, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BinaryExpr:
			if x.Op == token.EQL || x.Op == token.NEQ {
				if isSelNameOf(u, x.X, selObj) {
					return isStringInSet(x.Y, genericRTFunctions)
				}
				if isSelNameOf(u, x.Y, selObj) {
					return isStringInSet(x.X, genericRTFunctions)
				}
			}
		case *ast.SwitchStmt:
			if isSelNameOf(u, x.Tag, selObj) && x.Body != nil {
				for _, st := range x.Body.List {
					if cc, ok := st.(*ast.CaseClause); ok {
						for _, e := range cc.List {
							if isStringInSet(e, genericRTFunctions) {
								return true
							}
						}
					}
				}
			}
		}
		return false
	})
}

func isSelNameOf(u *unit, e ast.Expr, selObj types.Object) bool {
	s1, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok || s1.Sel.Name != "Name" {
		return false
	}
	s2, ok := ast.Unparen(s1.X).(*ast.SelectorExpr)
	if !ok || s2.Sel.Name != "Sel" {
		return false
	}
	return u.object(s2.X) == selObj
}

func isStringInSet(e ast.Expr, set map[string]bool) bool {
	lit, ok := ast.Unparen(e).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	s, err := strconv.Unquote(lit.Value)
	return err == nil && set[s]
}

// ambiguousContainerMethods are method names shared across distinct TypeStrict container
// types (`Bytes.Concat` vs `List.Concat`, `Dict.Set` vs `List.Set`, `Bytes.Slice` vs
// `List.Slice`, `Dict.Remove` vs `Set.Remove`).
var ambiguousContainerMethods = map[string]bool{
	"Concat": true,
	"Set":    true,
	"Remove": true,
	"Slice":  true,
}

// sharedMethodNameUntyped reports Go AST passes (`go/ast`) that match an ambiguous method
// name (`Concat`, `Set`, `Remove`, `Slice`) on an `*ast.SelectorExpr` without checking the
// receiver's type (`TypeOf`, `Selections`, `isList`, `isDict`, `isBytes`, `library`).
//
// Wave 10 `sha512.word64be` lesson: matching `sel.Sel.Name == "Concat"` without checking
// `r.isList(sel.X)` misclassified `Bytes.Concat` as a mutating `List.Concat`!
func sharedMethodNameUntyped(u *unit, n ast.Node) bool {
	if !u.importsPkg("go/ast") {
		return false
	}
	var selExpr ast.Expr
	switch x := n.(type) {
	case *ast.BinaryExpr:
		if x.Op != token.EQL {
			return false
		}
		if s := selectorOfSelName(u, x.X); s != nil && isStringInSet(x.Y, ambiguousContainerMethods) {
			selExpr = s
		} else if s := selectorOfSelName(u, x.Y); s != nil && isStringInSet(x.X, ambiguousContainerMethods) {
			selExpr = s
		} else {
			return false
		}
	case *ast.SwitchStmt:
		s := selectorOfSelName(u, x.Tag)
		if s == nil || x.Body == nil {
			return false
		}
		matched := false
		for _, st := range x.Body.List {
			if cc, ok := st.(*ast.CaseClause); ok {
				for _, e := range cc.List {
					if isStringInSet(e, ambiguousContainerMethods) {
						matched = true
					}
				}
			}
		}
		if !matched {
			return false
		}
		selExpr = s
	default:
		return false
	}
	_ = selExpr
	enc := u.function(n)
	if enc == nil {
		return false
	}
	// If the enclosing function checks types, library names, or package selectors (e.g. `rt.`),
	// it is type-guarded and safe.
	if contains(enc, func(m ast.Node) bool {
		switch y := m.(type) {
		case *ast.SelectorExpr:
			name := y.Sel.Name
			low := strings.ToLower(name)
			if name == "TypeOf" || name == "Types" || name == "Selections" || name == "Uses" || name == "ObjectOf" ||
				strings.Contains(low, "list") || strings.Contains(low, "dict") || strings.Contains(low, "bytes") ||
				strings.Contains(low, "type") || name == "named" || name == "called" || name == "library" {
				return true
			}
		case *ast.Ident:
			low := strings.ToLower(y.Name)
			if y.Name == "library" || strings.HasPrefix(low, "islist") || strings.HasPrefix(low, "isdict") || strings.HasPrefix(low, "isbytes") {
				return true
			}
		case *ast.BasicLit:
			if y.Kind == token.STRING && y.Value == `"rt"` {
				return true
			}
		}
		return false
	}) {
		return false
	}
	return true
}

// selectorOfSelName returns `sel` if e is `sel.Sel.Name` where `sel` has type `*ast.SelectorExpr`.
func selectorOfSelName(u *unit, e ast.Expr) ast.Expr {
	s1, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok || s1.Sel.Name != "Name" {
		return nil
	}
	s2, ok := ast.Unparen(s1.X).(*ast.SelectorExpr)
	if !ok || s2.Sel.Name != "Sel" {
		return nil
	}
	if typeName(u.typeOf(s2.X)) == "ast.SelectorExpr" {
		return s2.X
	}
	return nil
}

// profileGCBeforeStopCPU reports `runtime.GC()` or `pprof.WriteHeapProfile(...)` that
// executes BEFORE `pprof.StopCPUProfile()` in the same function (either sequentially in a
// block or via LIFO `defer` ordering where `defer runtime.GC()` is registered after
// `defer pprof.StopCPUProfile()`).
//
// Wave 6/7 `lang/rt/effects.go` lesson: running `runtime.GC()` or writing a heap profile
// while the CPU profiler is still active pollutes CPU profiles with forced stop-the-world GC
// and heap-dump stack frames.
func profileGCBeforeStopCPU(u *unit, c *ast.CallExpr) bool {
	if !u.named(c, "runtime.GC", "pprof.WriteHeapProfile") {
		return false
	}
	enc := u.function(c)
	if enc == nil {
		return false
	}
	// Check if c is inside a defer statement of an outer function, or directly in enc.
	cDefer := enclosingDefer(u, c)
	// Walk the same function (or outer function if c is inside `defer func() { ... }()`)
	// to find `pprof.StopCPUProfile()`.
	scope := enc
	if lit, isLit := enc.(*ast.FuncLit); isLit {
		if call, ok := u.parent[lit].(*ast.CallExpr); ok {
			if d, ok := u.parent[call].(*ast.DeferStmt); ok && d.Call == call {
				cDefer = d
				if outer := u.function(d); outer != nil {
					scope = outer
				}
			}
		}
	}
	bad := false
	ast.Inspect(scope, func(n ast.Node) bool {
		if bad || n == nil {
			return false
		}
		stop, ok := n.(*ast.CallExpr)
		if !ok || !u.named(stop, "pprof.StopCPUProfile") {
			return true
		}
		stopDefer := enclosingDefer(u, stop)
		switch {
		case cDefer == nil && stopDefer == nil:
			// Both non-deferred in the same function: GC before StopCPUProfile is wrong.
			if u.function(stop) == u.function(c) && c.Pos() < stop.Pos() {
				bad = true
			}
		case cDefer != nil && stopDefer != nil:
			if cDefer == stopDefer {
				// Inside the same deferred func literal: sequential order applies.
				if c.Pos() < stop.Pos() {
					bad = true
				}
			} else if u.function(cDefer) == u.function(stopDefer) {
				// Distinct defers in the same function: LIFO order means later defer runs FIRST!
				if stopDefer.Pos() < cDefer.Pos() {
					bad = true
				}
			}
		case cDefer == nil && stopDefer != nil:
			// `defer pprof.StopCPUProfile()` runs at function exit, AFTER non-deferred `runtime.GC()`!
			if u.function(stopDefer) == u.function(c) {
				bad = true
			}
		}
		return !bad
	})
	return bad
}

func enclosingDefer(u *unit, n ast.Node) *ast.DeferStmt {
	for p := u.parent[n]; p != nil; p = u.parent[p] {
		if d, ok := p.(*ast.DeferStmt); ok {
			return d
		}
		if _, isDecl := p.(*ast.FuncDecl); isDecl {
			return nil
		}
	}
	return nil
}

// isFatGenericEffectStruct reports a generic struct type that combines BOTH a `func(...)`
// field AND a generic type-parameter field by value (`type IO[A any] struct { run func(...); val A }`).
//
// Wave 10 reverted `rt.IO[A]` experiment lesson: turning lean 8-byte `type IO[A any] func(Env) (A, any)`
// into a value struct holding `val A` caused `async_fs` to regress +35% wall time and +44% heap
// because every closure capture and monadic bind copied `A` by value!
func isFatGenericEffectStruct(u *unit, ts *ast.TypeSpec) bool {
	if ts.Assign.IsValid() || ts.TypeParams == nil || len(ts.TypeParams.List) == 0 {
		return false
	}
	tn, ok := u.info.Defs[ts.Name].(*types.TypeName)
	if !ok {
		return false
	}
	named, ok := tn.Type().(*types.Named)
	if !ok {
		return false
	}
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	hasFuncField, hasValueTypeParam := false, false
	for i := range st.NumFields() {
		ft := types.Unalias(st.Field(i).Type())
		if _, isSig := ft.Underlying().(*types.Signature); isSig {
			hasFuncField = true
		}
		if _, isTP := ft.(*types.TypeParam); isTP {
			hasValueTypeParam = true
		}
	}
	return hasFuncField && hasValueTypeParam
}

// iterPullInPipeline reports `iter.Pull` / `iter.Pull2` coroutine pullers.
//
// Wave 9 `lang/rt/stream.go` lesson: replacing `iter.Pull` with direct pull cursors cut
// `stream_pipeline_fusion` from 72.7 ms -> 38.8 ms (-47%) and `lazy_collections` heap from
// 41.6 MB -> 19.9 MB (-52%) by eliminating ~33% CPU `runtime.coroswitch` overhead.
func iterPullInPipeline(u *unit, c *ast.CallExpr) bool {
	return u.named(c, "iter.Pull", "iter.Pull2")
}

// hmacNewPerCall reports one-shot `hmac.New(...)` calls (either inside a loop or allocated,
// written, and finalized via `.Sum(...)` inside the same function without escaping).
//
// Wave 10 `lang/rt/bytes.go` `hmac_hkdf` lesson: `hmac.New(sha256.New, key)` allocates 5 heap
// objects per MAC; stack RFC-2104 `[64]byte` ipad/opad + `sha256.Sum256` cut `hmac_hkdf`
// heap from 86.9 MB -> 30.3 MB (-65%).
func hmacNewPerCall(u *unit, c *ast.CallExpr) bool {
	if !u.named(c, "hmac.New") {
		return false
	}
	if u.inLoop(c) {
		return true
	}
	// Check if the returned hash.Hash is finalized (`Sum`) in the same function and never returned.
	a, ok := u.parent[c].(*ast.AssignStmt)
	if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 || a.Rhs[0] != ast.Expr(c) {
		return false
	}
	o := u.object(a.Lhs[0])
	if o == nil {
		return false
	}
	calledSum, returned := false, false
	for _, id := range u.uses[o] {
		if sel, ok := u.parent[id].(*ast.SelectorExpr); ok && sel.X == id && sel.Sel.Name == "Sum" {
			calledSum = true
		}
		if ret, ok := u.parent[id].(*ast.ReturnStmt); ok && slices.Contains(ret.Results, ast.Expr(id)) {
			returned = true
		}
	}
	return calledSum && !returned
}

// bytesCopyForReadonlyHash reports passing `[]byte(s)` (for a non-constant `string` `s`)
// directly into read-only crypto/encoding APIs (`sha256.Sum256`, `sha512.Sum512`, `md5.Sum`,
// `hex.EncodeToString`, `base64.*.EncodeToString`), allocating a full copy of an immutable
// string on every call.
//
// Wave 9 `lang/rt/bytes.go` lesson: replacing `[]byte(b.s)` with read-only `bytesView(b.s)`
// (`unsafe.Slice(unsafe.StringData(s), len(s))`) or `io.WriteString` eliminates redundant copies.
func bytesCopyForReadonlyHash(u *unit, c *ast.CallExpr) bool {
	if !u.named(c,
		"sha256.Sum256", "sha256.Sum224",
		"sha512.Sum512", "sha512.Sum384",
		"md5.Sum", "sha1.Sum",
		"hex.EncodeToString",
		"base64.Encoding.EncodeToString",
	) {
		return false
	}
	for _, arg := range c.Args {
		conv, ok := ast.Unparen(arg).(*ast.CallExpr)
		if !ok || len(conv.Args) != 1 || !u.info.Types[conv.Fun].IsType() {
			continue
		}
		// Must be `[]byte(expr)` where `expr` is a non-constant `string`.
		sl, ok := u.typeOf(conv).Underlying().(*types.Slice)
		if !ok {
			continue
		}
		elem, ok := sl.Elem().Underlying().(*types.Basic)
		if !ok || elem.Kind() != types.Byte {
			continue
		}
		if u.is(conv.Args[0], types.IsString) && u.value(conv.Args[0]) == nil {
			return true
		}
	}
	return false
}

func init() {
	on("bug", "partial-copy", "a copy made field by field leaves a field out: copy the whole value, then change what differs", partialCopy)
	on("bug", "first-of-map", "which entry a map gives first changes from run to run: sort the keys, or make the match unique", firstOfMap)

	// Wave 1-10 TypeStrict compiler, refiner, runtime, and profiling lessons:
	on("bug", "eval-order-slice-vs-owned-call",
		"Go evaluates *Owned method calls before slice indexing in the same statement/call: read xs.Items[i] on a prior line",
		evalOrderSliceVsOwnedCall)
	on("bug", "recover-not-in-defer",
		"recover() only catches panics when called directly inside a deferred function (never `defer recover()` or synchronous calls)",
		recoverNotInDefer)
	on("bug", "slice-delete-result-ignored",
		"slices.Delete/Compact/Insert return a new slice header and zero tail elements: assign the result back",
		sliceDeleteResultIgnored)
	on("bug", "generic-fun-without-index-unwrap",
		"asserting call.Fun.(*ast.SelectorExpr) misses generic calls (IndexExpr/IndexListExpr) like rt.Ok[T] and rt.ListOf[T]",
		genericFunWithoutIndexUnwrap)
	on("bug", "shared-method-name-untyped",
		"matching SelectorExpr.Sel.Name for Concat/Set/Remove/Slice without checking receiver type conflates List/Dict/Bytes",
		sharedMethodNameUntyped)
	on("bug", "profile-gc-before-stop-cpu",
		"runtime.GC/WriteHeapProfile runs before pprof.StopCPUProfile, polluting CPU profiles with forced GC frames",
		profileGCBeforeStopCPU)
	on("memory", "fat-generic-effect-struct",
		"generic struct holding both a func field and a generic T value copies T on every capture/bind: keep a lean func type or pointer",
		isFatGenericEffectStruct)
	on("memory", "iter-pull-in-pipeline",
		"iter.Pull spawns a coroutine stack with runtime.coroswitch per item: use a direct pull cursor or push loop on hot paths",
		iterPullInPipeline)
	on("memory", "hmac-new-per-call",
		"one-shot hmac.New allocates 5 heap objects per call: use stack RFC-2104 ipad/opad with sha256.Sum256 or pool",
		hmacNewPerCall)
	on("memory", "bytes-copy-for-readonly-hash",
		"[]byte(str) passed to a read-only hash or hex/base64 encoder copies the entire immutable string",
		bytesCopyForReadonlyHash)
}
