// Proof-based Bounds-Check Elimination & Direct Slice Indexing (`fastIndex`).
//
// `List.At(i)` is the #1 user/runtime CPU hotspot across tight numerical and crypto loops
// (`navier`, `crypto_aes`, `crypto_sha1`, `sha256`, `quicksort`, `bitset`, `math_cordic`,
// `nsieve`, `morph_3d`). Even when Go inlines `List.At`, the explicit `if uint64(i) >=
// uint64(len(l.Items)) { panic(indexOutOfRange) }` + `directWrites`'s `if uint64(i__dw) < ...`
// prevent Go's SSA BCE from hoisting checks out of loops.
//
// `fastIndex` combines two 100%-sound whole-program analyses:
//  1. Exact minimum-length inference (`inferListLengths`) for List globals, locals,
//     parameters, return values, and struct fields across `rt.Filled(N, ...)`,
//     `rt.Generate(N, ...)`, `rt.ListOf(...)`, and length-preserving operations (`Set`,
//     `SetOwned`, `Swap`, `SwapOwned`, `Update`, `UpdateOwned`, `Reverse*`, `Clone`, `Map`).
//  2. Path-sensitive integer intervals (reusing `arithState`) plus relational length facts
//     (`v < xs.Len()`, `v <= xs.Len()`, propagated across `hi := xs.Len() - 1`, `size <= xs.Len()`,
//     and interprocedural call sites like `quicksort.partition` / `quicksort.sift`).
//
// Whenever `0 <= idx && idx < len(xs.Items)` is mathematically proven:
//   - `xs.At(idx)` is lowered directly to `xs.Items[idx]`.
//   - `directWrites` guards `if uint64(idx) < uint64(len(xs.Items)) { xs.Items[idx] = v }`
//     (and `Swap` double guards) are simplified to unconditional `xs.Items[idx] = v`.
//   - Before any `for` loop with a loop-invariant known-length list `xs` accessed up to
//     proven `maxConstIdx < minLen[xs]`, a trap-free Go SSA BCE hint `_ = xs.Items[maxConstIdx]`
//     is emitted once at loop entry so Go's SSA compiler deletes inner-loop bounds checks.
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"math"
	"slices"
	"strconv"
)

// lenTop is the optimistic top of the minimum-length GFP lattice (unconstrained until
// intersected with concrete sources; any entry still equal to lenTop after convergence
// is finalized to 0).
const lenTop int64 = math.MaxInt64

// fastIndex lowers proven in-bounds `xs.At(idx)` and `directWrites` guards to direct
// `xs.Items[idx]` accesses, and inserts trap-free SSA BCE hints before constant-range loops.
func (r *refiner) fastIndex(file *ast.File) {
	addressed := map[types.Object]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.AND {
			if o := r.object(u.X); o != nil {
				addressed[o] = true
			}
		}
		return true
	})
	st := &arithState{
		r:           r,
		addressed:   addressed,
		computed:    map[ast.Expr]intInterval{},
		retBounds:   map[types.Object]intInterval{},
		retDelta:    map[types.Object]accDelta{},
		fieldBounds: map[*types.Struct]map[string]intInterval{},
	}
	paramBounds, sticky := st.prepareWholeProgramBounds(file)

	hasRT := false
	for _, imp := range file.Imports {
		if imp.Path != nil && imp.Path.Value == `"lang/rt"` {
			hasRT = true
			break
		}
	}

	b := &bceState{
		r:               r,
		st:              st,
		hasRT:           hasRT,
		paramBounds:     paramBounds,
		sticky:          sticky,
		minLen:          map[types.Object]int64{},
		retMinLen:       map[*ast.FuncDecl]int64{},
		fieldMinLen:     map[*types.Struct]map[string]int64{},
		paramLtLen:      map[*ast.FuncDecl]map[types.Object]map[types.Object]bool{},
		paramLeLen:      map[*ast.FuncDecl]map[types.Object]map[types.Object]bool{},
		byObj:           map[types.Object]*ast.FuncDecl{},
		paramsOf:        map[*ast.FuncDecl][]types.Object{},
		opaque:          map[*ast.FuncDecl]bool{},
		retSameLenParam: map[*ast.FuncDecl]int{},
	}
	b.indexFunctions(file)
	b.inferSameLenReturns(file)
	b.inferListLengths(file)
	b.inferRelationalParams(file)

	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		env := rangeEnv{}
		if initEnv, ok := paramBounds[fn]; ok {
			maps.Copy(env, initEnv)
		}
		st.loopSticky = sticky[fn]
		b.curParams = map[types.Object]bool{}
		for _, p := range b.paramsOf[fn] {
			if p != nil {
				b.curParams[p] = true
			}
		}
		rel := newRelEnv()
		if lt, ok := b.paramLtLen[fn]; ok {
			for k, vs := range lt {
				rel.lt[k] = maps.Clone(vs)
			}
		}
		if le, ok := b.paramLeLen[fn]; ok {
			for k, vs := range le {
				rel.le[k] = maps.Clone(vs)
			}
		}
		// Seed local minLen from whole-program globals + parameters of fn.
		localMin := maps.Clone(b.minLen)
		fn.Body.List = b.walkStmts(fn.Body.List, env, rel, localMin)
		b.emitNonLoopBCEHints(fn, env, localMin)
	}
}

type bceState struct {
	r               *refiner
	st              *arithState
	hasRT           bool
	curParams       map[types.Object]bool
	paramBounds     map[*ast.FuncDecl]rangeEnv
	sticky          map[*ast.FuncDecl]map[types.Object]intInterval
	minLen          map[types.Object]int64
	retMinLen       map[*ast.FuncDecl]int64
	fieldMinLen     map[*types.Struct]map[string]int64
	paramLtLen      map[*ast.FuncDecl]map[types.Object]map[types.Object]bool
	paramLeLen      map[*ast.FuncDecl]map[types.Object]map[types.Object]bool
	byObj           map[types.Object]*ast.FuncDecl
	paramsOf        map[*ast.FuncDecl][]types.Object
	opaque          map[*ast.FuncDecl]bool
	retSameLenParam map[*ast.FuncDecl]int // fn -> param index whose List length is never shrunk in return value
}

type relEnv struct {
	lt map[types.Object]map[types.Object]bool // intVar -> set of listVars where intVar < len(listVar)
	le map[types.Object]map[types.Object]bool // intVar -> set of listVars where intVar <= len(listVar)
	// ltVar/leVar track variable-to-variable inequalities (`a < b`, `a <= b`) so `left = 2*i + 1`
	// and `right = left + 1` automatically deduce `i < len(a)` and `t2 < len(a)` when `left < size`
	// or `right < size` holds (`quicksort.sift`).
	ltVar map[types.Object]map[types.Object]bool // a -> {b | a < b}
	leVar map[types.Object]map[types.Object]bool // a -> {b | a <= b}
	// listAlias maps `a -> x` when `a` was assigned from `x` (same length).
	listAlias map[types.Object]types.Object
}

func newRelEnv() *relEnv {
	return &relEnv{
		lt:        map[types.Object]map[types.Object]bool{},
		le:        map[types.Object]map[types.Object]bool{},
		ltVar:     map[types.Object]map[types.Object]bool{},
		leVar:     map[types.Object]map[types.Object]bool{},
		listAlias: map[types.Object]types.Object{},
	}
}

func (re *relEnv) clone() *relEnv {
	out := newRelEnv()
	for k, vs := range re.lt {
		out.lt[k] = maps.Clone(vs)
	}
	for k, vs := range re.le {
		out.le[k] = maps.Clone(vs)
	}
	for k, vs := range re.ltVar {
		out.ltVar[k] = maps.Clone(vs)
	}
	for k, vs := range re.leVar {
		out.leVar[k] = maps.Clone(vs)
	}
	maps.Copy(out.listAlias, re.listAlias)
	return out
}

func (re *relEnv) addLtVar(a, b types.Object) {
	if a == nil || b == nil || a == b {
		return
	}
	if re.ltVar[a] == nil {
		re.ltVar[a] = map[types.Object]bool{}
	}
	re.ltVar[a][b] = true
	re.addLeVar(a, b)
	// Transitivity: if `u <= a` and `a < b`, then `u < b`.
	for u, bs := range re.leVar {
		if u != b && bs[a] {
			if re.ltVar[u] == nil {
				re.ltVar[u] = map[types.Object]bool{}
			}
			re.ltVar[u][b] = true
			if re.leVar[u] == nil {
				re.leVar[u] = map[types.Object]bool{}
			}
			re.leVar[u][b] = true
		}
	}
	// If `b <= len(lv)`, then `a < b <= len(lv)` -> `a < len(lv)`.
	for lv := range re.le[b] {
		re.addLt(a, lv)
	}
}

func (re *relEnv) addLeVar(a, b types.Object) {
	if a == nil || b == nil || a == b {
		return
	}
	if re.leVar[a] == nil {
		re.leVar[a] = map[types.Object]bool{}
	}
	re.leVar[a][b] = true
	for lv := range re.lt[b] {
		re.addLt(a, lv)
	}
	for lv := range re.le[b] {
		re.addLe(a, lv)
	}
}

func (re *relEnv) addLt(iv, lv types.Object) {
	if re.lt[iv] == nil {
		re.lt[iv] = map[types.Object]bool{}
	}
	already := re.lt[iv][lv]
	re.lt[iv][lv] = true
	re.addLe(iv, lv)
	if orig := re.listAlias[lv]; orig != nil {
		re.lt[iv][orig] = true
		re.addLe(iv, orig)
	}
	if !already {
		// Propagate downward: any `u <= iv` also satisfies `u < lv`!
		for u, bs := range re.leVar {
			if bs[iv] {
				re.addLt(u, lv)
			}
		}
	}
}

func (re *relEnv) addLe(iv, lv types.Object) {
	if re.le[iv] == nil {
		re.le[iv] = map[types.Object]bool{}
	}
	already := re.le[iv][lv]
	re.le[iv][lv] = true
	if orig := re.listAlias[lv]; orig != nil {
		re.le[iv][orig] = true
	}
	if !already {
		// Propagate downward: any `u < iv` satisfies `u < lv`, and `u <= iv` satisfies `u <= lv`.
		for u, bs := range re.ltVar {
			if bs[iv] {
				re.addLt(u, lv)
			}
		}
		for u, bs := range re.leVar {
			if bs[iv] {
				re.addLe(u, lv)
			}
		}
	}
}

func (re *relEnv) isLt(iv, lv types.Object) bool {
	if re.lt[iv][lv] {
		return true
	}
	if orig := re.listAlias[lv]; orig != nil && re.lt[iv][orig] {
		return true
	}
	return false
}

func (re *relEnv) isLe(iv, lv types.Object) bool {
	if re.le[iv][lv] {
		return true
	}
	if orig := re.listAlias[lv]; orig != nil && re.le[iv][orig] {
		return true
	}
	return false
}

func (re *relEnv) dropInt(iv types.Object) {
	delete(re.lt, iv)
	delete(re.le, iv)
	delete(re.ltVar, iv)
	delete(re.leVar, iv)
	for _, m := range re.ltVar {
		delete(m, iv)
	}
	for _, m := range re.leVar {
		delete(m, iv)
	}
}

func (re *relEnv) dropList(lv types.Object) {
	delete(re.listAlias, lv)
	for _, m := range re.lt {
		delete(m, lv)
	}
	for _, m := range re.le {
		delete(m, lv)
	}
	for a, orig := range re.listAlias {
		if orig == lv {
			delete(re.listAlias, a)
		}
	}
}

func (b *bceState) indexFunctions(file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Name.Name == "main" || fn.Name.Name == "init" {
			continue
		}
		fnObj := b.r.info.Defs[fn.Name]
		if fnObj == nil {
			continue
		}
		b.byObj[fnObj] = fn
		for _, field := range fn.Type.Params.List {
			if len(field.Names) == 0 {
				b.paramsOf[fn] = append(b.paramsOf[fn], nil)
			}
			for _, nm := range field.Names {
				b.paramsOf[fn] = append(b.paramsOf[fn], b.r.info.Defs[nm])
			}
		}
	}
	calledIdent := map[*ast.Ident]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			fun := ast.Unparen(c.Fun)
			if ix, ok := fun.(*ast.IndexExpr); ok {
				fun = ix.X
			} else if ix, ok := fun.(*ast.IndexListExpr); ok {
				fun = ix.X
			}
			if id, ok := fun.(*ast.Ident); ok {
				calledIdent[id] = true
			}
		}
		return true
	})
	for id, obj := range b.r.info.Uses {
		if fn := b.byObj[obj]; fn != nil && !calledIdent[id] {
			b.opaque[fn] = true
		}
	}
}

// lengthPreservingListOp reports methods on rt.List[T] whose return value always has len >= receiver's len.
var lengthPreservingListOp = map[string]bool{
	"Set":                   true,
	"SetOwned":              true,
	"Swap":                  true,
	"SwapOwned":             true,
	"Update":                true,
	"UpdateOwned":           true,
	"Reverse":               true,
	"ReverseOwned":          true,
	"ReversePrefix":         true,
	"ReversePrefixOwned":    true,
	"RotateLeftPrefix":      true,
	"RotateLeftPrefixOwned": true,
	"Clone":                 true,
	"Map":                   true,
	"SortBy":                true,
	"SortByOwned":           true,
	"SortedNumbers":         true,
	"SortedOwned":           true,
	"Append":                true,
	"AppendOwned":           true,
	"Concat":                true,
	"ConcatOwned":           true,
	"InsertAt":              true,
	"InsertAtOwned":         true,
}

// exprMinLen returns the proven minimum length (>= 0, or lenTop while optimistic GFP is
// running on an unseen param/return/field) of List expression `e` under `localMin`.
func (b *bceState) exprMinLen(e ast.Expr, localMin map[types.Object]int64) int64 {
	if e == nil {
		return 0
	}
	e = ast.Unparen(e)
	if !library(b.r.info.TypeOf(e), "List") {
		return 0
	}
	switch x := e.(type) {
	case *ast.Ident:
		if o := b.r.info.Uses[x]; o != nil {
			if l, ok := localMin[o]; ok {
				return l
			}
		}
	case *ast.SelectorExpr:
		// Struct field selection `s.Field`: check whole-program `fieldMinLen`.
		if stT := b.r.info.TypeOf(x.X); stT != nil {
			if st, ok := types.Unalias(stT).Underlying().(*types.Struct); ok {
				if fm := b.fieldMinLen[st]; fm != nil {
					if l, exists := fm[x.Sel.Name]; exists {
						return l
					}
				}
			}
		}
	case *ast.CallExpr:
		fun := ast.Unparen(x.Fun)
		if ix, ok := fun.(*ast.IndexExpr); ok {
			fun = ast.Unparen(ix.X)
		} else if ix, ok := fun.(*ast.IndexListExpr); ok {
			fun = ast.Unparen(ix.X)
		}
		if sel, ok := fun.(*ast.SelectorExpr); ok {
			if pkg, okPkg := b.r.object(sel.X).(*types.PkgName); okPkg && pkg.Imported().Path() == "lang/rt" {
				switch sel.Sel.Name {
				case "Filled", "Generate":
					if len(x.Args) >= 1 {
						if s, _, neg, okC := b.st.constInt(x.Args[0]); okC && !neg && s > 0 {
							return s
						}
					}
				case "ListOf":
					if x.Ellipsis == token.NoPos && len(x.Args) > 0 {
						return int64(len(x.Args))
					}
				}
				return 0
			}
			if lengthPreservingListOp[sel.Sel.Name] && library(b.r.info.TypeOf(sel.X), "List") {
				return b.exprMinLen(sel.X, localMin)
			}
			return 0
		}
		if id, ok := fun.(*ast.Ident); ok {
			if callee := b.byObj[b.r.info.Uses[id]]; callee != nil {
				if l, ok := b.retMinLen[callee]; ok {
					return l
				}
			}
		}
	}
	return 0
}

// inferListLengths runs a whole-program fixed-point analysis computing proven minimum lengths
// of immutable globals, struct fields, top-level function parameters, and return values.
func (b *bceState) inferListLengths(file *ast.File) {
	// 1. Collect immutable single-write package-level List globals (var g = rt.ListOf(...) or setup init).
	globalWrites := map[types.Object]int{}
	addressed := b.st.addressed
	ast.Inspect(file, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok != token.DEFINE {
			for _, l := range a.Lhs {
				if o := b.r.object(l); o != nil {
					globalWrites[o]++
				}
			}
		}
		return true
	})
	for _, d := range file.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, sp := range gen.Specs {
			vs := sp.(*ast.ValueSpec)
			for i, nm := range vs.Names {
				obj := b.r.info.Defs[nm]
				if obj == nil || !library(obj.Type(), "List") || globalWrites[obj] > 0 || addressed[obj] {
					continue
				}
				if i < len(vs.Values) {
					if l := b.exprMinLen(vs.Values[i], b.minLen); l > 0 {
						b.minLen[obj] = l
					}
				}
			}
		}
	}
	if setup := findMainSetup(file); setup != nil {
		for _, s := range setup.List {
			a, ok := s.(*ast.AssignStmt)
			if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			obj := b.r.object(a.Lhs[0])
			if obj == nil || !library(obj.Type(), "List") || globalWrites[obj] != 1 || addressed[obj] {
				continue
			}
			if v, ok := obj.(*types.Var); !ok || v.Parent() != v.Pkg().Scope() {
				continue
			}
			if l := b.exprMinLen(a.Rhs[0], b.minLen); l > 0 {
				b.minLen[obj] = l
			}
		}
	}

	// Track structs that are ever zero-initialized (e.g. `var s S` with no value) -> fieldMinLen = 0.
	zeroStructs := map[*types.Struct]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if vs, ok := n.(*ast.ValueSpec); ok && len(vs.Values) == 0 {
			for _, nm := range vs.Names {
				if o := b.r.info.Defs[nm]; o != nil {
					if st, ok := types.Unalias(o.Type()).Underlying().(*types.Struct); ok {
						zeroStructs[st] = true
					}
				}
			}
		}
		if c, ok := n.(*ast.CallExpr); ok {
			if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok && id.Name == "new" && len(c.Args) == 1 {
				if t := b.r.info.TypeOf(c.Args[0]); t != nil {
					if st, ok := types.Unalias(t).Underlying().(*types.Struct); ok {
						zeroStructs[st] = true
					}
				}
			}
		}
		return true
	})

	// 2. Optimistic Greatest-Fixed-Point (GFP) propagation across function params, returns,
	// and struct fields so cyclic call graphs (`navier`: frames->frame->solve->sweep->solveRow->State,
	// `bitset`: sieve->mark->add->sieve) converge to their exact proven constant minimum length!
	for _, fn := range b.byObj {
		if b.opaque[fn] {
			continue
		}
		for _, p := range b.paramsOf[fn] {
			if p != nil && library(p.Type(), "List") {
				b.minLen[p] = lenTop
			}
		}
		if sig, ok := b.r.info.Defs[fn.Name].Type().(*types.Signature); ok && sig.Results().Len() == 1 && library(sig.Results().At(0).Type(), "List") {
			b.retMinLen[fn] = lenTop
		}
	}
	// Seed every struct's List fields to lenTop unless zero-initialized anywhere.
	for _, d := range file.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, sp := range gen.Specs {
			ts := sp.(*ast.TypeSpec)
			if obj := b.r.info.Defs[ts.Name]; obj != nil {
				if st, ok := types.Unalias(obj.Type()).Underlying().(*types.Struct); ok && !zeroStructs[st] {
					for f := range st.Fields() {
						if library(f.Type(), "List") {
							if b.fieldMinLen[st] == nil {
								b.fieldMinLen[st] = map[string]int64{}
							}
							b.fieldMinLen[st][f.Name()] = lenTop
						}
					}
				}
			}
		}
	}

	for round := 0; round < 10; round++ {
		changed := false
		nextParam := map[types.Object]int64{}
		hasParam := map[types.Object]bool{}
		nextRet := map[*ast.FuncDecl]int64{}
		hasRet := map[*ast.FuncDecl]bool{}
		nextField := map[*types.Struct]map[string]int64{}
		hasField := map[*types.Struct]map[string]bool{}

		recordField := func(st *types.Struct, name string, l int64) {
			if zeroStructs[st] {
				l = 0
			}
			if nextField[st] == nil {
				nextField[st] = map[string]int64{}
				hasField[st] = map[string]bool{}
			}
			if !hasField[st][name] {
				hasField[st][name] = true
				nextField[st][name] = l
			} else if l < nextField[st][name] {
				nextField[st][name] = l
			}
		}

		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			fnObj := b.r.info.Defs[fn.Name]
			localMin := maps.Clone(b.minLen)
			// Propagate local definitions inside fn (single forward pass; drop on unknown reassignment).
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.AssignStmt:
					if len(x.Lhs) == len(x.Rhs) {
						for i, l := range x.Lhs {
							if o := b.r.object(l); o != nil && library(o.Type(), "List") {
								val := b.exprMinLen(x.Rhs[i], localMin)
								if x.Tok == token.DEFINE {
									localMin[o] = val
								} else if cur, exists := localMin[o]; exists {
									localMin[o] = min(cur, val)
								} else {
									localMin[o] = val
								}
							}
						}
					} else {
						for _, l := range x.Lhs {
							if o := b.r.object(l); o != nil {
								localMin[o] = 0
							}
						}
					}
				case *ast.ValueSpec:
					for i, nm := range x.Names {
						if o := b.r.info.Defs[nm]; o != nil && library(o.Type(), "List") {
							if i < len(x.Values) {
								localMin[o] = b.exprMinLen(x.Values[i], localMin)
							} else {
								// Uninitialized `var t1 List[T]` populated in an `if`/`else`:
								// start at lenTop so `if ... { t1 = a } else { t1 = b }` intersects cleanly!
								localMin[o] = lenTop
							}
						}
					}
				}
				return true
			})

			// Scan CompositeLits, Calls, and Returns inside fn using localMin.
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CompositeLit:
					if ct := b.r.info.TypeOf(x); ct != nil {
						if st, ok := types.Unalias(ct).Underlying().(*types.Struct); ok {
							provided := map[string]bool{}
							for idx, el := range x.Elts {
								if kv, isKV := el.(*ast.KeyValueExpr); isKV {
									if kId, okK := kv.Key.(*ast.Ident); okK {
										provided[kId.Name] = true
										if library(b.r.info.TypeOf(kv.Value), "List") {
											recordField(st, kId.Name, b.exprMinLen(kv.Value, localMin))
										}
									}
								} else if idx < st.NumFields() {
									f := st.Field(idx)
									provided[f.Name()] = true
									if library(f.Type(), "List") {
										recordField(st, f.Name(), b.exprMinLen(el, localMin))
									}
								}
							}
							for f := range st.Fields() {
								if library(f.Type(), "List") && !provided[f.Name()] {
									recordField(st, f.Name(), 0)
								}
							}
						}
					}
				case *ast.CallExpr:
					fun := ast.Unparen(x.Fun)
					if ix, ok := fun.(*ast.IndexExpr); ok {
						fun = ast.Unparen(ix.X)
					} else if ix, ok := fun.(*ast.IndexListExpr); ok {
						fun = ast.Unparen(ix.X)
					}
					if id, ok := fun.(*ast.Ident); ok {
						callee := b.byObj[b.r.info.Uses[id]]
						if callee != nil && !b.opaque[callee] {
							params := b.paramsOf[callee]
							for ai, arg := range x.Args {
								if ai >= len(params) || params[ai] == nil || !library(params[ai].Type(), "List") {
									continue
								}
								p := params[ai]
								if callee == fn && b.r.object(arg) == p {
									continue
								}
								l := b.exprMinLen(arg, localMin)
								if !hasParam[p] {
									hasParam[p] = true
									nextParam[p] = l
								} else if l < nextParam[p] {
									nextParam[p] = l
								}
							}
						}
					}
				case *ast.ReturnStmt:
					if len(x.Results) == 1 && fnObj != nil && b.byObj[fnObj] == fn {
						if library(b.r.info.TypeOf(x.Results[0]), "List") {
							if c, isC := ast.Unparen(x.Results[0]).(*ast.CallExpr); isC && b.r.object(c.Fun) == fnObj {
								return true
							}
							l := b.exprMinLen(x.Results[0], localMin)
							if !hasRet[fn] {
								hasRet[fn] = true
								nextRet[fn] = l
							} else if l < nextRet[fn] {
								nextRet[fn] = l
							}
						}
					}
				}
				return true
			})
		}

		// Commit updates (monotonically shrinking from lenTop toward concrete min or 0).
		for p, l := range nextParam {
			if !hasParam[p] {
				continue
			}
			if cur, exists := b.minLen[p]; !exists || l < cur {
				b.minLen[p] = l
				changed = true
			}
		}
		for fn, l := range nextRet {
			if !hasRet[fn] {
				continue
			}
			if cur, exists := b.retMinLen[fn]; !exists || l < cur {
				b.retMinLen[fn] = l
				changed = true
			}
		}
		for st, fm := range nextField {
			if b.fieldMinLen[st] == nil {
				b.fieldMinLen[st] = map[string]int64{}
			}
			for fName, l := range fm {
				if cur, exists := b.fieldMinLen[st][fName]; !exists || l < cur {
					b.fieldMinLen[st][fName] = l
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}

	// Finalize: any entry still equal to lenTop (uncalled function or unconstructed struct) becomes 0!
	for p, l := range b.minLen {
		if l == lenTop {
			delete(b.minLen, p)
		}
	}
	for fn, l := range b.retMinLen {
		if l == lenTop {
			delete(b.retMinLen, fn)
		}
	}
	for st, fm := range b.fieldMinLen {
		for fName, l := range fm {
			if l == lenTop {
				delete(fm, fName)
			}
		}
		if len(fm) == 0 {
			delete(b.fieldMinLen, st)
		}
	}

	// Soundness safeguard: invalidate any function parameter that is reassigned to a non-length-preserving expression.
	for _, fn := range b.byObj {
		paramSet := map[types.Object]bool{}
		for _, p := range b.paramsOf[fn] {
			if p != nil && b.minLen[p] > 0 {
				paramSet[p] = true
			}
		}
		if len(paramSet) == 0 {
			continue
		}
		aliasOf := map[types.Object]types.Object{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				if src := b.r.object(a.Rhs[0]); paramSet[src] {
					if dst := b.r.object(a.Lhs[0]); dst != nil {
						aliasOf[dst] = src
					}
				}
			}
			return true
		})
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			a, ok := n.(*ast.AssignStmt)
			if !ok || a.Tok == token.DEFINE {
				return true
			}
			for i, l := range a.Lhs {
				p := b.r.object(l)
				if !paramSet[p] {
					continue
				}
				if len(a.Lhs) != len(a.Rhs) || !b.preservesParamLen(a.Rhs[i], p, aliasOf) {
					delete(b.minLen, p)
				}
			}
			return true
		})
	}
}

func (b *bceState) preservesParamLen(e ast.Expr, p types.Object, aliasOf map[types.Object]types.Object) bool {
	e = ast.Unparen(e)
	if o := b.r.object(e); o == p || aliasOf[o] == p {
		return true
	}
	if c, ok := e.(*ast.CallExpr); ok {
		if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && lengthPreservingListOp[sel.Sel.Name] {
			return b.preservesParamLen(sel.X, p, aliasOf)
		}
		if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok {
			if callee := b.byObj[b.r.info.Uses[id]]; callee != nil {
				if pIdx, okP := b.retSameLenParam[callee]; okP && pIdx < len(c.Args) {
					return b.preservesParamLen(c.Args[pIdx], p, aliasOf)
				}
			}
		}
	}
	return false
}

type relPair struct{ iv, lv int }

// inferSameLenReturns identifies top-level List-returning functions whose return value always
// has `len(ret) >= len(params[pIdx])` (e.g. `sift`, `heapify`, `drain`, `partition`, `fill`).
// Used by relational BCE to see through `a__ = sift(a__.SwapOwned(...), ...)` and
// `drain(heapify(a, ...), size - 1)`.
func (b *bceState) inferSameLenReturns(file *ast.File) {
	for round := 0; round < 4; round++ {
		changed := false
		for _, fn := range b.byObj {
			if _, already := b.retSameLenParam[fn]; already {
				continue
			}
			sig, ok := b.r.info.Defs[fn.Name].Type().(*types.Signature)
			if !ok || sig.Results().Len() != 1 || !library(sig.Results().At(0).Type(), "List") {
				continue
			}
			params := b.paramsOf[fn]
			for pi, p := range params {
				if p == nil || !library(p.Type(), "List") {
					continue
				}
				if b.fnPreservesParamLen(fn, pi, p) {
					b.retSameLenParam[fn] = pi
					changed = true
					break
				}
			}
		}
		if !changed {
			break
		}
	}
}

func (b *bceState) fnPreservesParamLen(fn *ast.FuncDecl, pIdx int, p types.Object) bool {
	aliasOf := map[types.Object]types.Object{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			if b.r.object(a.Rhs[0]) == p {
				if dst := b.r.object(a.Lhs[0]); dst != nil {
					aliasOf[dst] = p
				}
			}
		}
		return true
	})
	var exprKeepsP func(e ast.Expr) bool
	exprKeepsP = func(e ast.Expr) bool {
		e = ast.Unparen(e)
		if o := b.r.object(e); o == p || aliasOf[o] == p {
			return true
		}
		c, ok := e.(*ast.CallExpr)
		if !ok {
			return false
		}
		fun := ast.Unparen(c.Fun)
		if sel, ok := fun.(*ast.SelectorExpr); ok && lengthPreservingListOp[sel.Sel.Name] {
			return exprKeepsP(sel.X)
		}
		if id, ok := fun.(*ast.Ident); ok {
			callee := b.byObj[b.r.info.Uses[id]]
			if callee == fn && pIdx < len(c.Args) {
				return exprKeepsP(c.Args[pIdx])
			}
			if qIdx, okQ := b.retSameLenParam[callee]; okQ && qIdx < len(c.Args) {
				return exprKeepsP(c.Args[qIdx])
			}
		}
		return false
	}
	okAll := true
	hasRet := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if !okAll {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE {
				for i, l := range x.Lhs {
					if b.r.object(l) == p {
						if len(x.Lhs) != len(x.Rhs) || !exprKeepsP(x.Rhs[i]) {
							okAll = false
							return false
						}
					}
				}
			}
		case *ast.ReturnStmt:
			hasRet = true
			if len(x.Results) != 1 || !exprKeepsP(x.Results[0]) {
				okAll = false
				return false
			}
		}
		return true
	})
	return okAll && hasRet
}

// inferRelationalParams discovers top-level functions where EVERY call site passes an
// integer parameter `n` satisfying `n < len(xs)` or `n <= len(xs)` (e.g. `quicksort.partition`
// passing `high < a.Len()`, `quicksort.sift` passing `size <= a.Len()`).
// Runs multiple rounds so transitive chains (`heapsort -> drain -> sift`) converge!
func (b *bceState) inferRelationalParams(file *ast.File) {
	reachable := b.st.reachableFuncs(file, b.byObj, b.opaque)
	for round := 0; round < 3; round++ {
		seen := map[*ast.FuncDecl]bool{}
		allLt := map[*ast.FuncDecl]map[relPair]bool{}
		allLe := map[*ast.FuncDecl]map[relPair]bool{}

		for _, d := range file.Decls {
			caller, ok := d.(*ast.FuncDecl)
			if !ok || caller.Body == nil {
				continue
			}
			if callerObj := b.r.info.Defs[caller.Name]; callerObj != nil && b.byObj[callerObj] != nil && !reachable[caller] {
				continue
			}
			rel := newRelEnv()
			if lt, ok := b.paramLtLen[caller]; ok {
				for k, vs := range lt {
					rel.lt[k] = maps.Clone(vs)
				}
			}
			if le, ok := b.paramLeLen[caller]; ok {
				for k, vs := range le {
					rel.le[k] = maps.Clone(vs)
				}
			}
			env := rangeEnv{}
			if initEnv, ok := b.paramBounds[caller]; ok {
				maps.Copy(env, initEnv)
			}
			b.scanCallerRels(caller, caller.Body.List, env, rel, maps.Clone(b.minLen), seen, allLt, allLe)
		}
		changed := false
		for fn := range seen {
			params := b.paramsOf[fn]
			nextLt := map[types.Object]map[types.Object]bool{}
			for pr := range allLt[fn] {
				iv, lv := params[pr.iv], params[pr.lv]
				if iv != nil && lv != nil {
					if nextLt[iv] == nil {
						nextLt[iv] = map[types.Object]bool{}
					}
					nextLt[iv][lv] = true
				}
			}
			nextLe := map[types.Object]map[types.Object]bool{}
			for pr := range allLe[fn] {
				iv, lv := params[pr.iv], params[pr.lv]
				if iv != nil && lv != nil {
					if nextLe[iv] == nil {
						nextLe[iv] = map[types.Object]bool{}
					}
					nextLe[iv][lv] = true
				}
			}
			if !nestedBoolMapEq(b.paramLtLen[fn], nextLt) {
				b.paramLtLen[fn] = nextLt
				changed = true
			}
			if !nestedBoolMapEq(b.paramLeLen[fn], nextLe) {
				b.paramLeLen[fn] = nextLe
				changed = true
			}
		}
		if !changed {
			break
		}
	}
}

func nestedBoolMapEq(a, b map[types.Object]map[types.Object]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		if !maps.Equal(va, b[k]) {
			return false
		}
	}
	return true
}

func (b *bceState) scanCallerRels(caller *ast.FuncDecl, list []ast.Stmt, env rangeEnv, rel *relEnv, localMin map[types.Object]int64, seen map[*ast.FuncDecl]bool, allLt, allLe map[*ast.FuncDecl]map[relPair]bool) {
	recordCall := func(c *ast.CallExpr, curEnv rangeEnv, cur *relEnv, curMin map[types.Object]int64) {
		fun := ast.Unparen(c.Fun)
		if id, ok := fun.(*ast.Ident); ok {
			callee := b.byObj[b.r.info.Uses[id]]
			if callee == nil || b.opaque[callee] || callee == caller {
				return
			}
			params := b.paramsOf[callee]
			// Any top-level `xs.At(idx)` argument in `c.Args` executes BEFORE `callee` is entered;
			// if it returns without trapping, `0 <= idx < len(xs)` is guaranteed at call entry!
			callRel := cur
			callEnv := curEnv
			for _, arg := range c.Args {
				if atL, atI := b.matchTopLevelAt(arg); atL != nil && atI != nil {
					if callRel == cur {
						callRel = cur.clone()
						callEnv = cloneEnv(curEnv)
					}
					callRel.addLt(atI, atL)
					if spec, okT := b.st.trackable(atI); okT && !spec.unsigned {
						nn := intInterval{spec: spec, sLo: 0, sHi: maxLenBound}
						if prev, has := callEnv[atI]; has {
							if inter, okI := prev.intersect(nn); okI {
								callEnv[atI] = inter
							}
						} else {
							callEnv[atI] = nn
						}
					}
				}
			}
			siteLt := map[relPair]bool{}
			siteLe := map[relPair]bool{}
			for li, lArg := range c.Args {
				if li >= len(params) || params[li] == nil || !library(params[li].Type(), "List") {
					continue
				}
				lObj := b.unwrapLengthPreservingObj(lArg)
				if lObj == nil {
					continue
				}
				for ii, iArg := range c.Args {
					if ii >= len(params) || params[ii] == nil {
						continue
					}
					if _, okInt := intSpecOf(params[ii].Type()); !okInt {
						continue
					}
					if b.exprIsLtLen(iArg, lObj, callRel) {
						siteLt[relPair{ii, li}] = true
						siteLe[relPair{ii, li}] = true
					} else if b.exprIsLeLen(iArg, lObj, callRel) {
						siteLe[relPair{ii, li}] = true
					} else if curMin[lObj] > 0 {
						// Constant-bound fallback: if `lObj` has proven `minLen > 0` and `iArg` is known `< minLen`
						// (e.g. `0 < len(a)` when `drain` calls `sift(a, 0, end)`), record `lt`!
						if iv, okIv := b.st.intervalOf(iArg, callEnv); okIv && !iv.spec.unsigned && iv.sHi < curMin[lObj] {
							siteLt[relPair{ii, li}] = true
							siteLe[relPair{ii, li}] = true
						}
					}
				}
			}
			if !seen[callee] {
				seen[callee] = true
				allLt[callee] = siteLt
				allLe[callee] = siteLe
			} else {
				for pr := range allLt[callee] {
					if !siteLt[pr] {
						delete(allLt[callee], pr)
					}
				}
				for pr := range allLe[callee] {
					if !siteLe[pr] {
						delete(allLe[callee], pr)
					}
				}
			}
		}
	}
	for _, s := range list {
		switch x := s.(type) {
		case *ast.AssignStmt:
			for _, r := range x.Rhs {
				ast.Inspect(r, func(n ast.Node) bool {
					if c, ok := n.(*ast.CallExpr); ok {
						recordCall(c, env, rel, localMin)
					}
					return true
				})
			}
			if len(x.Lhs) == len(x.Rhs) {
				for i, l := range x.Lhs {
					if o := b.r.object(l); o != nil {
						if _, ok := b.st.trackable(o); ok {
							if iv, okIv := b.st.intervalOf(x.Rhs[i], env); okIv {
								env[o] = iv
							} else {
								delete(env, o)
							}
						} else if library(o.Type(), "List") {
							if ml := b.exprMinLen(x.Rhs[i], localMin); ml > 0 {
								localMin[o] = ml
							} else if x.Tok != token.DEFINE {
								delete(localMin, o)
							}
						}
					}
				}
			}
			b.updateRelAssign(x, env, rel)
		case *ast.ReturnStmt:
			for _, r := range x.Results {
				ast.Inspect(r, func(n ast.Node) bool {
					if c, ok := n.(*ast.CallExpr); ok {
						recordCall(c, env, rel, localMin)
					}
					return true
				})
			}
		case *ast.ExprStmt:
			ast.Inspect(x.X, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					recordCall(c, env, rel, localMin)
				}
				return true
			})
		case *ast.IfStmt:
			thenEnv, thenR := cloneEnv(env), rel.clone()
			b.st.applyCond(x.Cond, true, thenEnv)
			b.applyRelCond(x.Cond, true, thenR)
			b.scanCallerRels(caller, x.Body.List, thenEnv, thenR, maps.Clone(localMin), seen, allLt, allLe)
			elseEnv, elseR := cloneEnv(env), rel.clone()
			b.st.applyCond(x.Cond, false, elseEnv)
			b.applyRelCond(x.Cond, false, elseR)
			elseLeaves := false
			if x.Else != nil {
				if eb, ok := x.Else.(*ast.BlockStmt); ok {
					b.scanCallerRels(caller, eb.List, elseEnv, elseR, maps.Clone(localMin), seen, allLt, allLe)
					elseLeaves = leaves(eb)
				} else {
					b.scanCallerRels(caller, []ast.Stmt{x.Else}, elseEnv, elseR, maps.Clone(localMin), seen, allLt, allLe)
				}
			}
			thenLeaves := leaves(x.Body)
			if thenLeaves && !elseLeaves {
				clear(env)
				maps.Copy(env, elseEnv)
				*rel = *elseR
			} else if !thenLeaves && elseLeaves {
				clear(env)
				maps.Copy(env, thenEnv)
				*rel = *thenR
			}
		case *ast.ForStmt:
			mod := b.loopModifiedVars(x)
			for v := range mod {
				if library(v.Type(), "List") {
					if b.listModifiedLengthIn(x.Body, v) {
						rel.dropList(v)
						delete(localMin, v)
					}
					continue
				}
				if _, ok := b.st.trackable(v); ok {
					if sticky, has := b.sticky[caller][v]; has {
						env[v] = sticky
					} else {
						delete(env, v)
					}
					// Preserve `v < len(a)` / `v <= len(a)` across a loop when `v` is strictly
					// non-increasing (`v = v - k` / `v.Sub(k)`, `k >= 0`) without underflow wrap!
					if !b.intIsNonIncreasingIn(x, v) {
						rel.dropInt(v)
					} else {
						delete(rel.ltVar, v)
						delete(rel.leVar, v)
					}
				}
			}
			bodyEnv, bodyR := cloneEnv(env), rel.clone()
			if x.Cond != nil {
				b.st.applyCond(x.Cond, true, bodyEnv)
				b.applyRelCond(x.Cond, true, bodyR)
			}
			b.scanCallerRels(caller, x.Body.List, bodyEnv, bodyR, maps.Clone(localMin), seen, allLt, allLe)
		case *ast.BlockStmt:
			b.scanCallerRels(caller, x.List, env, rel, localMin, seen, allLt, allLe)
		case *ast.SwitchStmt:
			for _, c := range x.Body.List {
				b.scanCallerRels(caller, c.(*ast.CaseClause).Body, cloneEnv(env), rel.clone(), maps.Clone(localMin), seen, allLt, allLe)
			}
		case *ast.TypeSwitchStmt:
			for _, c := range x.Body.List {
				b.scanCallerRels(caller, c.(*ast.CaseClause).Body, cloneEnv(env), rel.clone(), maps.Clone(localMin), seen, allLt, allLe)
			}
		}
	}
}

// intIsNonIncreasingIn reports whether signed int var `v` is only updated via `v = v` or
// `v = v - k` / `v = v.Sub(k)` (`0 <= k <= 1024`) inside `loop` and cannot wrap underflow
// (either checked `.Sub` which traps, or guarded by an early exit on `v <= 0` / `v < 0` or `loop.Cond`).
func (b *bceState) intIsNonIncreasingIn(loop *ast.ForStmt, v types.Object) bool {
	spec, ok := b.st.trackable(v)
	if !ok || spec.unsigned {
		return false
	}
	guardedNonNeg := false
	checkGuard := func(cond ast.Expr, truth bool) {
		tmp := rangeEnv{}
		b.st.applyCond(cond, truth, tmp)
		if iv, has := tmp[v]; has && iv.sLo >= 0 {
			guardedNonNeg = true
		}
	}
	if loop.Cond != nil {
		checkGuard(loop.Cond, true)
	} else {
		// Skip leading `rt.Check(ctx__)`, blank discards `_ = x`, and turn-alias `a := a__`
		// statements before inspecting the dominating loop-exit guard `if end__ <= 0 { return }`.
		for _, st := range loop.Body.List {
			if es, isES := st.(*ast.ExprStmt); isES {
				if c, isC := ast.Unparen(es.X).(*ast.CallExpr); isC {
					if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "Check" {
						continue
					}
				}
			}
			if a, isA := st.(*ast.AssignStmt); isA && len(a.Lhs) == 1 && len(a.Rhs) == 1 &&
				(blank(a.Lhs[0]) || (a.Tok == token.DEFINE && b.r.object(a.Rhs[0]) != nil)) {
				continue
			}
			if ifs, ok := st.(*ast.IfStmt); ok && ifs.Init == nil && leaves(ifs.Body) && !hasContinue(ifs.Body) {
				checkGuard(ifs.Cond, false)
			}
			break
		}
	}
	okAll := true
	seenWrite := false
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		if !okAll {
			return false
		}
		switch x := n.(type) {
		case *ast.IncDecStmt:
			if b.r.object(x.X) == v {
				okAll = false
			}
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				return true
			}
			for i, l := range x.Lhs {
				if b.r.object(l) != v {
					continue
				}
				seenWrite = true
				if len(x.Lhs) != len(x.Rhs) {
					okAll = false
					return false
				}
				rhs := ast.Unparen(x.Rhs[i])
				if b.r.object(rhs) == v {
					continue
				}
				if c, isC := rhs.(*ast.CallExpr); isC && len(c.Args) == 1 {
					if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "Sub" && b.r.object(sel.X) == v {
						if s, _, neg, okK := b.st.constInt(c.Args[0]); okK && !neg && s >= 0 {
							continue
						}
					}
				}
				if bin, isB := rhs.(*ast.BinaryExpr); isB && bin.Op == token.SUB && b.r.object(bin.X) == v && guardedNonNeg {
					if s, _, neg, okK := b.st.constInt(bin.Y); okK && !neg && s >= 0 && s <= 1024 {
						continue
					}
				}
				okAll = false
				return false
			}
		}
		return okAll
	})
	return okAll && seenWrite
}

// isListLenExpr returns the List variable object if `e` is `xs.Len()` or `len(xs.Items)`.
func (b *bceState) isListLenExpr(e ast.Expr) types.Object {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return nil
	}
	if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Len" && len(c.Args) == 0 {
		if o := b.r.object(sel.X); o != nil && library(o.Type(), "List") {
			return o
		}
	}
	if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok && id.Name == "len" && len(c.Args) == 1 {
		if _, isBuiltin := b.r.info.Uses[id].(*types.Builtin); isBuiltin {
			if sel, ok := ast.Unparen(c.Args[0]).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" {
				if o := b.r.object(sel.X); o != nil && library(o.Type(), "List") {
					return o
				}
			}
		}
	}
	return nil
}

func (b *bceState) exprIsLtLen(e ast.Expr, listObj types.Object, rel *relEnv) bool {
	e = ast.Unparen(e)
	if o := b.r.object(e); o != nil && rel.isLt(o, listObj) {
		return true
	}
	// `xs.Len() - k` or `xs.Len().Sub(k)` with k >= 1 is < len(xs).
	// Also `size - k` where `size <= len(xs)` and `k >= 1` is < len(xs)!
	if bin, ok := e.(*ast.BinaryExpr); ok && bin.Op == token.SUB {
		if b.isListLenExpr(bin.X) == listObj || (b.r.object(bin.X) != nil && rel.isLe(b.r.object(bin.X), listObj)) {
			if s, _, neg, okC := b.st.constInt(bin.Y); okC && !neg && s >= 1 {
				return true
			}
		}
	}
	if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 {
		if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Sub" {
			if b.isListLenExpr(sel.X) == listObj || (b.r.object(sel.X) != nil && rel.isLe(b.r.object(sel.X), listObj)) {
				if s, _, neg, okC := b.st.constInt(c.Args[0]); okC && !neg && s >= 1 {
					return true
				}
			}
		}
	}
	// `size >> k` (`k >= 1`) where `size <= len(xs)` and `minLen[xs] >= 1` is `< len(xs)` (since `n >> 1 < n` for all `n >= 1`).
	if bin, ok := e.(*ast.BinaryExpr); ok && bin.Op == token.SHR && b.minLen[listObj] >= 1 {
		if b.isListLenExpr(bin.X) == listObj || (b.r.object(bin.X) != nil && rel.isLe(b.r.object(bin.X), listObj)) {
			if s, _, neg, okC := b.st.constInt(bin.Y); okC && !neg && s >= 1 {
				return true
			}
		}
	}
	return false
}

func (b *bceState) exprIsLeLen(e ast.Expr, listObj types.Object, rel *relEnv) bool {
	e = ast.Unparen(e)
	if b.isListLenExpr(e) == listObj {
		return true
	}
	if o := b.r.object(e); o != nil && rel.isLe(o, listObj) {
		return true
	}
	return b.exprIsLtLen(e, listObj, rel)
}

func (b *bceState) applyRelCond(cond ast.Expr, truth bool, rel *relEnv) {
	if cond == nil {
		return
	}
	cond = ast.Unparen(cond)
	switch x := cond.(type) {
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			b.applyRelCond(x.X, !truth, rel)
		}
	case *ast.BinaryExpr:
		switch x.Op {
		case token.LAND:
			if truth {
				b.applyRelCond(x.X, true, rel)
				b.applyRelCond(x.Y, true, rel)
			}
		case token.LOR:
			if !truth {
				b.applyRelCond(x.X, false, rel)
				b.applyRelCond(x.Y, false, rel)
			}
		case token.LSS, token.LEQ, token.GTR, token.GEQ:
			op := x.Op
			if !truth {
				op = negateCmp(op)
			}
			b.applyRelCmp(x.X, op, x.Y, rel)
			b.applyRelCmp(x.Y, flipCmp(op), x.X, rel)
		}
	}
}

func (b *bceState) applyRelCmp(lhs ast.Expr, op token.Token, rhs ast.Expr, rel *relEnv) {
	iv := b.r.object(lhs)
	if iv == nil {
		return
	}
	if _, ok := b.st.trackable(iv); !ok {
		return
	}
	switch op {
	case token.LSS:
		// `iv < xs.Len()` -> lt(iv, xs)
		if lv := b.isListLenExpr(rhs); lv != nil {
			rel.addLt(iv, lv)
			return
		}
		// `iv < rhsVar` where `rhsVar <= len(xs)` -> `iv < len(xs)`!
		if rv := b.r.object(rhs); rv != nil {
			for lv := range rel.le[rv] {
				rel.addLt(iv, lv)
			}
		}
	case token.LEQ:
		if lv := b.isListLenExpr(rhs); lv != nil {
			rel.addLe(iv, lv)
			return
		}
		if rv := b.r.object(rhs); rv != nil {
			for lv := range rel.lt[rv] {
				rel.addLt(iv, lv)
			}
			for lv := range rel.le[rv] {
				rel.addLe(iv, lv)
			}
		}
	}
}

func (b *bceState) updateRelAssign(a *ast.AssignStmt, env rangeEnv, rel *relEnv) {
	if len(a.Lhs) != len(a.Rhs) {
		for _, l := range a.Lhs {
			if o := b.r.object(l); o != nil {
				rel.dropInt(o)
				if library(o.Type(), "List") {
					rel.dropList(o)
				}
			}
		}
		return
	}
	for i, l := range a.Lhs {
		o := b.r.object(l)
		if o == nil {
			continue
		}
		if library(o.Type(), "List") {
			// Check if RHS is length-preserving self-update or alias.
			rhs := ast.Unparen(a.Rhs[i])
			if rObj := b.r.object(rhs); rObj != nil {
				if rObj == o {
					continue
				}
				if a.Tok == token.DEFINE {
					rel.listAlias[o] = rObj
					continue
				}
			}
			if b.unwrapLengthPreservingObj(rhs) == o {
				continue
			}
			rel.dropList(o)
			continue
		}
		// Integer variable assignment: propagate lt/le and ltVar/leVar.
		rhs := ast.Unparen(a.Rhs[i])
		if _, ok := b.st.trackable(o); !ok {
			rel.dropInt(o)
			continue
		}
		// Capture RHS relations before dropping `o` (handles self-update `o = o` safely).
		if rObj := b.r.object(rhs); rObj != nil {
			if rObj == o {
				continue
			}
			ltC := maps.Clone(rel.lt[rObj])
			leC := maps.Clone(rel.le[rObj])
			ltVC := maps.Clone(rel.ltVar[rObj])
			leVC := maps.Clone(rel.leVar[rObj])
			rel.dropInt(o)
			for lv := range ltC {
				rel.addLt(o, lv)
			}
			for lv := range leC {
				rel.addLe(o, lv)
			}
			for bv := range ltVC {
				rel.addLtVar(o, bv)
			}
			for bv := range leVC {
				rel.addLeVar(o, bv)
			}
			rel.addLeVar(o, rObj)
			rel.addLeVar(rObj, o)
			continue
		}
		rel.dropInt(o)
		if lv := b.isListLenExpr(rhs); lv != nil {
			rel.addLe(o, lv)
			continue
		}
		// `hi := xs.Len() - 1` or `hi := size - 1` (with `size <= len(xs)`) -> lt(hi, xs).
		if bin, ok := rhs.(*ast.BinaryExpr); ok && bin.Op == token.SUB {
			if s, _, neg, okC := b.st.constInt(bin.Y); okC && !neg && s >= 1 {
				if lv := b.isListLenExpr(bin.X); lv != nil {
					rel.addLt(o, lv)
				} else if rv := b.r.object(bin.X); rv != nil {
					for lv := range rel.le[rv] {
						rel.addLt(o, lv)
					}
				}
			}
		}
		// Record `base < o` when `o = base + k` (`k >= 1`, no overflow) or `o = base*m + k`
		// (`base >= 0, m >= 1, k >= 1`, no overflow) — e.g. `left = i*2 + 1`, `right = left + 1`!
		if base := b.strictlyGreaterBase(rhs, env); base != nil && base != o {
			rel.addLtVar(base, o)
		}
	}
}

// strictlyGreaterBase returns integer var `base` if `e` is proven strictly greater than `base`
// without signed overflow (`base + k` with `k >= 1`, or `(base * m) + k` with `base >= 0, m >= 1, k >= 1`).
func (b *bceState) strictlyGreaterBase(e ast.Expr, env rangeEnv) types.Object {
	bin, ok := ast.Unparen(e).(*ast.BinaryExpr)
	if !ok || bin.Op != token.ADD {
		return nil
	}
	k, _, neg, okK := b.st.constInt(bin.Y)
	if !okK || neg || k < 1 {
		return nil
	}
	// Verify the overall addition does not overflow its integer spec.
	ivX, okX := b.st.intervalOf(bin.X, env)
	ivY, okY := b.st.intervalOf(bin.Y, env)
	if !okX || !okY || ivX.spec.unsigned {
		return nil
	}
	if _, fits := addRange(ivX, ivY); !fits {
		return nil
	}
	// Case 1: `base + k`
	if base := b.r.object(bin.X); base != nil {
		return base
	}
	// Case 2: `(base * m) + k` with `base >= 0` and `m >= 1`
	if mul, isMul := ast.Unparen(bin.X).(*ast.BinaryExpr); isMul && mul.Op == token.MUL {
		if m, _, negM, okM := b.st.constInt(mul.Y); okM && !negM && m >= 1 {
			if base := b.r.object(mul.X); base != nil {
				if ivB, okB := b.st.intervalOf(mul.X, env); okB && !ivB.spec.unsigned && ivB.sLo >= 0 {
					return base
				}
			}
		}
	}
	return nil
}

// isInBounds proves `0 <= idx && idx < len(listExpr.Items)` under `(env, rel, localMin)`.
func (b *bceState) isInBounds(listExpr, idxExpr ast.Expr, env rangeEnv, rel *relEnv, localMin map[types.Object]int64) (ok bool, maxConst int64) {
	iv, okIv := b.st.intervalOf(idxExpr, env)
	if !okIv {
		return false, -1
	}
	if !iv.spec.unsigned && iv.sLo < 0 {
		return false, -1
	}
	// 1. Constant known list length proof (`minLen > iv.sHi`).
	ml := b.exprMinLen(listExpr, localMin)
	if ml > 0 {
		if iv.spec.unsigned {
			if iv.uHi < uint64(ml) {
				return true, int64(iv.uHi)
			}
		} else if iv.sHi < ml {
			return true, iv.sHi
		}
	}
	// 2. Relational proof (`idx < len(listObj)`).
	if listObj := b.r.object(listExpr); listObj != nil {
		if b.exprIsLtLen(idxExpr, listObj, rel) {
			return true, -1
		}
	}
	return false, -1
}

func (b *bceState) walkStmts(list []ast.Stmt, env rangeEnv, rel *relEnv, localMin map[types.Object]int64) []ast.Stmt {
	for i := 0; i < len(list); i++ {
		s := list[i]
		// Drop proven-safe `directWrites` guards:
		//   `if uint64(i__dw) < uint64(len(xs.Items)) { ... }`
		//   `if uint64(i__dw) < uint64(len(xs.Items)) && uint64(j__dw) < uint64(len(xs.Items)) { ... }`
		if ifs, ok := s.(*ast.IfStmt); ok && ifs.Init == nil && ifs.Else == nil && len(ifs.Body.List) >= 1 {
			if b.isProvenDirectWriteGuard(ifs.Cond, env, rel, localMin) {
				body := b.walkStmts(ifs.Body.List, env, rel, localMin)
				list = slices.Replace(list, i, i+1, body...)
				i += len(body) - 1
				b.r.counts["bce"]++
				continue
			}
		}
		// Before walking a `for` loop, check if we can hoist `_ = xs.Items[maxConstIdx]` hints.
		if fl, ok := s.(*ast.ForStmt); ok {
			hints := b.walkFor(fl, env, rel, localMin)
			if len(hints) > 0 {
				list = slices.Insert(list, i, hints...)
				i += len(hints)
			}
			continue
		}
		b.walkStmt(s, env, rel, localMin)
	}
	return list
}

func (b *bceState) isProvenDirectWriteGuard(cond ast.Expr, env rangeEnv, rel *relEnv, localMin map[types.Object]int64) bool {
	cond = ast.Unparen(cond)
	if bin, ok := cond.(*ast.BinaryExpr); ok && bin.Op == token.LAND {
		return b.isProvenDirectWriteGuard(bin.X, env, rel, localMin) && b.isProvenDirectWriteGuard(bin.Y, env, rel, localMin)
	}
	// Match `uint64(idx) < uint64(len(xs.Items))`
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.LSS {
		return false
	}
	cL, ok1 := ast.Unparen(bin.X).(*ast.CallExpr)
	cR, ok2 := ast.Unparen(bin.Y).(*ast.CallExpr)
	if !ok1 || !ok2 || len(cL.Args) != 1 || len(cR.Args) != 1 {
		return false
	}
	idL, ok1 := ast.Unparen(cL.Fun).(*ast.Ident)
	idR, ok2 := ast.Unparen(cR.Fun).(*ast.Ident)
	if !ok1 || !ok2 || idL.Name != "uint64" || idR.Name != "uint64" {
		return false
	}
	lenCall, ok := ast.Unparen(cR.Args[0]).(*ast.CallExpr)
	if !ok || len(lenCall.Args) != 1 {
		return false
	}
	lenId, ok := ast.Unparen(lenCall.Fun).(*ast.Ident)
	if !ok || lenId.Name != "len" {
		return false
	}
	itemsSel, ok := ast.Unparen(lenCall.Args[0]).(*ast.SelectorExpr)
	if !ok || itemsSel.Sel.Name != "Items" || !library(b.r.info.TypeOf(itemsSel.X), "List") {
		return false
	}
	inB, _ := b.isInBounds(itemsSel.X, cL.Args[0], env, rel, localMin)
	return inB
}

func (b *bceState) walkFor(x *ast.ForStmt, env rangeEnv, rel *relEnv, localMin map[types.Object]int64) []ast.Stmt {
	if x.Init != nil {
		b.walkStmt(x.Init, env, rel, localMin)
	}
	entryEnv := cloneEnv(env)
	entryRel := rel.clone()
	mod := b.loopModifiedVars(x)
	if x.Post != nil {
		for v := range b.st.modifiedVars(x.Post) {
			mod[v] = true
		}
	}
	for v := range mod {
		if sticky, ok := b.st.loopSticky[v]; ok {
			env[v] = sticky
		} else {
			delete(env, v)
		}
		if library(v.Type(), "List") {
			// If v only undergoes length-preserving self-updates, preserve its minLen & rel!
			if !b.listModifiedLengthIn(x.Body, v) {
				continue
			}
			rel.dropList(v)
			delete(localMin, v)
			continue
		}
		if !b.intIsNonIncreasingIn(x, v) {
			rel.dropInt(v)
		} else {
			delete(rel.ltVar, v)
			delete(rel.leVar, v)
		}
	}
	b.st.inferBoundedLoopCounters(x, entryEnv, env)
	// Preserve relational `i__ < len(a__)` across a loop when `i__` starts with `i__ < len(a__)`
	// and EVERY update to `i__` in `x.Body` assigns a variable proven `< len(a__)`
	// (e.g. `quicksort.sift`: `i__ = t3` where `t3` is either `i__`, `left < size__`, or `right < size__`).
	if len(entryEnv) > 0 {
		for iv := range mod {
			if _, ok := b.st.trackable(iv); !ok {
				continue
			}
			for lv := range b.inductiveLtLists(x.Body, iv, entryEnv, entryRel, rel) {
				rel.addLt(iv, lv)
			}
		}
	}
	if x.Cond != nil {
		x.Cond = b.rewriteExpr(x.Cond, env, rel, localMin, nil, b.listsWithSiblingCalls(x.Cond))
	}
	bodyEnv := cloneEnv(env)
	bodyRel := rel.clone()
	if x.Cond != nil {
		b.st.applyCond(x.Cond, true, bodyEnv)
		b.applyRelCond(x.Cond, true, bodyRel)
	}
	// Track max constant proven index accessed on loop-invariant known-length lists inside `x.Body`.
	maxAccessed := map[types.Object]int64{}
	x.Body.List = b.walkStmtsWithHints(x.Body.List, bodyEnv, bodyRel, maps.Clone(localMin), maxAccessed)
	if x.Post != nil {
		b.walkStmt(x.Post, cloneEnv(env), rel.clone(), maps.Clone(localMin))
	}
	// Emit trap-free `_ = xs.Items[maxIdx]` before the loop when `minLen[xs] > maxIdx`,
	// plus dynamic `if bound > 0 { _ = xs.Items[bound-1] }` when `bound <= len(xs)` is
	// proven for loop-invariant `xs` and `bound` (e.g. `quicksort.sift`).
	var hints []ast.Stmt
	for obj, maxIdx := range maxAccessed {
		if !mod[obj] || !b.listModifiedLengthIn(x.Body, obj) {
			if localMin[obj] > maxIdx && maxIdx >= 0 {
				hints = append(hints, &ast.AssignStmt{
					Lhs: []ast.Expr{ident("_")},
					Tok: token.ASSIGN,
					Rhs: []ast.Expr{&ast.IndexExpr{
						X:     &ast.SelectorExpr{X: ident(obj.Name()), Sel: ident("Items")},
						Index: &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(maxIdx, 10)},
					}},
				})
				b.r.counts["bce-hint"]++
			}
		}
	}
	// Dynamic upper-bound BCE hint: if a loop-invariant list `lv` is indexed inside the loop
	// and a loop-invariant variable `bv` satisfies `bv <= len(lv)` (and `lv` didn't already get
	// a constant hint), emit `if bv > 0 { _ = lv.Items[bv-1] }` so Go's SSA proves len >= bv.
	indexedLists := map[types.Object]bool{}
	ast.Inspect(x.Body, func(n ast.Node) bool {
		if ix, ok := n.(*ast.IndexExpr); ok {
			if sel, ok := ast.Unparen(ix.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" {
				if lo := b.r.object(sel.X); lo != nil {
					indexedLists[lo] = true
				}
			}
		}
		return true
	})
	hintedDynamic := map[types.Object]bool{}
	for bv, lists := range rel.le {
		if mod[bv] {
			continue
		}
		for lv := range lists {
			if !indexedLists[lv] || hintedDynamic[lv] {
				continue
			}
			if mod[lv] && b.listModifiedLengthIn(x.Body, lv) {
				continue
			}
			hintedDynamic[lv] = true
			hints = append(hints, &ast.IfStmt{
				Cond: &ast.BinaryExpr{X: ident(bv.Name()), Op: token.GTR, Y: &ast.BasicLit{Kind: token.INT, Value: "0"}},
				Body: &ast.BlockStmt{List: []ast.Stmt{
					&ast.AssignStmt{
						Lhs: []ast.Expr{ident("_")},
						Tok: token.ASSIGN,
						Rhs: []ast.Expr{&ast.IndexExpr{
							X:     &ast.SelectorExpr{X: ident(lv.Name()), Sel: ident("Items")},
							Index: &ast.BinaryExpr{X: ident(bv.Name()), Op: token.SUB, Y: &ast.BasicLit{Kind: token.INT, Value: "1"}},
						}},
					},
				}},
			})
			b.r.counts["bce-hint"]++
		}
	}
	// Pre-loop SSA range/induction guards: communicate Stage-2's proven interprocedural
	// parameter bounds (`entryEnv` / `loopSticky`) to Go's intraprocedural SSA `prove` pass
	// for parameters used in direct `Items[...]` indexing or variable shifts inside the loop.
	// Because `rt.Unreachable()` is `//go:noinline` panic, Go treats the fallthrough edge as
	// an unconditional range fact, eliminating inner-loop `Found IsInBounds` and shift clamps
	// (`navier.solveRow`, `math_cordic.cordicStep`, `crypto_aes`, `crypto_pbkdf2`, `quicksort`).
	if b.hasRT && len(b.curParams) > 0 {
		guardVars := map[types.Object]bool{}
		isGuardEligible := func(o types.Object) bool {
			if o == nil {
				return false
			}
			if b.curParams[o] {
				return true
			}
			// Also guard loop-invariant outer locals (such as `licm__1 := row * j__` hoisted
			// right before the loop) whose product bounds Go's intraprocedural SSA `prove`
			// cannot infer from `1 <= j__ <= 128`.
			if !mod[o] {
				if _, hasEntry := entryEnv[o]; hasEntry {
					if _, isVar := o.(*types.Var); isVar {
						return true
					}
				}
			}
			return false
		}
		ast.Inspect(x.Body, func(n ast.Node) bool {
			switch nd := n.(type) {
			case *ast.IndexExpr:
				if sel, ok := ast.Unparen(nd.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" {
					ast.Inspect(nd.Index, func(m ast.Node) bool {
						if id, isId := m.(*ast.Ident); isId {
							if o := b.r.info.Uses[id]; isGuardEligible(o) {
								guardVars[o] = true
							}
						}
						return true
					})
				}
			case *ast.BinaryExpr:
				if nd.Op == token.SHR || nd.Op == token.SHL {
					ast.Inspect(nd.Y, func(m ast.Node) bool {
						if id, isId := m.(*ast.Ident); isId {
							if o := b.r.info.Uses[id]; isGuardEligible(o) {
								guardVars[o] = true
							}
						}
						return true
					})
				}
			}
			return true
		})
		// Also include params/outer-locals used in defining a local index var like `at := i__ + licm__1`.
		indexLocals := map[types.Object]bool{}
		ast.Inspect(x.Body, func(n ast.Node) bool {
			if ix, ok := n.(*ast.IndexExpr); ok {
				if sel, ok := ast.Unparen(ix.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" {
					ast.Inspect(ix.Index, func(m ast.Node) bool {
						if id, isId := m.(*ast.Ident); isId {
							if o := b.r.info.Uses[id]; o != nil && !isGuardEligible(o) {
								indexLocals[o] = true
							}
						}
						return true
					})
				}
			}
			return true
		})
		if len(indexLocals) > 0 {
			ast.Inspect(x.Body, func(n ast.Node) bool {
				if a, ok := n.(*ast.AssignStmt); ok && len(a.Lhs) == len(a.Rhs) {
					for i, l := range a.Lhs {
						if indexLocals[b.r.object(l)] {
							ast.Inspect(a.Rhs[i], func(m ast.Node) bool {
								if id, isId := m.(*ast.Ident); isId {
									if o := b.r.info.Uses[id]; isGuardEligible(o) {
										guardVars[o] = true
									}
								}
								return true
							})
						}
					}
				}
				return true
			})
		}
		var ordered []types.Object
		for v := range guardVars {
			ordered = append(ordered, v)
		}
		slices.SortFunc(ordered, func(a, b types.Object) int {
			if a.Name() < b.Name() {
				return -1
			}
			if a.Name() > b.Name() {
				return 1
			}
			return 0
		})
		var rangeGuards []ast.Stmt
		for _, v := range ordered {
			spec, ok := b.st.trackable(v)
			if !ok || spec.unsigned {
				continue
			}
			var cond ast.Expr
			if !mod[v] {
				if iv, has := entryEnv[v]; has && iv.spec.name == spec.name {
					hasLo := iv.sLo >= 0 && iv.sLo <= maxLenBound/2
					hasHi := iv.sHi >= iv.sLo && iv.sHi <= maxLenBound/2
					if hasLo && hasHi {
						cond = &ast.BinaryExpr{
							X:  &ast.BinaryExpr{X: ident(v.Name()), Op: token.LSS, Y: &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(iv.sLo, 10)}},
							Op: token.LOR,
							Y:  &ast.BinaryExpr{X: ident(v.Name()), Op: token.GTR, Y: &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(iv.sHi, 10)}},
						}
					} else if hasLo {
						cond = &ast.BinaryExpr{X: ident(v.Name()), Op: token.LSS, Y: &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(iv.sLo, 10)}}
					}
				}
			} else if sticky, has := b.st.loopSticky[v]; has && sticky.spec.name == spec.name && sticky.sLo >= 0 && sticky.sLo <= maxLenBound/2 {
				cond = &ast.BinaryExpr{X: ident(v.Name()), Op: token.LSS, Y: &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(sticky.sLo, 10)}}
			}
			if cond != nil {
				rangeGuards = append(rangeGuards, &ast.IfStmt{
					Cond: cond,
					Body: &ast.BlockStmt{List: []ast.Stmt{
						&ast.ExprStmt{X: &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Unreachable")}}},
					}},
				})
				b.r.counts["bce-hint"]++
			}
		}
		if len(rangeGuards) > 0 {
			hints = append(rangeGuards, hints...)
		}
	}
	return hints
}

// emitNonLoopBCEHints prepends a trap-free `_ = w.Items[maxIdx]` hint at entry to non-loop
// functions that perform multiple direct `w.Items[...]` accesses on a proven-length parameter
// (e.g. `crypto_pbkdf2.scheduleWord` doing 4 masked reads on a 16-element slice).
func (b *bceState) emitNonLoopBCEHints(fn *ast.FuncDecl, env rangeEnv, localMin map[types.Object]int64) {
	if fn.Body == nil || len(fn.Body.List) == 0 {
		return
	}
	hasLoop := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.ForStmt); ok {
			hasLoop = true
			return false
		}
		return !hasLoop
	})
	if hasLoop {
		return
	}
	counts := map[types.Object]int{}
	maxIdx := map[types.Object]int64{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		ix, ok := n.(*ast.IndexExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(ix.X).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Items" {
			return true
		}
		lo := b.r.object(sel.X)
		if lo == nil || !b.curParams[lo] || localMin[lo] <= 0 {
			return true
		}
		iv, okIv := b.st.intervalOf(ix.Index, env)
		if !okIv || iv.spec.unsigned || iv.sLo < 0 || iv.sHi >= localMin[lo] {
			return true
		}
		counts[lo]++
		if cur, has := maxIdx[lo]; !has || iv.sHi > cur {
			maxIdx[lo] = iv.sHi
		}
		return true
	})
	var ordered []types.Object
	for lo, cnt := range counts {
		if cnt >= 2 && localMin[lo] > maxIdx[lo] && maxIdx[lo] >= 0 {
			ordered = append(ordered, lo)
		}
	}
	if len(ordered) == 0 {
		return
	}
	slices.SortFunc(ordered, func(a, b types.Object) int {
		if a.Name() < b.Name() {
			return -1
		}
		if a.Name() > b.Name() {
			return 1
		}
		return 0
	})
	var hints []ast.Stmt
	for _, lo := range ordered {
		hints = append(hints, &ast.AssignStmt{
			Lhs: []ast.Expr{ident("_")},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{&ast.IndexExpr{
				X:     &ast.SelectorExpr{X: ident(lo.Name()), Sel: ident("Items")},
				Index: &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(maxIdx[lo], 10)},
			}},
		})
		b.r.counts["bce-hint"]++
	}
	fn.Body.List = append(hints, fn.Body.List...)
}

func (b *bceState) listModifiedLengthIn(body *ast.BlockStmt, v types.Object) bool {
	bad := false
	ast.Inspect(body, func(n ast.Node) bool {
		if bad {
			return false
		}
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok != token.DEFINE {
			for i, l := range a.Lhs {
				if b.r.object(l) == v {
					if len(a.Lhs) != len(a.Rhs) {
						bad = true
						return false
					}
					rhs := ast.Unparen(a.Rhs[i])
					if b.unwrapLengthPreservingObj(rhs) == v {
						continue
					}
					// Allow `v = tmp` when `tmp` is a local variable definitely assigned on every
					// branch of an `if/else` (or `:=`) exclusively from length-preserving updates
					// of `v` (e.g. `crypto_pbkdf2.compressLoop`: `if c < 16 { t2 = w__ } else { t2 = w__.SetOwned(...) }`).
					if tmp := b.r.object(rhs); tmp != nil && tmp != v && !b.curParams[tmp] && b.tmpPreservesListLen(body, tmp, v) {
						continue
					}
					bad = true
					return false
				}
			}
		}
		return !bad
	})
	return bad
}

func (b *bceState) tmpPreservesListLen(body *ast.BlockStmt, tmp, v types.Object) bool {
	if b.st.addressed[tmp] {
		return false
	}
	// Find all assignments to tmp inside body and verify every RHS preserves len(v),
	// plus that tmp is definitely assigned (either initialized via `:=` or assigned in both
	// branches of an `if/else` before use).
	assigned := 0
	allOk := true
	definite := false
	ast.Inspect(body, func(n ast.Node) bool {
		if !allOk {
			return false
		}
		switch x := n.(type) {
		case *ast.IfStmt:
			if eb, ok := x.Else.(*ast.BlockStmt); ok {
				inThen, inElse := false, false
				for _, s := range x.Body.List {
					if a, ok := s.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 && b.r.object(a.Lhs[0]) == tmp {
						inThen = true
					}
				}
				for _, s := range eb.List {
					if a, ok := s.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 && b.r.object(a.Lhs[0]) == tmp {
						inElse = true
					}
				}
				if inThen && inElse {
					definite = true
				}
			}
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				if b.r.object(l) == tmp {
					if len(x.Lhs) != len(x.Rhs) {
						allOk = false
						return false
					}
					assigned++
					if x.Tok == token.DEFINE {
						definite = true
					}
					if b.unwrapLengthPreservingObj(ast.Unparen(x.Rhs[i])) != v {
						allOk = false
						return false
					}
				}
			}
		}
		return allOk
	})
	return allOk && assigned > 0 && definite
}

func (b *bceState) walkStmtsWithHints(list []ast.Stmt, env rangeEnv, rel *relEnv, localMin map[types.Object]int64, maxAccessed map[types.Object]int64) []ast.Stmt {
	for i := 0; i < len(list); i++ {
		s := list[i]
		if ifs, ok := s.(*ast.IfStmt); ok && ifs.Init == nil && ifs.Else == nil && len(ifs.Body.List) >= 1 {
			if b.isProvenDirectWriteGuard(ifs.Cond, env, rel, localMin) {
				body := b.walkStmtsWithHints(ifs.Body.List, env, rel, localMin, maxAccessed)
				list = slices.Replace(list, i, i+1, body...)
				i += len(body) - 1
				b.r.counts["bce"]++
				continue
			}
		}
		b.walkStmtHint(s, env, rel, localMin, maxAccessed)
	}
	return list
}

func (b *bceState) walkStmt(s ast.Stmt, env rangeEnv, rel *relEnv, localMin map[types.Object]int64) {
	b.walkStmtHint(s, env, rel, localMin, nil)
}

func (b *bceState) walkStmtHint(s ast.Stmt, env rangeEnv, rel *relEnv, localMin map[types.Object]int64, maxAccessed map[types.Object]int64) {
	switch x := s.(type) {
	case *ast.BlockStmt:
		x.List = b.walkStmtsWithHints(x.List, env, rel, localMin, maxAccessed)
	case *ast.LabeledStmt:
		b.walkStmtHint(x.Stmt, env, rel, localMin, maxAccessed)
	case *ast.ExprStmt:
		x.X = b.rewriteExpr(x.X, env, rel, localMin, maxAccessed, b.listsWithSiblingCalls(x.X))
	case *ast.ReturnStmt:
		unsafe := b.listsWithSiblingCalls(x)
		for i := range x.Results {
			x.Results[i] = b.rewriteExpr(x.Results[i], env, rel, localMin, maxAccessed, unsafe)
		}
	case *ast.AssignStmt:
		unsafe := b.listsWithSiblingCalls(x)
		for i := range x.Rhs {
			x.Rhs[i] = b.rewriteExpr(x.Rhs[i], env, rel, localMin, maxAccessed, unsafe)
		}
		if len(x.Lhs) == len(x.Rhs) {
			next := make([]intInterval, len(x.Lhs))
			valid := make([]bool, len(x.Lhs))
			for i := range x.Lhs {
				if o := b.r.object(x.Lhs[i]); o != nil {
					if _, ok := b.st.trackable(o); ok {
						next[i], valid[i] = b.st.intervalOf(x.Rhs[i], env)
					} else if library(o.Type(), "List") {
						if l := b.exprMinLen(x.Rhs[i], localMin); l > 0 {
							localMin[o] = l
						} else if x.Tok != token.DEFINE {
							delete(localMin, o)
						}
					}
				}
			}
			for i := range x.Lhs {
				if o := b.r.object(x.Lhs[i]); o != nil {
					if valid[i] {
						env[o] = next[i]
					} else if _, ok := b.st.trackable(o); ok {
						delete(env, o)
					}
				}
			}
		} else {
			for _, l := range x.Lhs {
				if o := b.r.object(l); o != nil {
					delete(env, o)
					delete(localMin, o)
				}
			}
		}
		b.updateRelAssign(x, env, rel)
	case *ast.DeclStmt:
		if gen, ok := x.Decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
			for _, sp := range gen.Specs {
				vs := sp.(*ast.ValueSpec)
				unsafe := b.listsWithSiblingCalls(vs)
				for i := range vs.Values {
					vs.Values[i] = b.rewriteExpr(vs.Values[i], env, rel, localMin, maxAccessed, unsafe)
				}
				for i, nm := range vs.Names {
					o := b.r.object(nm)
					if o == nil {
						continue
					}
					if sp, ok := b.st.trackable(o); ok {
						if i < len(vs.Values) {
							if iv, ok := b.st.intervalOf(vs.Values[i], env); ok {
								env[o] = iv
							}
						} else {
							env[o] = intInterval{spec: sp}
						}
					} else if library(o.Type(), "List") && i < len(vs.Values) {
						if l := b.exprMinLen(vs.Values[i], localMin); l > 0 {
							localMin[o] = l
						}
					}
				}
			}
		}
	case *ast.IncDecStmt:
		if o := b.r.object(x.X); o != nil {
			delete(env, o)
			rel.dropInt(o)
		}
	case *ast.IfStmt:
		if x.Init != nil {
			b.walkStmtHint(x.Init, env, rel, localMin, maxAccessed)
		}
		x.Cond = b.rewriteExpr(x.Cond, env, rel, localMin, maxAccessed, b.listsWithSiblingCalls(x.Cond))
		thenEnv, thenRel := cloneEnv(env), rel.clone()
		b.st.applyCond(x.Cond, true, thenEnv)
		b.applyRelCond(x.Cond, true, thenRel)
		x.Body.List = b.walkStmtsWithHints(x.Body.List, thenEnv, thenRel, maps.Clone(localMin), maxAccessed)

		elseEnv, elseRel := cloneEnv(env), rel.clone()
		b.st.applyCond(x.Cond, false, elseEnv)
		b.applyRelCond(x.Cond, false, elseRel)
		elseLeaves := false
		if x.Else != nil {
			b.walkStmtHint(x.Else, elseEnv, elseRel, maps.Clone(localMin), maxAccessed)
			if eb, ok := x.Else.(*ast.BlockStmt); ok {
				elseLeaves = leaves(eb)
			}
		}
		thenLeaves := leaves(x.Body)
		switch {
		case thenLeaves && !elseLeaves:
			clear(env)
			maps.Copy(env, elseEnv)
			*rel = *elseRel
		case !thenLeaves && elseLeaves:
			clear(env)
			maps.Copy(env, thenEnv)
			*rel = *thenRel
		default:
			// Join modified variables: preserve relational ltLen if BOTH arms establish it (e.g. `quicksort.sift`'s t2/t3!).
			mod := b.st.modifiedVars(x.Body)
			if x.Else != nil {
				for v := range b.st.modifiedVars(x.Else) {
					mod[v] = true
				}
			}
			for v := range mod {
				if tIv, okT := thenEnv[v]; okT {
					if eIv, okE := elseEnv[v]; okE && tIv.spec.name == eIv.spec.name {
						env[v] = unionInterval(tIv, eIv)
					} else {
						delete(env, v)
					}
				} else {
					delete(env, v)
				}
				// Intersect rel.lt[v], rel.le[v], rel.ltVar[v], rel.leVar[v] across both branches!
				joinedLt := map[types.Object]bool{}
				for lv := range thenRel.lt[v] {
					if elseRel.lt[v][lv] {
						joinedLt[lv] = true
					}
				}
				joinedLe := map[types.Object]bool{}
				for lv := range thenRel.le[v] {
					if elseRel.le[v][lv] {
						joinedLe[lv] = true
					}
				}
				joinedLtV := map[types.Object]bool{}
				for bv := range thenRel.ltVar[v] {
					if elseRel.ltVar[v][bv] {
						joinedLtV[bv] = true
					}
				}
				joinedLeV := map[types.Object]bool{}
				for bv := range thenRel.leVar[v] {
					if elseRel.leVar[v][bv] {
						joinedLeV[bv] = true
					}
				}
				rel.dropInt(v)
				if len(joinedLt) > 0 {
					rel.lt[v] = joinedLt
				}
				if len(joinedLe) > 0 {
					rel.le[v] = joinedLe
				}
				if len(joinedLtV) > 0 {
					rel.ltVar[v] = joinedLtV
				}
				if len(joinedLeV) > 0 {
					rel.leVar[v] = joinedLeV
				}
			}
		}
	case *ast.RangeStmt:
		x.X = b.rewriteExpr(x.X, env, rel, localMin, maxAccessed, b.listsWithSiblingCalls(x.X))
		for v := range b.st.modifiedVars(x.Body) {
			delete(env, v)
			rel.dropInt(v)
		}
		bodyEnv, bodyRel := cloneEnv(env), rel.clone()
		if x.Key != nil {
			if kObj := b.r.object(x.Key); kObj != nil {
				if sp, ok := b.st.trackable(kObj); ok {
					bodyEnv[kObj] = intInterval{spec: sp, sLo: 0, sHi: maxLenBound}
				}
				if sel, ok := ast.Unparen(x.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" {
					if lObj := b.r.object(sel.X); lObj != nil && library(lObj.Type(), "List") {
						bodyRel.addLt(kObj, lObj)
					}
				}
			}
		}
		x.Body.List = b.walkStmtsWithHints(x.Body.List, bodyEnv, bodyRel, maps.Clone(localMin), nil)
	case *ast.SwitchStmt:
		if x.Init != nil {
			b.walkStmtHint(x.Init, env, rel, localMin, maxAccessed)
		}
		if x.Tag != nil {
			x.Tag = b.rewriteExpr(x.Tag, env, rel, localMin, maxAccessed, b.listsWithSiblingCalls(x.Tag))
		}
		for _, c := range x.Body.List {
			cc := c.(*ast.CaseClause)
			cc.Body = b.walkStmtsWithHints(cc.Body, cloneEnv(env), rel.clone(), maps.Clone(localMin), nil)
		}
	case *ast.TypeSwitchStmt:
		if x.Init != nil {
			b.walkStmtHint(x.Init, env, rel, localMin, maxAccessed)
		}
		for _, c := range x.Body.List {
			cc := c.(*ast.CaseClause)
			cc.Body = b.walkStmtsWithHints(cc.Body, cloneEnv(env), rel.clone(), maps.Clone(localMin), nil)
		}
	}
}

// listsWithSiblingCalls collects root variable objects that are passed to a non-read
// call (or mutated via an `*Owned` method) anywhere within the same atomic Go evaluation
// unit (e.g. `a, b = xs.At(n-1), xs.DropLastOwned()`).
// Per Go's Order of Evaluation spec, ALL function/method calls evaluate before non-call
// slice indexing `xs.Items[i]`; lowering `xs.At(n-1)` to `xs.Items[n-1]` alongside
// `xs.DropLastOwned()` would let `DropLastOwned()` zero `xs.Items[n-1]` BEFORE `xs.Items[n-1]`
// is read! Keeping `.At(...)` as a method call preserves strict left-to-right call ordering.
func (b *bceState) listsWithSiblingCalls(root ast.Node) map[types.Object]bool {
	if root == nil {
		return nil
	}
	var unsafe map[types.Object]bool
	markRoot := func(e ast.Expr) {
		if o := b.rootVarObj(e); o != nil {
			if unsafe == nil {
				unsafe = map[types.Object]bool{}
			}
			unsafe[o] = true
		}
	}
	ast.Inspect(root, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// Skip type conversions and pure builtins (`len`, `cap`).
		if tv, okT := b.r.info.Types[ast.Unparen(c.Fun)]; okT && tv.IsType() {
			return true
		}
		if id, okId := ast.Unparen(c.Fun).(*ast.Ident); okId {
			if _, isB := b.r.info.Uses[id].(*types.Builtin); isB {
				return true
			}
		}
		if sel, okSel := ast.Unparen(c.Fun).(*ast.SelectorExpr); okSel {
			if library(b.r.info.TypeOf(sel.X), "List") {
				switch sel.Sel.Name {
				case "At", "Len", "Get", "GetOr":
					return true // pure read on List receiver; still inspect args
				default:
					markRoot(sel.X)
				}
			}
			if pkg, okPkg := b.r.object(sel.X).(*types.PkgName); okPkg && pkg.Imported().Path() == "lang/rt" {
				return true // pure rt helper; inspect args only if any list is passed directly below
			}
		}
		// Any direct argument (or struct holding a List) passed to a call could be mutated
		// in-place before a sibling `xs.Items[i]` slice index evaluates!
		for _, a := range c.Args {
			markRoot(a)
		}
		if lit, isLit := ast.Unparen(c.Fun).(*ast.FuncLit); isLit {
			ast.Inspect(lit.Body, func(inner ast.Node) bool {
				if id, isId := inner.(*ast.Ident); isId {
					if o := b.r.info.Uses[id]; o != nil {
						if unsafe == nil {
							unsafe = map[types.Object]bool{}
						}
						unsafe[o] = true
					}
				}
				return true
			})
		}
		return true
	})
	return unsafe
}

// rootVarObj returns the base variable object of `x` or `x.Field1.Field2` (or unwrapped length-preserving call).
func (b *bceState) rootVarObj(e ast.Expr) types.Object {
	cur := ast.Unparen(e)
	for {
		switch x := cur.(type) {
		case *ast.Ident:
			return b.r.info.Uses[x]
		case *ast.SelectorExpr:
			cur = ast.Unparen(x.X)
		default:
			return b.unwrapLengthPreservingObj(cur)
		}
	}
}

func (b *bceState) rewriteExpr(e ast.Expr, env rangeEnv, rel *relEnv, localMin map[types.Object]int64, maxAccessed map[types.Object]int64, unsafeLists map[types.Object]bool) ast.Expr {
	if e == nil {
		return nil
	}
	switch x := e.(type) {
	case *ast.ParenExpr:
		x.X = b.rewriteExpr(x.X, env, rel, localMin, maxAccessed, unsafeLists)
	case *ast.UnaryExpr:
		x.X = b.rewriteExpr(x.X, env, rel, localMin, maxAccessed, unsafeLists)
	case *ast.BinaryExpr:
		if x.Op == token.LAND {
			x.X = b.rewriteExpr(x.X, env, rel, localMin, maxAccessed, unsafeLists)
			// Short-circuit `&&`: RHS executes ONLY when LHS is true!
			rhsEnv, rhsRel := cloneEnv(env), rel.clone()
			b.st.applyCond(x.X, true, rhsEnv)
			b.applyRelCond(x.X, true, rhsRel)
			x.Y = b.rewriteExpr(x.Y, rhsEnv, rhsRel, localMin, maxAccessed, unsafeLists)
			return x
		}
		if x.Op == token.LOR {
			x.X = b.rewriteExpr(x.X, env, rel, localMin, maxAccessed, unsafeLists)
			rhsEnv, rhsRel := cloneEnv(env), rel.clone()
			b.st.applyCond(x.X, false, rhsEnv)
			b.applyRelCond(x.X, false, rhsRel)
			x.Y = b.rewriteExpr(x.Y, rhsEnv, rhsRel, localMin, maxAccessed, unsafeLists)
			return x
		}
		x.X = b.rewriteExpr(x.X, env, rel, localMin, maxAccessed, unsafeLists)
		x.Y = b.rewriteExpr(x.Y, env, rel, localMin, maxAccessed, unsafeLists)
	case *ast.IndexExpr:
		x.X = b.rewriteExpr(x.X, env, rel, localMin, maxAccessed, unsafeLists)
		x.Index = b.rewriteExpr(x.Index, env, rel, localMin, maxAccessed, unsafeLists)
	case *ast.KeyValueExpr:
		x.Value = b.rewriteExpr(x.Value, env, rel, localMin, maxAccessed, unsafeLists)
	case *ast.CompositeLit:
		for i := range x.Elts {
			x.Elts[i] = b.rewriteExpr(x.Elts[i], env, rel, localMin, maxAccessed, unsafeLists)
		}
	case *ast.FuncLit:
		if x.Body != nil {
			x.Body.List = b.walkStmts(x.Body.List, rangeEnv{}, newRelEnv(), maps.Clone(b.minLen))
		}
	case *ast.CallExpr:
		for i := range x.Args {
			x.Args[i] = b.rewriteExpr(x.Args[i], env, rel, localMin, maxAccessed, unsafeLists)
		}
		sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
		if !ok {
			return x
		}
		sel.X = b.rewriteExpr(sel.X, env, rel, localMin, maxAccessed, unsafeLists)
		if sel.Sel.Name == "At" && len(x.Args) == 1 && library(b.r.info.TypeOf(sel.X), "List") && b.r.isPureSimpleArg(sel.X) {
			if unsafeLists != nil && unsafeLists[b.rootVarObj(sel.X)] {
				return x
			}
			if okB, maxC := b.isInBounds(sel.X, x.Args[0], env, rel, localMin); okB {
				if maxAccessed != nil && maxC >= 0 {
					if lObj := b.r.object(sel.X); lObj != nil && maxC > maxAccessed[lObj] {
						maxAccessed[lObj] = maxC
					}
				}
				b.r.counts["bce"]++
				return &ast.IndexExpr{
					X:     &ast.SelectorExpr{X: sel.X, Sel: ident("Items")},
					Index: x.Args[0],
				}
			}
		}
	}
	return e
}

// matchTopLevelAt returns `(listObj, idxObj)` when `e` is a direct `xs.At(idx)` call
// whose evaluation traps on out-of-bounds, proving `0 <= idx < len(xs)` after evaluation.
func (b *bceState) matchTopLevelAt(e ast.Expr) (types.Object, types.Object) {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return nil, nil
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "At" || !library(b.r.info.TypeOf(sel.X), "List") {
		return nil, nil
	}
	lObj := b.unwrapLengthPreservingObj(sel.X)
	iObj := b.r.object(c.Args[0])
	if lObj == nil || iObj == nil {
		return nil, nil
	}
	if _, okT := b.st.trackable(iObj); !okT {
		return nil, nil
	}
	return lObj, iObj
}

// loopModifiedVars returns variables truly modified inside `loop.Body`, excluding pure
// TCO self-assignments (`high := high__; ...; high__ = high`) where the top-of-loop alias
// is never reassigned anywhere in the loop body.
func (b *bceState) loopModifiedVars(loop *ast.ForStmt) map[types.Object]bool {
	aliasOf := map[types.Object]types.Object{}
	reassigned := map[types.Object]bool{}
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE {
				for _, l := range x.Lhs {
					if o := b.r.object(l); o != nil {
						reassigned[o] = true
					}
				}
			}
		case *ast.IncDecStmt:
			if o := b.r.object(x.X); o != nil {
				reassigned[o] = true
			}
		}
		return true
	})
	for _, s := range loop.Body.List {
		if es, isES := s.(*ast.ExprStmt); isES {
			if c, isC := ast.Unparen(es.X).(*ast.CallExpr); isC {
				if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "Check" {
					continue
				}
			}
		}
		a, ok := s.(*ast.AssignStmt)
		if !ok {
			break
		}
		if len(a.Lhs) == 1 && len(a.Rhs) == 1 && blank(a.Lhs[0]) {
			continue
		}
		if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			break
		}
		dst, src := b.r.object(a.Lhs[0]), b.r.object(a.Rhs[0])
		if dst != nil && src != nil && !reassigned[dst] {
			aliasOf[dst] = src
		}
	}
	mod := map[types.Object]bool{}
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IncDecStmt:
			if o := b.r.object(x.X); o != nil {
				mod[o] = true
			}
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				return true
			}
			for i, l := range x.Lhs {
				o := b.r.object(l)
				if o == nil {
					continue
				}
				if len(x.Lhs) == len(x.Rhs) {
					rObj := b.r.object(x.Rhs[i])
					if rObj == o || aliasOf[rObj] == o {
						continue // pure self-assignment (`high__ = high`)
					}
				}
				mod[o] = true
			}
		}
		return true
	})
	return mod
}

// unwrapLengthPreservingObj strips length-preserving list method calls (`a__.SwapOwned(...)`,
// `a__.SetOwned(...)`) and length-preserving function calls (`sift(a, ...)`, `heapify(a, ...)`)
// to find the underlying List variable whose length is <= e's.
func (b *bceState) unwrapLengthPreservingObj(e ast.Expr) types.Object {
	cur := ast.Unparen(e)
	for {
		if o := b.r.object(cur); o != nil && library(o.Type(), "List") {
			return o
		}
		c, ok := cur.(*ast.CallExpr)
		if !ok {
			return nil
		}
		fun := ast.Unparen(c.Fun)
		if sel, ok := fun.(*ast.SelectorExpr); ok && lengthPreservingListOp[sel.Sel.Name] {
			cur = ast.Unparen(sel.X)
			continue
		}
		if id, ok := fun.(*ast.Ident); ok {
			if callee := b.byObj[b.r.info.Uses[id]]; callee != nil {
				if pIdx, okP := b.retSameLenParam[callee]; okP && pIdx < len(c.Args) {
					cur = ast.Unparen(c.Args[pIdx])
					continue
				}
			}
		}
		return nil
	}
}

// inductiveLtLists checks whether a loop-mutated index `iv` (like `quicksort.sift`'s `i__`)
// satisfies `iv < len(lv)` inductively across the loop: starts `< len(lv)` in `entryRel`,
// and every reassignment `iv = rhs` inside `body` assigns a variable `rhs` that is proven
// `< len(lv)` assuming `iv < len(lv)` at loop entry!
func (b *bceState) inductiveLtLists(body *ast.BlockStmt, iv types.Object, entryEnv rangeEnv, entryRel, curRel *relEnv) map[types.Object]bool {
	// Require `iv` to have a single assignment `iv = rhsVar` in body, where `iv` is known >= 0 at entry.
	eIv, hasE := entryEnv[iv]
	if !hasE || eIv.spec.unsigned || eIv.sLo < 0 {
		return nil
	}
	var rhsVar types.Object
	assigns := 0
	ast.Inspect(body, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok != token.DEFINE {
			for i, l := range a.Lhs {
				if b.r.object(l) == iv {
					assigns++
					if len(a.Lhs) == len(a.Rhs) {
						rhsVar = b.r.object(a.Rhs[i])
					}
				}
			}
		}
		return true
	})
	if assigns != 1 || rhsVar == nil {
		return nil
	}
	out := map[types.Object]bool{}
	for _, lists := range curRel.le {
		if len(lists) == 0 {
			continue
		}
		entryOk := true
		for lv := range lists {
			if !entryRel.isLt(iv, lv) {
				entryOk = false
				break
			}
		}
		if !entryOk {
			continue
		}
		// Simulate one abstract turn assuming `iv < lv` for all `lv in lists` and check if `rhsVar < lv`!
		simRel := curRel.clone()
		for lv := range lists {
			simRel.addLt(iv, lv)
		}
		for _, st := range body.List {
			if ifs, isIf := st.(*ast.IfStmt); isIf && ifs.Else != nil {
				thenR, elseR := simRel.clone(), simRel.clone()
				b.applyRelCond(ifs.Cond, true, thenR)
				b.applyRelCond(ifs.Cond, false, elseR)
				for _, ts := range ifs.Body.List {
					if a, ok := ts.(*ast.AssignStmt); ok {
						b.updateRelAssign(a, entryEnv, thenR)
					}
				}
				if eb, ok := ifs.Else.(*ast.BlockStmt); ok {
					for _, es := range eb.List {
						if a, ok := es.(*ast.AssignStmt); ok {
							b.updateRelAssign(a, entryEnv, elseR)
						}
					}
				}
				for v := range b.st.modifiedVars(ifs) {
					joined := map[types.Object]bool{}
					for lv := range thenR.lt[v] {
						if elseR.lt[v][lv] {
							joined[lv] = true
						}
					}
					simRel.dropInt(v)
					if len(joined) > 0 {
						simRel.lt[v] = joined
					}
				}
			}
		}
		for lv := range lists {
			if simRel.isLt(rhsVar, lv) {
				out[lv] = true
			}
		}
	}
	return out
}

// ---- stackFilled: stack-promote small fixed-size zero-initialized rt.Filled(N, 0) ----

// isSmallStackElem reports whether t is a pointer-free scalar type safe for small stack
// scratch arrays (`[32]T` in `firstCopy`, loop-hoisted `[N]T` in `stackFilled`).
func isSmallStackElem(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat) != 0
	}
	return false
}

// isPureValueType reports whether t contains zero pointers, slices, maps, interfaces,
// funcs, or channels anywhere (so returning a value of type t can never alias a local buffer).
func isPureValueType(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat) != 0
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if !isPureValueType(u.Field(i).Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return isPureValueType(u.Elem())
	}
	return false
}

// stackFilled rewrites `rt.Filled(constN, zeroVal)` (where `1 <= constN <= 256` and `zeroVal`
// is a compile-time zero literal like `rt.U32(0)`, `rt.Int(0)`, `float64(0)`, `false`, `""`)
// directly into `rt.List[T]{Items: new([constN]T)[:]}`.
//
// Furthermore, when such a fixed-size scalar buffer is created inside a `for` loop and
// consumed solely by a call chain whose outermost call returns a pointer-free value type
// (e.g. `crypto_sha1.processBlocks` passing `filled(80, 0)` into `rounds(expand(loadBlock(...)))`
// returning `State`), `stackFilled` hoists `var buf__sfK [N]T` before the `for` loop and
// clears+reuses it each iteration — eliminating O(blocks) heap allocations completely!
func (r *refiner) stackFilled(file *ast.File) {
	// Index non-global-escaping top-level functions (functions that never write globals or launch closures/goroutines).
	safeFn := map[types.Object]bool{}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		obj := r.info.Defs[fn.Name]
		if obj == nil {
			continue
		}
		clean := true
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if !clean {
				return false
			}
			switch x := n.(type) {
			case *ast.FuncLit, *ast.GoStmt, *ast.SendStmt:
				clean = false
			case *ast.AssignStmt:
				for _, l := range x.Lhs {
					if o := r.object(l); o != nil && o.Parent() == r.pkgScope(fn) {
						clean = false
					}
				}
			}
			return clean
		})
		if clean {
			safeFn[obj] = true
		}
	}

	matchZeroFilled := func(c *ast.CallExpr) (int64, types.Type, ast.Expr, bool) {
		if len(c.Args) != 2 {
			return 0, nil, nil, false
		}
		fun := ast.Unparen(c.Fun)
		if ix, isIx := fun.(*ast.IndexExpr); isIx {
			fun = ast.Unparen(ix.X)
		}
		sel, ok := fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Filled" || !isRTPkg(r, sel.X) {
			return 0, nil, nil, false
		}
		st := &arithState{r: r}
		n, _, neg, okN := st.constInt(c.Args[0])
		if !okN || neg || n < 1 || n > 256 {
			return 0, nil, nil, false
		}
		if !isZeroValExpr(st, c.Args[1]) {
			return 0, nil, nil, false
		}
		elemT := listElemType(r.info.TypeOf(c))
		elemExpr := typeToASTExpr(elemT)
		if elemExpr == nil {
			return 0, nil, nil, false
		}
		return n, elemT, elemExpr, true
	}

	// Pass 1: hoist loop-local temporary fixed-size scalar buffers consumed by pure value-returning chains.
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		eachListIn(fn.Body, func(list []ast.Stmt) []ast.Stmt {
			list = slices.Clone(list)
			for i := 0; i < len(list); i++ {
				fs, ok := list[i].(*ast.ForStmt)
				if !ok || fs.Body == nil {
					continue
				}
				var hoisted []ast.Stmt
				// Walk statements inside fs.Body (skipping nested FuncLits) looking for safe hoist targets.
				var visitList func(stmts []ast.Stmt) []ast.Stmt
				visitList = func(stmts []ast.Stmt) []ast.Stmt {
					stmts = slices.Clone(stmts)
					for si := 0; si < len(stmts); si++ {
						switch st := stmts[si].(type) {
						case *ast.IfStmt:
							if st.Body != nil {
								st.Body.List = visitList(st.Body.List)
							}
							if eb, ok := st.Else.(*ast.BlockStmt); ok {
								eb.List = visitList(eb.List)
							}
						case *ast.BlockStmt:
							st.List = visitList(st.List)
						case *ast.AssignStmt:
							if len(st.Rhs) == 0 {
								continue
							}
							// Check each RHS expression for a single safe-hoist Filled call inside a value-returning call chain.
							var clears []ast.Stmt
							for ri := range st.Rhs {
								if c := findHoistableFilledInCall(r, st.Rhs[ri], safeFn, matchZeroFilled); c != nil {
									n, elemT, elemExpr, ok := matchZeroFilled(c)
									if !ok || !isSmallStackElem(elemT) {
										continue
									}
									r.temps++
									bufName := "buf__sf" + strconv.Itoa(r.temps)
									nLit := &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(n, 10)}
									hoisted = append(hoisted, &ast.DeclStmt{Decl: &ast.GenDecl{
										Tok: token.VAR,
										Specs: []ast.Spec{&ast.ValueSpec{
											Names: []*ast.Ident{ident(bufName)},
											Type:  &ast.ArrayType{Len: nLit, Elt: cloneExprPlain(elemExpr)},
										}},
									}})
									clears = append(clears, &ast.ExprStmt{X: &ast.CallExpr{
										Fun:  ident("clear"),
										Args: []ast.Expr{&ast.SliceExpr{X: ident(bufName)}},
									}})
									rep := &ast.CompositeLit{
										Type: &ast.IndexExpr{
											X:     &ast.SelectorExpr{X: ident("rt"), Sel: ident("List")},
											Index: cloneExprPlain(elemExpr),
										},
										Elts: []ast.Expr{&ast.KeyValueExpr{
											Key:   ident("Items"),
											Value: &ast.SliceExpr{X: ident(bufName)},
										}},
									}
									st.Rhs[ri] = replaceExprNode(st.Rhs[ri], c, rep)
									r.counts["stack-filled"]++
								}
							}
							if len(clears) > 0 {
								stmts = slices.Insert(stmts, si, clears...)
								si += len(clears)
							}
						}
					}
					return stmts
				}
				fs.Body.List = visitList(fs.Body.List)
				if len(hoisted) > 0 {
					list = slices.Insert(list, i, hoisted...)
					i += len(hoisted)
				}
			}
			return list
		})
	}

	// Pass 2: promote any remaining `rt.Filled(constN, zero)` to `rt.List[T]{Items: new([N]T)[:]}`.
	var rw func(e ast.Expr) ast.Expr
	rw = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		walkExprChildren(e, rw)
		c, ok := e.(*ast.CallExpr)
		if !ok {
			return e
		}
		n, _, elemExpr, ok := matchZeroFilled(c)
		if !ok {
			return e
		}
		nLit := &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(n, 10)}
		// Emit `rt.List[T]{Items: new([N]T)[:]}`
		r.counts["stack-filled"]++
		return &ast.CompositeLit{
			Type: &ast.IndexExpr{
				X:     &ast.SelectorExpr{X: ident("rt"), Sel: ident("List")},
				Index: elemExpr,
			},
			Elts: []ast.Expr{
				&ast.KeyValueExpr{
					Key: ident("Items"),
					Value: &ast.SliceExpr{
						X: &ast.CallExpr{
							Fun:  ident("new"),
							Args: []ast.Expr{&ast.ArrayType{Len: nLit, Elt: cloneExprPlain(elemExpr)}},
						},
					},
				},
			},
		}
	}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			rewriteNodeExprs(fn.Body, rw)
		}
	}
}

func (r *refiner) pkgScope(fn *ast.FuncDecl) *types.Scope {
	if obj := r.info.Defs[fn.Name]; obj != nil {
		return obj.Parent()
	}
	return nil
}

// findHoistableFilledInCall locates a `rt.Filled(constN, 0)` call nested strictly inside a
// chain of safe top-level function calls whose enclosing call returns a pointer-free value type.
func findHoistableFilledInCall(
	r *refiner,
	expr ast.Expr,
	safeFn map[types.Object]bool,
	match func(*ast.CallExpr) (int64, types.Type, ast.Expr, bool),
) *ast.CallExpr {
	var search func(e ast.Expr, underPureValue bool) *ast.CallExpr
	search = func(e ast.Expr, underPureValue bool) *ast.CallExpr {
		e = ast.Unparen(e)
		c, ok := e.(*ast.CallExpr)
		if !ok {
			return nil
		}
		if _, _, _, okM := match(c); okM {
			if underPureValue {
				return c
			}
			return nil
		}
		id, ok := ast.Unparen(c.Fun).(*ast.Ident)
		if !ok {
			return nil
		}
		obj := r.info.Uses[id]
		if !safeFn[obj] {
			return nil
		}
		nextPure := underPureValue || isPureValueType(r.info.TypeOf(c))
		for _, a := range c.Args {
			if hit := search(a, nextPure); hit != nil {
				return hit
			}
		}
		return nil
	}
	return search(expr, false)
}

func replaceExprNode(root, target, rep ast.Expr) ast.Expr {
	if root == target {
		return rep
	}
	var rw func(e ast.Expr) ast.Expr
	rw = func(e ast.Expr) ast.Expr {
		if e == target {
			return rep
		}
		if e != nil {
			walkExprChildren(e, rw)
		}
		return e
	}
	return rw(root)
}

func isZeroValExpr(st *arithState, e ast.Expr) bool {
	if s, u, neg, ok := st.constInt(e); ok && !neg && s == 0 && u == 0 {
		return true
	}
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.BasicLit:
		return (x.Kind == token.INT && x.Value == "0") ||
			(x.Kind == token.FLOAT && (x.Value == "0.0" || x.Value == "0")) ||
			(x.Kind == token.STRING && x.Value == `""`)
	case *ast.Ident:
		return x.Name == "false"
	case *ast.CallExpr:
		if len(x.Args) == 1 {
			return isZeroValExpr(st, x.Args[0])
		}
	}
	return false
}

// typeToASTExpr builds a clean Go AST type expression for scalar `lang/rt` and basic types.
func typeToASTExpr(t types.Type) ast.Expr {
	if t == nil {
		return nil
	}
	t = types.Unalias(t)
	if b, ok := t.(*types.Basic); ok {
		switch b.Kind() {
		case types.Bool:
			return ident("bool")
		case types.Float64:
			return ident("float64")
		case types.String:
			return ident("string")
		case types.Int:
			return ident("int")
		}
		return nil
	}
	if named, ok := t.(*types.Named); ok && named.Obj().Pkg() != nil {
		if named.Obj().Pkg().Path() == "lang/rt" && named.TypeArgs() == nil {
			return &ast.SelectorExpr{X: ident("rt"), Sel: ident(named.Obj().Name())}
		}
		if named.Obj().Pkg().Name() == "main" && named.TypeArgs() == nil {
			return ident(named.Obj().Name())
		}
	}
	return nil
}
