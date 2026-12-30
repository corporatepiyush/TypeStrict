// Whole-program linear container-slot and exclusive recursive-tree ownership (`linearContainers`).
//
// `inPlace` (`unique.go`) tracks lists and dictionaries held in local variables and plain
// struct fields, but conservatively stops at:
//  1. Values stored inside a `Dict[K, V]` where `V` is a sealed union holding collections
//     (e.g. `roaringbitmap`: `Dict[Int, Container]`, `basic`: `Dict[string, Value]`).
//  2. Recursive tree structures where a node holds `List[Child]` or `Dict[K, Child]`
//     (e.g. `xarray`: `X__node.Slots`, `patriciatrie`: `Node.Edges`, `sync_fs`: `Dir.Entries`).
//
// `linearContainers` proves when every instance of a container/tree type group `G` in the
// entire program obeys strict linearity (single live owner, zero persistent snapshots
// reaching mutators, zero cross-slot aliasing, zero escapes to `any`/generics/closures/
// goroutines). Only when EVERY condition is verified across the whole program does it
// rewrite remaining persistent mutators on `G` into their `*Owned` forms (cloning any
// read-only non-empty global template list like `xarray.fresh_` once per new node).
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

func lcDbg(format string, args ...any) {
	if os.Getenv("REFINE_CONTAINERS_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "[linearContainers] "+format+"\n", args...)
	}
}

// linearContainers runs after `inPlace` and `firstCopy` to promote provably-linear
// container-slot and recursive-tree updates to in-place `*Owned` forms.
func (r *refiner) linearContainers(file *ast.File) {
	// Quick exit when no persistent mutator calls remain anywhere in the program.
	remaining := r.findPersistentMutators(file)
	if len(remaining) == 0 {
		return
	}
	lc := newLinearChecker(r, file, remaining)
	// Try Case A: non-recursive Dict[K, Union] value-field ownership (roaringbitmap, basic).
	lc.proveDictValueGroups()
	// Try Case B: recursive tree node ownership (xarray, patriciatrie, sync_fs, async_fs).
	lc.proveRecursiveTreeGroups()
}

type mutSite struct {
	fn   *ast.FuncDecl
	call *ast.CallExpr
	sel  *ast.SelectorExpr
	recv ast.Expr
	op   string
	typ  types.Type // List[E] or Dict[K, V]
}

func (r *refiner) findPersistentMutators(file *ast.File) []mutSite {
	var out []mutSite
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
			if !ok || ownedForm[sel.Sel.Name] == "" {
				return true
			}
			rt := r.info.TypeOf(sel.X)
			if rt == nil || !isList(rt) {
				return true
			}
			out = append(out, mutSite{fn: fn, call: c, sel: sel, recv: sel.X, op: sel.Sel.Name, typ: rt})
			return true
		})
	}
	return out
}

type linearChecker struct {
	r         *refiner
	file      *ast.File
	remaining []mutSite
	funcs     map[types.Object]*ast.FuncDecl
	fnByDecl  map[*ast.FuncDecl]types.Object
	unions    map[*types.Named][]*types.Named // sealed union interface -> concrete variant structs
	variantOf map[*types.Named]*types.Named   // concrete variant struct -> sealed union interface
	callGraph map[types.Object]map[types.Object]bool
	asValue   map[types.Object]bool
	globals   map[types.Object]globalKind
	tagOnly   map[types.Object]bool
	lentLits  map[*ast.FuncLit]bool
	rewritten map[*ast.CallExpr]bool
}

type globalKind int

const (
	globalUnknown globalKind = iota
	globalEmpty              // empty union variant or struct with only empty ListOf()/NewDict()
	globalList               // immutable package-level List initialized once in main() (cloneable)
)

func newLinearChecker(r *refiner, file *ast.File, remaining []mutSite) *linearChecker {
	lc := &linearChecker{
		r:         r,
		file:      file,
		remaining: remaining,
		funcs:     map[types.Object]*ast.FuncDecl{},
		fnByDecl:  map[*ast.FuncDecl]types.Object{},
		unions:    map[*types.Named][]*types.Named{},
		variantOf: map[*types.Named]*types.Named{},
		callGraph: map[types.Object]map[types.Object]bool{},
		asValue:   map[types.Object]bool{},
		globals:   map[types.Object]globalKind{},
		tagOnly:   map[types.Object]bool{},
		lentLits:  map[*ast.FuncLit]bool{},
		rewritten: map[*ast.CallExpr]bool{},
	}
	lc.indexProgram()
	return lc
}

func (lc *linearChecker) indexProgram() {
	// 1. Index top-level functions & sealed unions (interface with an `is...` marker method).
	var mainTypes []*types.Named
	for _, d := range lc.file.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			if x.Recv == nil && x.Body != nil {
				if obj := lc.r.info.Defs[x.Name]; obj != nil {
					lc.funcs[obj] = x
					lc.fnByDecl[x] = obj
				}
			}
		case *ast.GenDecl:
			if x.Tok == token.TYPE {
				for _, sp := range x.Specs {
					ts := sp.(*ast.TypeSpec)
					if obj := lc.r.info.Defs[ts.Name]; obj != nil {
						if named, ok := obj.Type().(*types.Named); ok {
							mainTypes = append(mainTypes, named)
						}
					}
				}
			}
		}
	}
	// Map sealed unions to their concrete variant structs.
	var unionIfaces []*types.Named
	for _, nt := range mainTypes {
		if iface, ok := nt.Underlying().(*types.Interface); ok && isSealedUnion(iface) {
			unionIfaces = append(unionIfaces, nt)
		}
	}
	for _, nt := range mainTypes {
		if _, ok := nt.Underlying().(*types.Struct); !ok {
			continue
		}
		for _, u := range unionIfaces {
			if types.Implements(nt, u.Underlying().(*types.Interface)) {
				lc.unions[u] = append(lc.unions[u], nt)
				lc.variantOf[nt] = u
			}
		}
	}

	// 2. Build call graph, asValue set, and lent function literals (Fold/Map/Filter/etc.).
	called := map[*ast.Ident]bool{}
	for fnObj, fn := range lc.funcs {
		lc.callGraph[fnObj] = map[types.Object]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fun := ast.Unparen(c.Fun)
			switch ix := fun.(type) {
			case *ast.IndexExpr:
				fun = ast.Unparen(ix.X)
			case *ast.IndexListExpr:
				fun = ast.Unparen(ix.X)
			}
			if id, ok := fun.(*ast.Ident); ok {
				called[id] = true
				if target := lc.r.info.Uses[id]; target != nil && lc.funcs[target] != nil {
					lc.callGraph[fnObj][target] = true
				}
			}
			if sel, ok := fun.(*ast.SelectorExpr); ok {
				if isList(lc.r.info.TypeOf(sel.X)) && runs[sel.Sel.Name] {
					for _, a := range c.Args {
						if lit, ok := ast.Unparen(a).(*ast.FuncLit); ok {
							lc.lentLits[lit] = true
						}
					}
				} else if pkg, ok := lc.r.object(sel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" && (sel.Sel.Name == "Generate" || sel.Sel.Name == "Build") {
					for _, a := range c.Args {
						if lit, ok := ast.Unparen(a).(*ast.FuncLit); ok {
							lc.lentLits[lit] = true
						}
					}
				}
			}
			return true
		})
	}
	for id, obj := range lc.r.info.Uses {
		if lc.funcs[obj] != nil && !called[id] {
			lc.asValue[obj] = true
		}
	}

	// 3. Identify pure tag-only functions (e.g. `isEmpty(x X) bool` whose body only
	//    switches on `x.(type)` without accessing any field of any variant).
	for fnObj, fn := range lc.funcs {
		if lc.isTagOnlyFunc(fn) {
			lc.tagOnly[fnObj] = true
		}
	}

	// 4. Classify package-level globals initialized once in main()'s setup prefix.
	lc.classifyGlobals()
}

func isSealedUnion(iface *types.Interface) bool {
	hasMarker := false
	for m := range iface.Methods() {
		if strings.HasPrefix(m.Name(), "is") && m.Type().(*types.Signature).Params().Len() == 0 && m.Type().(*types.Signature).Results().Len() == 0 {
			hasMarker = true
		}
	}
	return hasMarker
}

func (lc *linearChecker) isTagOnlyFunc(fn *ast.FuncDecl) bool {
	if fn.Body == nil || len(fn.Body.List) != 1 || fn.Type.Params == nil {
		return false
	}
	ts, ok := fn.Body.List[0].(*ast.TypeSwitchStmt)
	if !ok || ts.Init != nil {
		return false
	}
	// Check every case only discards the switch var and returns a bool/int literal.
	for _, c := range ts.Body.List {
		cc := c.(*ast.CaseClause)
		for _, st := range cc.Body {
			switch x := st.(type) {
			case *ast.AssignStmt:
				if len(x.Lhs) != 1 || !blank(x.Lhs[0]) {
					return false
				}
			case *ast.ReturnStmt:
				if len(x.Results) != 1 {
					return false
				}
				switch e := ast.Unparen(x.Results[0]).(type) {
				case *ast.BasicLit:
				case *ast.Ident:
					if e.Name != "true" && e.Name != "false" {
						return false
					}
				default:
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}

func (lc *linearChecker) classifyGlobals() {
	setup := findMainSetup(lc.file)
	if setup == nil {
		return
	}
	// Count writes and address-takes across the file.
	writes := map[types.Object]int{}
	addressed := map[types.Object]bool{}
	ast.Inspect(lc.file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if o := lc.r.object(l); o != nil {
					writes[o]++
				}
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := lc.r.object(x.X); o != nil {
					addressed[o] = true
				}
			}
		}
		return true
	})
	for _, s := range setup.List {
		a, ok := s.(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		obj := lc.r.object(a.Lhs[0])
		if obj == nil || writes[obj] != 1 || addressed[obj] {
			continue
		}
		v, ok := obj.(*types.Var)
		if !ok || v.Parent() != v.Pkg().Scope() {
			continue
		}
		if lc.isEmptyInitExpr(a.Rhs[0]) {
			lc.globals[obj] = globalEmpty
		} else if library(obj.Type(), "List") {
			lc.globals[obj] = globalList
		}
	}
}

func (lc *linearChecker) isEmptyInitExpr(e ast.Expr) bool {
	e = ast.Unparen(e)
	// Any expression whose Go type holds no mutable slice/dict storage (scalars, strings,
	// scalar conversions like `rt.Int(0)` / `float64(0)`) is trivially empty/immutable.
	if t := lc.r.info.TypeOf(e); t != nil && !holdsStorage(t, map[types.Type]bool{}) {
		return true
	}
	switch x := e.(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		if o := lc.r.info.Uses[x]; o != nil {
			if _, isConst := o.(*types.Const); isConst || o.Name() == "true" || o.Name() == "false" {
				return true
			}
			return lc.globals[o] == globalEmpty
		}
	case *ast.CompositeLit:
		// All fields must be empty (collection-free scalars or empty ListOf()/NewDict()).
		for _, el := range x.Elts {
			val := el
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				val = kv.Value
			}
			if !lc.isEmptyInitExpr(val) {
				return false
			}
		}
		return true
	case *ast.CallExpr:
		fun := ast.Unparen(x.Fun)
		if ix, ok := fun.(*ast.IndexExpr); ok {
			fun = ast.Unparen(ix.X)
		}
		if ix, ok := fun.(*ast.IndexListExpr); ok {
			fun = ast.Unparen(ix.X)
		}
		if sel, ok := fun.(*ast.SelectorExpr); ok {
			if pkg, ok := lc.r.object(sel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
				if sel.Sel.Name == "ListOf" && len(x.Args) == 0 {
					return true
				}
				if sel.Sel.Name == "NewDict" {
					return true
				}
			}
		}
	}
	return false
}

func (lc *linearChecker) reaches(from, target types.Object) bool {
	seen := map[types.Object]bool{}
	var dfs func(cur types.Object) bool
	dfs = func(cur types.Object) bool {
		for next := range lc.callGraph[cur] {
			if next == target {
				return true
			}
			if !seen[next] {
				seen[next] = true
				if dfs(next) {
					return true
				}
			}
		}
		return false
	}
	return dfs(from)
}

// ---- Case A: Non-Recursive Dict[K, Union] Value-Field Ownership ----

// proveDictValueGroups handles non-recursive `Dict[K, V]` where `V` is a sealed union
// whose variants hold mutable collections (`roaringbitmap`: `Dict[Int, Container]`,
// `basic`: `Dict[string, Value]`).
func (lc *linearChecker) proveDictValueGroups() {
	// Find every sealed union U that appears as the value type V of a `rt.Dict[K, U]`
	// and has at least one variant holding a List/Dict (non-recursively: none of U's
	// variants contain U or Dict[K, U]).
	dictTypes := map[*types.Named]*types.Named{} // union U -> Dict[K, U] named type
	ast.Inspect(lc.file, func(n ast.Node) bool {
		e, ok := n.(ast.Expr)
		if !ok {
			return true
		}
		t := lc.r.info.TypeOf(e)
		if t == nil {
			return true
		}
		named, ok := types.Unalias(t).(*types.Named)
		if !ok || !library(named, "Dict") || named.TypeArgs() == nil || named.TypeArgs().Len() != 2 {
			return true
		}
		valT, ok := types.Unalias(named.TypeArgs().At(1)).(*types.Named)
		if !ok || len(lc.unions[valT]) == 0 {
			return true
		}
		dictTypes[valT] = named
		return true
	})

	for unionT, dictT := range dictTypes {
		// Require non-recursive union (variants hold Lists/scalars, NOT unionT or dictT).
		// Recursive unions (like Entry -> Dir -> Dict[string, Entry]) are handled by Case B.
		if lc.unionMentionsType(unionT, unionT) || lc.unionMentionsType(unionT, dictT) {
			continue
		}
		// Collect which concrete variants of unionT hold a List field that actually has
		// a remaining persistent mutator (unmutated List fields like `Value__func.Params`
		// are never modified in place and need no exclusivity restriction).
		var colVariants []*types.Named
		var targetSites []mutSite
		seenSite := map[*ast.CallExpr]bool{}
		for _, v := range lc.unions[unionT] {
			st := v.Underlying().(*types.Struct)
			hasMutList := false
			for field := range st.Fields() {
				if !library(field.Type(), "List") {
					continue
				}
				for _, ms := range lc.remaining {
					if !lc.rewritten[ms.call] && types.Identical(ms.typ, field.Type()) {
						hasMutList = true
						if !seenSite[ms.call] {
							seenSite[ms.call] = true
							targetSites = append(targetSites, ms)
						}
					}
				}
			}
			if hasMutList {
				colVariants = append(colVariants, v)
			}
		}
		if len(colVariants) == 0 || len(targetSites) == 0 {
			continue
		}
		if lc.verifyNonRecDictUnion(unionT, dictT, colVariants, targetSites) {
			for _, ms := range targetSites {
				ms.sel.Sel = ident(ownedForm[ms.op])
				lc.rewritten[ms.call] = true
				lc.r.counts["in-place"]++
				lc.r.counts["linear-containers"]++
			}
		}
	}
}

func (lc *linearChecker) unionMentionsType(unionT, needle *types.Named) bool {
	seen := map[types.Type]bool{}
	var has func(t types.Type) bool
	has = func(t types.Type) bool {
		if t == nil || seen[t] {
			return false
		}
		seen[t] = true
		t = types.Unalias(t)
		if types.Identical(t, needle) {
			return true
		}
		switch x := t.(type) {
		case *types.Named:
			if ta := x.TypeArgs(); ta != nil {
				for i := 0; i < ta.Len(); i++ {
					if has(ta.At(i)) {
						return true
					}
				}
			}
			if _, isIface := x.Underlying().(*types.Interface); isIface && len(lc.unions[x]) > 0 {
				for _, v := range lc.unions[x] {
					if has(v) {
						return true
					}
				}
				return false
			}
			return has(x.Underlying())
		case *types.Struct:
			for f := range x.Fields() {
				if has(f.Type()) {
					return true
				}
			}
		case *types.Slice:
			return has(x.Elem())
		case *types.Pointer:
			return has(x.Elem())
		}
		return false
	}
	for _, v := range lc.unions[unionT] {
		st := v.Underlying().(*types.Struct)
		for f := range st.Fields() {
			if has(f.Type()) {
				return true
			}
		}
	}
	return false
}

// verifyNonRecDictUnion proves all 5 soundness conditions (A1–A5) for mutating collection
// fields inside variants `colVariants` of sealed union `unionT` stored in `dictT`.
func (lc *linearChecker) verifyNonRecDictUnion(unionT, dictT *types.Named, colVariants []*types.Named, sites []mutSite) bool {
	isColVar := func(t types.Type) bool {
		if t == nil {
			return false
		}
		for _, cv := range colVariants {
			if types.Identical(types.Unalias(t), cv) {
				return true
			}
		}
		return false
	}
	isUnionOrDict := func(t types.Type) bool {
		if t == nil {
			return false
		}
		t = types.Unalias(t)
		return types.Identical(t, unionT) || types.Identical(t, dictT) || isColVar(t)
	}

	// A1: No escapes to `any`, generics, non-lent closures, goroutines, channels, or asValue funcs.
	for fnObj, fn := range lc.funcs {
		if lc.asValue[fnObj] && lc.sigMentionsAny(fnObj, isUnionOrDict) {
			lcDbg("DictUnion %s: fail A1 asValue %s", unionT.Obj().Name(), fnObj.Name())
			return false
		}
		if fn.Type.TypeParams != nil && lc.bodyMentionsAny(fn.Body, isUnionOrDict) {
			lcDbg("DictUnion %s: fail A1 generic %s", unionT.Obj().Name(), fn.Name.Name)
			return false
		}
	}
	escaped := false
	ast.Inspect(lc.file, func(n ast.Node) bool {
		if escaped {
			return false
		}
		switch x := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt:
			if lc.bodyMentionsAny(x, isUnionOrDict) {
				escaped = true
			}
		case *ast.FuncLit:
			if !lc.lentLits[x] && immediateCallLit(lc.file, x) {
				return true
			}
			if !lc.lentLits[x] && lc.capturesMatching(x, isUnionOrDict) {
				escaped = true
			}
		case *ast.CompositeLit:
			// Must not store unionT/colVariant inside a List or another Dict type.
			t := lc.r.info.TypeOf(x)
			if t != nil && (library(t, "List") || (library(t, "Dict") && !types.Identical(t, dictT))) {
				for _, el := range x.Elts {
					if isUnionOrDict(lc.r.info.TypeOf(el)) {
						escaped = true
					}
				}
			}
		case *ast.CallExpr:
			// Check no conversion/boxing of unionT into `any` (empty interface) or another container.
			if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
				if library(lc.r.info.TypeOf(sel.X), "List") && (sel.Sel.Name == "Append" || sel.Sel.Name == "AppendOwned" || sel.Sel.Name == "Set" || sel.Sel.Name == "SetOwned") {
					for _, a := range x.Args {
						if isUnionOrDict(lc.r.info.TypeOf(a)) {
							escaped = true
						}
					}
				}
			}
		}
		return !escaped
	})
	if escaped {
		lcDbg("DictUnion %s: fail A1 escaped", unionT.Obj().Name())
		return false
	}

	// Find functions that contain our target mutSites (mutator funcs) and their direct callers.
	mutFns := map[types.Object]bool{}
	for _, ms := range sites {
		fnObj := lc.fnByDecl[ms.fn]
		if fnObj == nil {
			return false
		}
		mutFns[fnObj] = true
		// A5: Verify inside ms.fn that ms.recv is dead after ms.call and not captured.
		if !lc.mutSiteDeadAfter(ms) {
			lcDbg("DictUnion %s: fail A5 mutSiteDeadAfter %s.%s", unionT.Obj().Name(), ms.fn.Name.Name, ms.op)
			return false
		}
	}

	// A4a: Check EVERY update and Clone on `dictT` across the entire program!
	//  - Persistent `Set`/`Remove` on `dictT` is forbidden (means a snapshot may share leaves!).
	//  - `Clone()` on `dictT` is allowed ONLY inside a function `cloneFn` that ONLY inserts
	//    collection-free variants (like `Value__scalar`) AND whose every caller (a) never
	//    escapes the cloned Dict AND (b) never transitively reaches any function in `mutFns`!
	cloneFns := map[types.Object]bool{}
	dictOk := true
	for fnObj, fn := range lc.funcs {
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if !dictOk {
				return false
			}
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			rt := lc.r.info.TypeOf(sel.X)
			if rt == nil || !types.Identical(types.Unalias(rt), dictT) {
				return true
			}
			switch sel.Sel.Name {
			case "Set", "Remove":
				// Persistent Dict update still present -> unsafe to mutate inner Lists in place!
				dictOk = false
			case "Clone":
				cloneFns[fnObj] = true
			case "SetOwned", "ChangeOwned":
				// A3: Verify the stored value is NEVER copied from another key of a Dict[K, U]!
				// Allowed values:
				//   (1) scalar/collection-free variant literal (e.g. Value__scalar, Value__func),
				//   (2) fresh colVariant composite literal whose List field is fresh or from same-key Get,
				//   (3) call to a pure helper (like addTo/setBit) whose List arg came from same-key Get.
				if sel.Sel.Name == "SetOwned" && len(c.Args) == 2 {
					if !lc.isExclusiveDictStore(fn, sel.X, c.Args[0], c.Args[1], dictT, colVariants, mutFns) {
						dictOk = false
					}
				} else if sel.Sel.Name == "ChangeOwned" && len(c.Args) == 2 {
					// ChangeOwned receives the exact slot's Option[V] in one walk -> inherently same-key!
					// Just verify the callback doesn't store the old value into an outer variable.
				}
			}
			return dictOk
		})
		if !dictOk {
			lcDbg("DictUnion %s: fail A4 dictOk in %s", unionT.Obj().Name(), fn.Name.Name)
			return false
		}
	}

	// Verify every `cloneFn` (e.g. `basic.bindFuncParams`) is a strictly scoped read-only borrow
	// with respect to `colVariants`:
	for cf := range cloneFns {
		fn := lc.funcs[cf]
		// Must not insert any colVariant into the cloned dict.
		insertsColVar := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && len(c.Args) == 2 {
				if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && (sel.Sel.Name == "SetOwned" || sel.Sel.Name == "Set") {
					if types.Identical(types.Unalias(lc.r.info.TypeOf(sel.X)), dictT) && isColVar(lc.r.info.TypeOf(c.Args[1])) {
						insertsColVar = true
					}
				}
			}
			return !insertsColVar
		})
		if insertsColVar {
			lcDbg("DictUnion %s: fail A4 cloneFn insertsColVar %s", unionT.Obj().Name(), cf.Name())
			return false
		}
		// Every caller of `cf` must keep the cloned Dict local (dead at return) and never
		// transitively call any function in `mutFns`.
		if !lc.verifyScopedBorrowCallers(cf, dictT, mutFns) {
			lcDbg("DictUnion %s: fail A4 verifyScopedBorrowCallers %s", unionT.Obj().Name(), cf.Name())
			return false
		}
	}

	// A2: Verify every `colVariant` composite literal in the program constructs its List field
	// from either a fresh list expression, a mutSite on an extracted list, or an unshared local.
	for _, fn := range lc.funcs {
		if !lc.verifyColVariantConstructions(fn, dictT, colVariants, sites) {
			lcDbg("DictUnion %s: fail A2 verifyColVariantConstructions in %s", unionT.Obj().Name(), fn.Name.Name)
			return false
		}
	}

	// Check every OTHER extraction of `colVariant` (from `dictT.Get` / `Fold`) outside `mutFns`
	// and same-key `SetOwned` sites only borrows the List field (never stores/returns it).
	for fnObj, fn := range lc.funcs {
		if !lc.verifyColVariantReadsBorrow(fnObj, fn, unionT, dictT, colVariants, mutFns) {
			lcDbg("DictUnion %s: fail A2b verifyColVariantReadsBorrow in %s", unionT.Obj().Name(), fn.Name.Name)
			return false
		}
	}

	return true
}

func (lc *linearChecker) sigMentionsAny(fnObj types.Object, pred func(types.Type) bool) bool {
	sig, ok := fnObj.Type().(*types.Signature)
	if !ok {
		return false
	}
	for i := 0; i < sig.Params().Len(); i++ {
		if lc.typeContains(sig.Params().At(i).Type(), pred) {
			return true
		}
	}
	for i := 0; i < sig.Results().Len(); i++ {
		if lc.typeContains(sig.Results().At(i).Type(), pred) {
			return true
		}
	}
	return false
}

func (lc *linearChecker) bodyMentionsAny(node ast.Node, pred func(types.Type) bool) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			if lc.typeContains(lc.r.info.TypeOf(e), pred) {
				found = true
				return false
			}
		}
		return !found
	})
	return found
}

func (lc *linearChecker) typeContains(t types.Type, pred func(types.Type) bool) bool {
	seen := map[types.Type]bool{}
	var visit func(t types.Type) bool
	visit = func(t types.Type) bool {
		if t == nil || seen[t] {
			return false
		}
		seen[t] = true
		if pred(t) {
			return true
		}
		switch x := types.Unalias(t).(type) {
		case *types.Named:
			if ta := x.TypeArgs(); ta != nil {
				for i := 0; i < ta.Len(); i++ {
					if visit(ta.At(i)) {
						return true
					}
				}
			}
			if _, isStruct := x.Underlying().(*types.Struct); isStruct {
				return visit(x.Underlying())
			}
		case *types.Struct:
			for f := range x.Fields() {
				if visit(f.Type()) {
					return true
				}
			}
		case *types.Slice:
			return visit(x.Elem())
		case *types.Pointer:
			return visit(x.Elem())
		}
		return false
	}
	return visit(t)
}

func (lc *linearChecker) capturesMatching(lit *ast.FuncLit, pred func(types.Type) bool) bool {
	found := false
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if obj := lc.r.info.Uses[id]; obj != nil {
				// Ignore package-level globals (checked separately by B3) and only flag
				// captured local variables/parameters from enclosing functions.
				if v, isVar := obj.(*types.Var); isVar && !v.IsField() && v.Parent() != v.Pkg().Scope() && (v.Pos() < lit.Pos() || v.Pos() > lit.End()) {
					if lc.typeContains(v.Type(), pred) {
						found = true
						return false
					}
				}
			}
		}
		return !found
	})
	return found
}

func immediateCallLit(file *ast.File, lit *ast.FuncLit) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && immediate(c) == lit {
			found = true
			return false
		}
		return !found
	})
	return found
}

// mutSiteDeadAfter verifies that inside ms.fn, the list receiver of ms.call is never read
// after ms.call (on any execution path) and is never captured by a closure.
func (lc *linearChecker) mutSiteDeadAfter(ms mutSite) bool {
	// Extract root variable of ms.recv (`t33` or `cur.Data` -> `cur`).
	root := ms.recv
	for {
		if sel, ok := ast.Unparen(root).(*ast.SelectorExpr); ok {
			root = sel.X
			continue
		}
		break
	}
	rootObj := lc.r.object(root)
	if rootObj == nil {
		return false
	}
	// Must not be inside a loop where rootObj could be read on a later turn, unless reassigned.
	// Check: no use of rootObj after ms.call.End() in the same function, and no loop enclosing ms.call
	// reads rootObj before/after without rebinding.
	ok := true
	walk(ms.fn.Body, func(n ast.Node, parents []ast.Node) {
		if !ok {
			return
		}
		if n == ms.call {
			if inside[*ast.ForStmt](parents) || inside[*ast.RangeStmt](parents) || inside[*ast.FuncLit](parents) {
				ok = false
			}
		}
		if id, isId := n.(*ast.Ident); isId && lc.r.info.Uses[id] == rootObj {
			if id.Pos() > ms.call.End() {
				// Allow if on a mutually exclusive branch (check via enclosing IfStmt/CaseClause).
				if !mutuallyExclusive(ms.fn.Body, ms.call, id) {
					ok = false
				}
			}
			if inside[*ast.FuncLit](parents) {
				ok = false
			}
		}
	})
	return ok
}

func mutuallyExclusive(root ast.Node, a, b ast.Node) bool {
	var pathA, pathB []ast.Node
	walk(root, func(n ast.Node, parents []ast.Node) {
		if n == a {
			pathA = append([]ast.Node(nil), parents...)
			pathA = append(pathA, n)
		}
		if n == b {
			pathB = append([]ast.Node(nil), parents...)
			pathB = append(pathB, n)
		}
	})
	for i := 0; i < len(pathA) && i < len(pathB); i++ {
		if pathA[i] != pathB[i] {
			if i > 0 {
				if ifs, ok := pathA[i-1].(*ast.IfStmt); ok {
					// Only Body vs Else are mutually exclusive (never Init or Cond!).
					return (pathA[i] == ifs.Body && pathB[i] == ifs.Else) || (pathA[i] == ifs.Else && pathB[i] == ifs.Body)
				}
				if i >= 2 {
					if _, isBlk := pathA[i-1].(*ast.BlockStmt); isBlk {
						_, isCCa := pathA[i].(*ast.CaseClause)
						_, isCCb := pathB[i].(*ast.CaseClause)
						if isCCa && isCCb {
							switch pathA[i-2].(type) {
							case *ast.SwitchStmt, *ast.TypeSwitchStmt:
								return true
							}
						}
					}
				}
			}
			return false
		}
	}
	return false
}

// isExclusiveDictStore checks that `dictExpr.SetOwned(keyExpr, valExpr)` stores a fresh or
// same-key-updated value (never duplicating a `colVariant` from a different key or live var).
func (lc *linearChecker) isExclusiveDictStore(fn *ast.FuncDecl, dictExpr, keyExpr, valExpr ast.Expr, dictT *types.Named, colVariants []*types.Named, mutFns map[types.Object]bool) bool {
	valExpr = ast.Unparen(valExpr)
	isColVar := func(t types.Type) bool {
		for _, cv := range colVariants {
			if t != nil && types.Identical(types.Unalias(t), cv) {
				return true
			}
		}
		return false
	}
	// Case 1: Collection-free variant literal (e.g. `Value__scalar{...}`, `Value__func{...}`).
	if comp, ok := valExpr.(*ast.CompositeLit); ok {
		ct := lc.r.info.TypeOf(comp)
		if !isColVar(ct) {
			return true
		}
		// Collection-holding variant literal (e.g. `Value__array1{Data: t33.Set(...)}` or `rt.Filled(...)`):
		// Every List field must be fresh OR come from a mutSite in this function whose source
		// was `dictExpr.Get(keyExpr)` with the EXACT same `dictExpr` and `keyExpr`!
		for _, el := range comp.Elts {
			val := el
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				val = kv.Value
			}
			if !library(lc.r.info.TypeOf(val), "List") {
				continue
			}
			if lc.isFreshListOrSameKeyMut(fn, dictExpr, keyExpr, val) {
				continue
			}
			return false
		}
		return true
	}
	// Case 2: Immediate switch/func literal or call to mutFn (e.g. `roaringbitmap.add`:
	// `r.SetOwned(high, func() Container { switch t8 := block.(type) { case ...: return addTo(t8.Values, low) ... } }())`).
	if c, ok := valExpr.(*ast.CallExpr); ok {
		if lit := immediate(c); lit != nil {
			// Every return in `lit` must call a mutFn/fresh constructor on a value extracted from `dictExpr.Get(keyExpr)`.
			return lc.verifySameKeySwitchLit(fn, dictExpr, keyExpr, lit, mutFns)
		}
		if callee := lc.r.object(c.Fun); callee != nil && mutFns[callee] {
			return true
		}
	}
	// Case 3: Local variable defined via same-key switch/mutFn (if flattened earlier).
	if vObj := lc.r.object(valExpr); vObj != nil {
		return lc.varComesFromSameKey(fn, vObj, dictExpr, keyExpr, mutFns)
	}
	return false
}

func (lc *linearChecker) isFreshListOrSameKeyMut(fn *ast.FuncDecl, dictExpr, keyExpr, listExpr ast.Expr) bool {
	listExpr = ast.Unparen(listExpr)
	c, ok := listExpr.(*ast.CallExpr)
	if !ok {
		return false
	}
	// Fresh runtime list builders: Filled, ListOf, Generate, Range.
	fun := ast.Unparen(c.Fun)
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(ix.X)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		if pkg, ok := lc.r.object(sel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
			switch sel.Sel.Name {
			case "Filled", "ListOf", "Generate", "Range":
				return true
			}
		}
		// Persistent/owned update `recv.Set(...)` where `recv` came from `dictExpr.Get(keyExpr)` or fresh!
		if (sel.Sel.Name == "Set" || sel.Sel.Name == "InsertAt" || sel.Sel.Name == "RemoveAt" || sel.Sel.Name == "Append" || strings.HasSuffix(sel.Sel.Name, "Owned")) && library(lc.r.info.TypeOf(sel.X), "List") {
			return lc.listOriginatesFromSameKeyOrFresh(fn, sel.X, dictExpr, keyExpr)
		}
	}
	return false
}

// listOriginatesFromSameKeyOrFresh verifies that list variable `listExpr` (e.g. `t33` or `cur.Data`
// in `basic.assignArray1/2`) was ONLY assigned from either fresh `rt.Filled`/`ListOf` OR
// unpacking `dictExpr.Get(keyExpr)` with the exact same `dictExpr` and `keyExpr`, AND `dictExpr`
// is not read again after `Get(keyExpr)` except by the `SetOwned(keyExpr, ...)`.
func (lc *linearChecker) listOriginatesFromSameKeyOrFresh(fn *ast.FuncDecl, listExpr, dictExpr, keyExpr ast.Expr) bool {
	dictKey := types.ExprString(dictExpr)
	keyStr := types.ExprString(keyExpr)
	// Extract root variable (`t33` or `cur`).
	root := listExpr
	for {
		if sel, ok := ast.Unparen(root).(*ast.SelectorExpr); ok {
			root = sel.X
			continue
		}
		break
	}
	rootObj := lc.r.object(root)
	if rootObj == nil {
		return false
	}
	// Follow single-alias chain `cur := t36` -> `t36` and inspect every assignment to the var.
	targets := map[types.Object]bool{rootObj: true}
	changed := true
	for changed {
		changed = false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				if len(x.Lhs) == 1 && len(x.Rhs) == 1 && targets[lc.r.object(x.Lhs[0])] {
					if rObj := lc.r.object(x.Rhs[0]); rObj != nil && !targets[rObj] {
						targets[rObj] = true
						changed = true
					}
				}
			case *ast.ValueSpec:
				if len(x.Names) == 1 && len(x.Values) == 1 && targets[lc.r.info.Defs[x.Names[0]]] {
					if rObj := lc.r.object(x.Values[0]); rObj != nil && !targets[rObj] {
						targets[rObj] = true
						changed = true
					}
				}
			}
			return true
		})
	}
	// Verify every RHS assigning to any var in `targets` is either:
	//  - another var in `targets`,
	//  - a fresh list/struct with fresh list (e.g. `defaultArr2` / `rt.Filled`), or
	//  - a field of a type-switch var switching on `<opt>.Value` where `<opt>` came from `dictExpr.Get(keyExpr)`.
	optFromSameKey := lc.findSameKeyGetOpts(fn.Body, dictKey, keyStr)
	tsFromSameKey := lc.findTypeSwitchVarsOnOpts(fn.Body, optFromSameKey)

	allGood := true
	seenAny := false
	checkRhs := func(rhs ast.Expr) {
		seenAny = true
		rhs = ast.Unparen(rhs)
		if rObj := lc.r.object(rhs); rObj != nil && targets[rObj] {
			return
		}
		if lc.isFreshListOrStruct(fn.Body, rhs) {
			return
		}
		if sel, ok := rhs.(*ast.SelectorExpr); ok {
			if rObj := lc.r.object(sel.X); rObj != nil && tsFromSameKey[rObj] {
				return
			}
		}
		if comp, ok := rhs.(*ast.CompositeLit); ok {
			for _, el := range comp.Elts {
				val := el
				if kv, ok := el.(*ast.KeyValueExpr); ok {
					val = kv.Value
				}
				if library(lc.r.info.TypeOf(val), "List") {
					if sel, ok := ast.Unparen(val).(*ast.SelectorExpr); ok {
						if rObj := lc.r.object(sel.X); rObj != nil && tsFromSameKey[rObj] {
							continue
						}
					}
					if !lc.isFreshListOrStruct(fn.Body, val) {
						allGood = false
					}
				}
			}
			return
		}
		allGood = false
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if !allGood {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			if len(x.Lhs) == 1 && len(x.Rhs) == 1 && targets[lc.r.object(x.Lhs[0])] {
				checkRhs(x.Rhs[0])
			}
		case *ast.ValueSpec:
			if len(x.Names) == 1 && len(x.Values) == 1 && targets[lc.r.info.Defs[x.Names[0]]] {
				checkRhs(x.Values[0])
			}
		}
		return allGood
	})
	return allGood && seenAny && len(optFromSameKey) > 0
}

func (lc *linearChecker) isFreshListOrStruct(body *ast.BlockStmt, e ast.Expr) bool {
	e = ast.Unparen(e)
	if c, ok := e.(*ast.CallExpr); ok {
		fun := ast.Unparen(c.Fun)
		if ix, ok := fun.(*ast.IndexExpr); ok {
			fun = ast.Unparen(ix.X)
		}
		if sel, ok := fun.(*ast.SelectorExpr); ok {
			if pkg, ok := lc.r.object(sel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
				switch sel.Sel.Name {
				case "Filled", "ListOf", "Generate", "Range":
					return true
				}
			}
		}
	}
	if comp, ok := e.(*ast.CompositeLit); ok {
		for _, el := range comp.Elts {
			val := el
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				val = kv.Value
			}
			if library(lc.r.info.TypeOf(val), "List") && !lc.isFreshListOrStruct(body, val) {
				return false
			}
		}
		return true
	}
	// Local initialized to a fresh list/struct (e.g. `defaultArr2` in `basic.assignArray2`
	// or `t5 := rt.Filled(...); for ... { t5 = t5.UpdateOwned(...) }` in `roaringbitmap.toBits`),
	// where every assignment is either the fresh init or an in-place self-update on `obj`.
	if obj := lc.r.object(e); obj != nil {
		var initExpr ast.Expr
		initCount := 0
		badAssign := false
		ast.Inspect(body, func(n ast.Node) bool {
			if badAssign {
				return false
			}
			switch x := n.(type) {
			case *ast.ValueSpec:
				if len(x.Names) == 1 && len(x.Values) == 1 && lc.r.info.Defs[x.Names[0]] == obj {
					initExpr = x.Values[0]
					initCount++
				}
			case *ast.AssignStmt:
				if len(x.Lhs) == 1 && len(x.Rhs) == 1 && lc.r.object(x.Lhs[0]) == obj {
					if x.Tok == token.DEFINE {
						initExpr = x.Rhs[0]
						initCount++
					} else if c, ok := ast.Unparen(x.Rhs[0]).(*ast.CallExpr); ok {
						if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && lc.r.object(sel.X) == obj && strings.HasSuffix(sel.Sel.Name, "Owned") {
							return true // self-update `t5 = t5.UpdateOwned(...)` preserves freshness
						}
						badAssign = true
					} else {
						badAssign = true
					}
				}
			}
			return !badAssign
		})
		if !badAssign && initCount == 1 && initExpr != nil {
			return lc.isFreshListOrStruct(body, initExpr)
		}
	}
	return false
}

func (lc *linearChecker) findSameKeyGetOpts(body *ast.BlockStmt, dictKey, keyStr string) map[types.Object]bool {
	opts := map[types.Object]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		c, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if !ok || len(c.Args) != 1 {
			return true
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		// Match either `o := d.Get(k)` OR `block := d.Get(k).OrElse(empty)` / `d.GetOr(k, empty)`.
		if sel.Sel.Name == "Get" && len(c.Args) == 1 {
			if types.ExprString(sel.X) == dictKey && types.ExprString(c.Args[0]) == keyStr {
				if obj := lc.r.object(a.Lhs[0]); obj != nil {
					opts[obj] = true
				}
			}
		} else if sel.Sel.Name == "OrElse" && len(c.Args) == 1 && lc.isEmptyInitExpr(c.Args[0]) {
			if inner, isC := ast.Unparen(sel.X).(*ast.CallExpr); isC && len(inner.Args) == 1 {
				if isel, isS := ast.Unparen(inner.Fun).(*ast.SelectorExpr); isS && isel.Sel.Name == "Get" &&
					types.ExprString(isel.X) == dictKey && types.ExprString(inner.Args[0]) == keyStr {
					if obj := lc.r.object(a.Lhs[0]); obj != nil {
						opts[obj] = true
					}
				}
			}
		}
		return true
	})
	return opts
}

func (lc *linearChecker) findTypeSwitchVarsOnOpts(body *ast.BlockStmt, opts map[types.Object]bool) map[types.Object]bool {
	// Also include union vars assigned `o__.Value`, `d.Get(k).OrElse(empty)` directly in `opts`,
	// or fresh composite literals (like `block := fc__1` in `roaringbitmap`).
	unionVars := map[types.Object]bool{}
	for o := range opts {
		unionVars[o] = true
	}
	changed := true
	for changed {
		changed = false
		ast.Inspect(body, func(n ast.Node) bool {
			a, ok := n.(*ast.AssignStmt)
			if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				return true
			}
			lhsObj := lc.r.object(a.Lhs[0])
			if lhsObj == nil || unionVars[lhsObj] {
				return true
			}
			if sel, ok := ast.Unparen(a.Rhs[0]).(*ast.SelectorExpr); ok && sel.Sel.Name == "Value" && opts[lc.r.object(sel.X)] {
				unionVars[lhsObj] = true
				changed = true
			} else if rObj := lc.r.object(a.Rhs[0]); rObj != nil && unionVars[rObj] {
				unionVars[lhsObj] = true
				changed = true
			}
			return true
		})
	}
	tsVars := map[types.Object]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSwitchStmt)
		if !ok {
			return true
		}
		a, ok := ts.Assign.(*ast.AssignStmt)
		if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		ta, ok := a.Rhs[0].(*ast.TypeAssertExpr)
		if !ok {
			return true
		}
		matched := false
		if sel, ok := ast.Unparen(ta.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Value" && opts[lc.r.object(sel.X)] {
			matched = true
		} else if unionVars[lc.r.object(ta.X)] {
			matched = true
		}
		if matched {
			// Record both the switch header ident AND per-case implicit vars (same name in go/types).
			if id, ok := a.Lhs[0].(*ast.Ident); ok {
				if o := lc.r.info.Defs[id]; o != nil {
					tsVars[o] = true
				}
				for _, c := range ts.Body.List {
					if o := lc.r.info.Implicits[c]; o != nil {
						tsVars[o] = true
					}
				}
			}
		}
		return true
	})
	return tsVars
}

func (lc *linearChecker) verifySameKeySwitchLit(fn *ast.FuncDecl, dictExpr, keyExpr ast.Expr, lit *ast.FuncLit, mutFns map[types.Object]bool) bool {
	dictKey := types.ExprString(dictExpr)
	keyStr := types.ExprString(keyExpr)
	opts := lc.findSameKeyGetOpts(fn.Body, dictKey, keyStr)
	if len(opts) == 0 {
		return false
	}
	tsVars := lc.findTypeSwitchVarsOnOpts(fn.Body, opts)
	if len(tsVars) == 0 {
		return false
	}
	// Every return inside lit must call a mutFn whose List argument is a field of a var in tsVars.
	ok := true
	returns := 0
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		ret, isRet := n.(*ast.ReturnStmt)
		if !isRet || len(ret.Results) != 1 {
			return true
		}
		returns++
		if lc.isFreshListOrStruct(lit.Body, ret.Results[0]) {
			return true
		}
		c, isCall := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
		if !isCall || !mutFns[lc.r.object(c.Fun)] {
			ok = false
			return false
		}
		for _, a := range c.Args {
			if library(lc.r.info.TypeOf(a), "List") {
				sel, isSel := ast.Unparen(a).(*ast.SelectorExpr)
				if !isSel || !tsVars[lc.r.object(sel.X)] {
					ok = false
					return false
				}
			}
		}
		return true
	})
	return ok && returns > 0
}

func (lc *linearChecker) varComesFromSameKey(fn *ast.FuncDecl, vObj types.Object, dictExpr, keyExpr ast.Expr, mutFns map[types.Object]bool) bool {
	return false
}

// verifyScopedBorrowCallers verifies that every caller of `cloneFn` (e.g. `basic.evalUserValue`
// calling `bindFuncParams`) keeps the cloned `dictT` strictly local (dead before returning)
// and never transitively calls any function in `mutFns`.
func (lc *linearChecker) verifyScopedBorrowCallers(cloneFn types.Object, dictT *types.Named, mutFns map[types.Object]bool) bool {
	for callerObj, fn := range lc.funcs {
		if !lc.callGraph[callerObj][cloneFn] {
			continue
		}
		// Must not transitively call any mutator of the inner Lists.
		for mf := range mutFns {
			if lc.reaches(callerObj, mf) {
				return false
			}
		}
		// Verify every call `x := cloneFn(...)` in caller does NOT let `x` escape in any return!
		// Specifically: if `x` is passed into `evalNumExpr(setValues(st, x), ...)` producing `res`,
		// and `return` replaces `res.State.Values` via `setValues(res.State, st.Values)` (so the
		// returned struct's `dictT` field is NOT `x` and NOT `res.State.Values`!).
		ok := true
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if !ok {
				return false
			}
			a, isA := n.(*ast.AssignStmt)
			if !isA || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				return true
			}
			c, isC := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
			if !isC || lc.r.object(c.Fun) != cloneFn {
				return true
			}
			xObj := lc.r.object(a.Lhs[0])
			if xObj == nil {
				ok = false
				return false
			}
			// Check every return in `fn` after `a` does not directly return `xObj` and overwrites
			// any returned State's dictT field with a non-derived Dict (e.g. `st.Values`).
			if !lc.borrowedDictDoesNotEscape(fn, xObj, dictT) {
				ok = false
			}
			return ok
		})
		if !ok {
			return false
		}
	}
	return true
}

func (lc *linearChecker) borrowedDictDoesNotEscape(fn *ast.FuncDecl, xObj types.Object, dictT *types.Named) bool {
	// Collect variables directly tainted by `xObj` (e.g. `res := evalNumExpr(setValues(st, xObj), ...)`).
	tainted := map[types.Object]bool{xObj: true}
	changed := true
	for changed {
		changed = false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			a, ok := n.(*ast.AssignStmt)
			if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				return true
			}
			lObj := lc.r.object(a.Lhs[0])
			if lObj == nil || tainted[lObj] {
				return true
			}
			for tObj := range tainted {
				if lc.r.uses(a.Rhs[0], tObj) {
					tainted[lObj] = true
					changed = true
					break
				}
			}
			return true
		})
	}
	// Check every ReturnStmt in fn that mentions any tainted var:
	// The tainted var may ONLY appear as the first `st` argument of a `setValues(tainted.State, cleanDict)`
	// call whose body replaces the `dictT` field without reading `st.<dictField>`, OR in scalar field reads!
	ok := true
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ret, isRet := n.(*ast.ReturnStmt)
		if !isRet {
			return true
		}
		walk(ret, func(m ast.Node, parents []ast.Node) {
			if !ok {
				return
			}
			id, isId := m.(*ast.Ident)
			if !isId || !tainted[lc.r.info.Uses[id]] {
				return
			}
			// Walk up any SelectorExpr chain (`res.Value`, `res.State.Strings`, etc.):
			// if the outermost selected field's type does NOT contain `dictT`, it is clean!
			if len(parents) > 0 {
				var cur ast.Expr = id
				topIdx := len(parents) - 1
				for topIdx >= 0 {
					if sel, isSel := parents[topIdx].(*ast.SelectorExpr); isSel && sel.X == cur {
						cur = sel
						topIdx--
						continue
					}
					break
				}
				if cur != id {
					ft := lc.r.info.TypeOf(cur)
					if ft != nil && !lc.typeContains(ft, func(t types.Type) bool { return types.Identical(types.Unalias(t), dictT) }) {
						return
					}
					// Also allow `setValues(ctx__, res.State, cleanDict)` when not inlined!
					if topIdx >= 0 {
						if c, isC := parents[topIdx].(*ast.CallExpr); isC {
							if callee := lc.r.object(c.Fun); callee != nil && lc.overwritesDictField(callee, c, cur, dictT, tainted) {
								return
							}
						}
					}
				}
			}
			ok = false
		})
		return ok
	})
	return ok
}

// overwritesDictField checks that `callee(ctx__, stExpr, newDict)` returns a struct identical
// to `stExpr` EXCEPT replacing every `dictT` field with `newDict` (never reading `stExpr`'s
// old `dictT` field, and `newDict` is NOT tainted!).
func (lc *linearChecker) overwritesDictField(calleeObj types.Object, call *ast.CallExpr, stArg ast.Expr, dictT *types.Named, tainted map[types.Object]bool) bool {
	fn := lc.funcs[calleeObj]
	if fn == nil || len(fn.Body.List) != 1 {
		return false
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	comp, ok := ast.Unparen(ret.Results[0]).(*ast.CompositeLit)
	if !ok {
		return false
	}
	// Map call arguments to parameters.
	var params []types.Object
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			params = append(params, lc.r.info.Defs[nm])
		}
	}
	if len(params) != len(call.Args) {
		return false
	}
	stParamIdx := -1
	for i, a := range call.Args {
		if a == stArg {
			stParamIdx = i
			break
		}
	}
	if stParamIdx < 0 {
		return false
	}
	stParam := params[stParamIdx]
	// Every `dictT`-typed field of `comp` must come from a parameter whose call arg is NOT tainted
	// (and NOT from `stParam`!).
	sawDictField := false
	for _, el := range comp.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		if types.Identical(types.Unalias(lc.r.info.TypeOf(kv.Value)), dictT) {
			sawDictField = true
			pObj := lc.r.object(kv.Value)
			if pObj == nil || pObj == stParam {
				return false
			}
			// Find arg passed for pObj and ensure it is not tainted.
			for i, p := range params {
				if p == pObj {
					for tObj := range tainted {
						if lc.r.uses(call.Args[i], tObj) {
							return false
						}
					}
				}
			}
		}
	}
	return sawDictField
}

func (lc *linearChecker) verifyColVariantConstructions(fn *ast.FuncDecl, dictT *types.Named, colVariants []*types.Named, sites []mutSite) bool {
	siteCalls := map[*ast.CallExpr]bool{}
	for _, s := range sites {
		siteCalls[s.call] = true
	}
	isColVar := func(t types.Type) bool {
		for _, cv := range colVariants {
			if t != nil && types.Identical(types.Unalias(t), cv) {
				return true
			}
		}
		return false
	}
	ok := true
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		comp, isComp := n.(*ast.CompositeLit)
		if !isComp || !isColVar(lc.r.info.TypeOf(comp)) {
			return true
		}
		for _, el := range comp.Elts {
			val := el
			if kv, isKV := el.(*ast.KeyValueExpr); isKV {
				val = kv.Value
			}
			if !library(lc.r.info.TypeOf(val), "List") {
				continue
			}
			if lc.isFreshListOrStruct(fn.Body, val) {
				continue
			}
			if c, isC := ast.Unparen(val).(*ast.CallExpr); isC && siteCalls[c] {
				continue
			}
			// Allow returning unchanged parameter `words` / `t7` inside a mutSite function (`roaringbitmap.addTo` / `setBit`)
			// when `fn` itself is a mutSite function returning the exact same Container back to the same key!
			isMutFn := false
			for _, s := range sites {
				if s.fn == fn {
					isMutFn = true
					break
				}
			}
			if isMutFn && lc.r.object(val) != nil {
				continue
			}
			ok = false
			return false
		}
		return ok
	})
	return ok
}

func (lc *linearChecker) verifyColVariantReadsBorrow(fnObj types.Object, fn *ast.FuncDecl, unionT, dictT *types.Named, colVariants []*types.Named, mutFns map[types.Object]bool) bool {
	isColVar := func(t types.Type) bool {
		for _, cv := range colVariants {
			if t != nil && types.Identical(types.Unalias(t), cv) {
				return true
			}
		}
		return false
	}
	// Any type-switch extracting a `colVariant` must ONLY either:
	//  - pass its List field into a `mutFn` (already verified same-key in isExclusiveDictStore) or a mutSite in this fn, OR
	//  - use its List field strictly read-only (`Len`, `At`, `Get`, `GetOr`, `Fold`, `range` over `.Items`, or pass to a read-only helper).
	ok := true
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		ts, isTS := n.(*ast.TypeSwitchStmt)
		if !isTS {
			return true
		}
		for _, c := range ts.Body.List {
			cc := c.(*ast.CaseClause)
			if len(cc.List) != 1 || !isColVar(lc.r.info.TypeOf(cc.List[0])) {
				continue
			}
			caseObj := lc.r.info.Implicits[cc]
			if caseObj == nil {
				continue
			}
			// Inspect every selection `caseVar.<ListField>` inside this case body.
			walk(cc, func(m ast.Node, parents []ast.Node) {
				if !ok {
					return
				}
				sel, isSel := m.(*ast.SelectorExpr)
				if !isSel || lc.r.object(sel.X) != caseObj || !library(lc.r.info.TypeOf(sel), "List") {
					return
				}
				if len(parents) == 0 {
					ok = false
					return
				}
				switch p := parents[len(parents)-1].(type) {
				case *ast.SelectorExpr:
					if p.X == sel && (readsOnly[p.Sel.Name] || p.Sel.Name == "Items" || p.Sel.Name == "Len") {
						return
					}
				case *ast.CallExpr:
					if callee := lc.r.object(p.Fun); callee != nil && (mutFns[callee] || lc.isReadOnlyFunc(callee)) {
						return
					}
				case *ast.AssignStmt:
					// Allowed inside a mutFn itself (e.g. `t33 = t35.Data` in `assignArray1`).
					if mutFns[fnObj] {
						return
					}
					// Local alias `t13 := t11.Values` used ONLY for `range t13.Items` (fused loop)!
					if p.Tok == token.DEFINE && len(p.Lhs) == 1 && len(p.Rhs) == 1 && p.Rhs[0] == sel {
						if lObj := lc.r.object(p.Lhs[0]); lObj != nil && lc.localUsedOnlyReadOnly(cc, lObj) {
							return
						}
					}
				case *ast.KeyValueExpr:
					// Allowed inside a mutFn itself (e.g. `t36 = Arr2{..., Data: t38.Data}` in `assignArray2`).
					if mutFns[fnObj] {
						return
					}
				}
				ok = false
			})
		}
		return ok
	})
	return ok
}

func (lc *linearChecker) isReadOnlyFunc(fnObj types.Object) bool {
	fn := lc.funcs[fnObj]
	if fn == nil {
		return false
	}
	sig, ok := fnObj.Type().(*types.Signature)
	if !ok || sig.Results().Len() != 1 {
		return false
	}
	// Read-only helper returns a scalar (int/float/bool/string), never a collection/union/record with storage.
	if holdsStorage(sig.Results().At(0).Type(), map[types.Type]bool{}) {
		return false
	}
	if _, isIface := sig.Results().At(0).Type().Underlying().(*types.Interface); isIface {
		return false
	}
	mutates := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok {
				if isList(lc.r.info.TypeOf(sel.X)) && (ownedForm[sel.Sel.Name] != "" || strings.HasSuffix(sel.Sel.Name, "Owned")) {
					mutates = true
					return false
				}
			}
		}
		return !mutates
	})
	return !mutates
}

func (lc *linearChecker) localUsedOnlyReadOnly(scope ast.Node, obj types.Object) bool {
	ok := true
	walk(scope, func(n ast.Node, parents []ast.Node) {
		if !ok {
			return
		}
		id, isId := n.(*ast.Ident)
		if !isId || lc.r.info.Uses[id] != obj {
			return
		}
		if len(parents) == 0 {
			ok = false
			return
		}
		if sel, isSel := parents[len(parents)-1].(*ast.SelectorExpr); isSel && sel.X == id {
			if sel.Sel.Name == "Items" || readsOnly[sel.Sel.Name] || sel.Sel.Name == "Len" {
				return
			}
		}
		ok = false
	})
	return ok
}

// ---- Case B: Recursive Exclusive-Tree Ownership (`xarray`, `patriciatrie`, `sync_fs`, `async_fs`) ----

// proveRecursiveTreeGroups handles recursive tree types (`X` with `List[X]`, `Node` with
// `List[Edge{Node}]`, `Dir` with `Dict[string, Entry{Dir}]`) that are constructed and
// updated linearly without snapshots or cross-slot aliasing.
func (lc *linearChecker) proveRecursiveTreeGroups() {
	// Discover candidate recursive tree root types: every `main` named struct or sealed
	// union N whose fields (through List/Dict/structs/unions) reach N itself AND that has
	// at least one remaining persistent mutator on a collection in its group.
	checked := map[*types.Named]bool{}
	for _, ms := range lc.remaining {
		if lc.rewritten[ms.call] {
			continue
		}
		// Find the `main` named element/value type inside ms.typ (`List[E]` or `Dict[K, V]`).
		namedCol, ok := types.Unalias(ms.typ).(*types.Named)
		if !ok || namedCol.TypeArgs() == nil {
			continue
		}
		elemT := namedCol.TypeArgs().At(namedCol.TypeArgs().Len() - 1)
		rootT, ok := types.Unalias(elemT).(*types.Named)
		if !ok || rootT.Obj().Pkg() == nil || rootT.Obj().Pkg().Name() != "main" {
			continue
		}
		if checked[rootT] {
			continue
		}
		checked[rootT] = true

		// Build recursive type closure G containing `rootT` and `namedCol`.
		group := lc.recursiveTypeGroup(rootT, namedCol)
		if len(group) == 0 {
			lcDbg("Tree candidate %s / %s: not recursive", rootT.Obj().Name(), namedCol.String())
			continue
		}
		// Collect all remaining persistent mutators whose receiver is a collection in `group`.
		var groupSites []mutSite
		for _, s := range lc.remaining {
			if !lc.rewritten[s.call] && lc.inGroup(s.typ, group) {
				groupSites = append(groupSites, s)
			}
		}
		if len(groupSites) == 0 {
			lcDbg("Tree %s: no groupSites", rootT.Obj().Name())
			continue
		}
		lcDbg("Tree %s: testing %d sites", rootT.Obj().Name(), len(groupSites))
		clones, ok := lc.verifyLinearTreeGroup(group, groupSites)
		if !ok {
			continue
		}
		// Insert `.Clone()` on any read-only non-empty global list templates (e.g. `xarray.fresh_`).
		for _, cl := range clones {
			cl.call.Args[cl.argIdx] = &ast.CallExpr{
				Fun: &ast.SelectorExpr{X: cl.call.Args[cl.argIdx], Sel: ident("Clone")},
			}
			lc.r.counts["copied-once"]++
		}
		// Promote all persistent mutators in the proven-linear tree group to `*Owned`!
		for _, ms := range groupSites {
			ms.sel.Sel = ident(ownedForm[ms.op])
			lc.rewritten[ms.call] = true
			lc.r.counts["in-place"]++
			lc.r.counts["linear-containers"]++
		}
	}
}

type cloneSite struct {
	call   *ast.CallExpr
	argIdx int
}

// recursiveTypeGroup returns the set of types forming the recursive tree around (rootT, colT)
// if and only if `rootT` recursively reaches `colT` (i.e. it IS a recursive tree!).
func (lc *linearChecker) recursiveTypeGroup(rootT, colT *types.Named) []types.Type {
	// Check reachability from rootT back to colT.
	var group []types.Type
	seen := map[types.Type]bool{}
	reachesCol := false
	var visit func(t types.Type)
	visit = func(t types.Type) {
		if t == nil {
			return
		}
		t = types.Unalias(t)
		for s := range seen {
			if types.Identical(s, t) {
				return
			}
		}
		if types.Identical(t, colT) {
			reachesCol = true
		}
		named, isNamed := t.(*types.Named)
		if !isNamed || named.Obj().Pkg() == nil {
			return
		}
		pkg := named.Obj().Pkg().Path()
		if pkg != "main" && !isList(named) {
			return
		}
		seen[t] = true
		group = append(group, t)
		if isList(named) {
			if ta := named.TypeArgs(); ta != nil {
				for i := 0; i < ta.Len(); i++ {
					visit(ta.At(i))
				}
			}
			return
		}
		// `main` union or struct
		if variants := lc.unions[named]; len(variants) > 0 {
			for _, v := range variants {
				visit(v)
			}
			return
		}
		if st, ok := named.Underlying().(*types.Struct); ok {
			for f := range st.Fields() {
				visit(f.Type())
			}
		}
	}
	visit(colT)
	// Verify rootT itself (via its fields/variants) actually reaches colT!
	reachesCol = false
	seen2 := map[types.Type]bool{}
	var checkRec func(t types.Type)
	checkRec = func(t types.Type) {
		if t == nil {
			return
		}
		t = types.Unalias(t)
		for s := range seen2 {
			if types.Identical(s, t) {
				return
			}
		}
		seen2[t] = true
		if types.Identical(t, colT) {
			reachesCol = true
			return
		}
		named, ok := t.(*types.Named)
		if !ok {
			return
		}
		if variants := lc.unions[named]; len(variants) > 0 {
			for _, v := range variants {
				checkRec(v)
			}
			return
		}
		if st, ok := named.Underlying().(*types.Struct); ok {
			for f := range st.Fields() {
				checkRec(f.Type())
			}
		}
	}
	checkRec(rootT)
	if !reachesCol {
		return nil
	}
	return group
}

func (lc *linearChecker) inGroup(t types.Type, group []types.Type) bool {
	if t == nil {
		return false
	}
	t = types.Unalias(t)
	for _, g := range group {
		if types.Identical(t, g) {
			return true
		}
	}
	return false
}

// verifyLinearTreeGroup checks whole-program linearity (B1–B4) for recursive tree group `G`.
func (lc *linearChecker) verifyLinearTreeGroup(group []types.Type, sites []mutSite) ([]cloneSite, bool) {
	inG := func(t types.Type) bool { return lc.inGroup(t, group) }
	mentionsG := func(t types.Type) bool { return lc.typeContains(t, inG) }

	// B1: No escapes to `any`, generics, non-lent closures, goroutines, channels, or asValue funcs.
	for fnObj, fn := range lc.funcs {
		if lc.asValue[fnObj] && lc.sigMentionsAny(fnObj, inG) {
			lcDbg("Tree %v: fail B1 asValue %s", group[0], fnObj.Name())
			return nil, false
		}
		if fn.Type.TypeParams != nil && lc.bodyMentionsAny(fn.Body, inG) {
			lcDbg("Tree %v: fail B1 generic %s", group[0], fn.Name.Name)
			return nil, false
		}
	}
	escaped := false
	ast.Inspect(lc.file, func(n ast.Node) bool {
		if escaped {
			return false
		}
		switch x := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt:
			if lc.bodyMentionsAny(x, inG) {
				lcDbg("Tree %v: fail B1 concurrency", group[0])
				escaped = true
			}
		case *ast.FuncLit:
			if !lc.lentLits[x] && !immediateCallLit(lc.file, x) && lc.capturesMatching(x, inG) {
				lcDbg("Tree %v: fail B1 closure capture at %s: %s", group[0], lc.r.fset.Position(x.Pos()), types.ExprString(x))
				escaped = true
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND && mentionsG(lc.r.info.TypeOf(x.X)) {
				lcDbg("Tree %v: fail B1 addr-of %s", group[0], types.ExprString(x.X))
				escaped = true
			}
		}
		return !escaped
	})
	if escaped {
		return nil, false
	}

	// B2: Classify functions: `mutTreeFns` are functions containing a mutSite OR returning a type
	// mentioning G (builders/transformers like `set`, `under`, `erase`, `replace`, `insert`, `into`,
	// `addDirAt`, `addFileAt`, `step`, `fill`). Functions returning scalars without mutating G
	// (`get`, `isEmpty`, `find`, `under` in patriciatrie, `fileCount`, `visitCount`) are read-only!
	treeFns := map[types.Object]bool{}
	mutSiteFns := map[types.Object]bool{}
	for _, s := range sites {
		if o := lc.fnByDecl[s.fn]; o != nil {
			mutSiteFns[o] = true
			treeFns[o] = true
		}
	}
	for fnObj := range lc.funcs {
		if fnObj.Name() == "main" || fnObj.Name() == "init" {
			continue
		}
		sig, ok := fnObj.Type().(*types.Signature)
		if !ok {
			continue
		}
		for i := 0; i < sig.Results().Len(); i++ {
			if mentionsG(sig.Results().At(i).Type()) {
				treeFns[fnObj] = true
			}
		}
	}
	// `reachesMut[f]` is true if `f` can transitively execute any mutSite in `sites`.
	reachesMut := map[types.Object]bool{}
	for fnObj := range lc.funcs {
		if mutSiteFns[fnObj] {
			reachesMut[fnObj] = true
			continue
		}
		for mf := range mutSiteFns {
			if lc.reaches(fnObj, mf) {
				reachesMut[fnObj] = true
				break
			}
		}
	}

	// B3 & B4: Inspect EVERY function in the program that calls a `reachesMut` function OR is a `treeFn`
	// that reaches a `mutSite`!
	// For every local/param variable `v` whose type mentions G:
	//  - Whenever `v` is passed to a `reachesMut` function, stored in a `CompositeLit`, mutated by
	//    a collection mutator, or returned, `v` MUST NOT be used later on the same execution path
	//    (EXCEPT for `tagOnly` checks like `isEmpty(old)`, pure scalar field reads like `n.Used`/`e.Label`,
	//    OR the paired same-slot overwrite `parent.Set(k, ...)` right after `ch := parent.Get/GetOr(k)`!).
	var clones []cloneSite
	for fnObj, fn := range lc.funcs {
		if fnObj.Name() == "main" {
			continue
		}
		if !reachesMut[fnObj] && !treeFns[fnObj] {
			continue
		}
		// Check global arguments passed into `reachesMut` functions.
		if !lc.checkGlobalsInFunc(fn, inG, reachesMut, &clones) {
			lcDbg("Tree %v: fail B3 globals in %s", group[0], fn.Name.Name)
			return nil, false
		}
		// Check linear usage of all G-typed locals/params in `fn`.
		if !lc.checkTreeLinearityInFunc(fnObj, fn, group, inG, mentionsG, treeFns, reachesMut, sites) {
			lcDbg("Tree %v: fail B4 linearity in %s", group[0], fn.Name.Name)
			return nil, false
		}
	}
	return clones, true
}

func (lc *linearChecker) checkGlobalsInFunc(fn *ast.FuncDecl, inG func(types.Type) bool, reachesMut map[types.Object]bool, clones *[]cloneSite) bool {
	ok := true
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		c, isC := n.(*ast.CallExpr)
		if !isC {
			return true
		}
		callee := lc.r.object(c.Fun)
		if callee == nil || !reachesMut[callee] {
			return true
		}
		for i, a := range c.Args {
			id, isId := ast.Unparen(a).(*ast.Ident)
			if !isId {
				continue
			}
			obj := lc.r.info.Uses[id]
			v, isVar := obj.(*types.Var)
			if !isVar || v.IsField() || v.Parent() != v.Pkg().Scope() || !lc.typeContains(v.Type(), inG) {
				continue
			}
			switch lc.globals[obj] {
			case globalEmpty:
				// Empty global (X__empty{} or empty ListOf()/NewDict()) is safe without cloning.
			case globalList:
				// Immutable non-empty global list template (e.g. `xarray.fresh_`): clone at this call!
				*clones = append(*clones, cloneSite{call: c, argIdx: i})
			default:
				ok = false
				return false
			}
		}
		return ok
	})
	return ok
}

// checkTreeLinearityInFunc checks that inside `fn`, NO G-typed value is ever duplicated across
// two live consumers (no snapshots, no cross-slot aliasing, and every extraction from a parent
// collection is paired with a same-slot overwrite or read-only borrow).
func (lc *linearChecker) checkTreeLinearityInFunc(fnObj types.Object, fn *ast.FuncDecl, group []types.Type, inG, mentionsG func(types.Type) bool, treeFns, reachesMut map[types.Object]bool, sites []mutSite) bool {
	// Identify all single-caller paired-extraction helpers (like `patriciatrie.into(n, w, i, e)`
	// called from `insert(n, w)` with `e = n.Edges.GetOr(i, ...)`).
	// Inside `fn`, collect every local/param variable `v` whose type mentions G.
	vars := map[types.Object]bool{}
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			if o := lc.r.info.Defs[nm]; o != nil && mentionsG(o.Type()) {
				vars[o] = true
			}
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				for _, l := range x.Lhs {
					if id, ok := l.(*ast.Ident); ok && id.Name != "_" {
						if o := lc.r.info.Defs[id]; o != nil && mentionsG(o.Type()) {
							vars[o] = true
						}
					}
				}
			}
		case *ast.ValueSpec:
			for _, nm := range x.Names {
				if o := lc.r.info.Defs[nm]; o != nil && mentionsG(o.Type()) {
					vars[o] = true
				}
			}
		case *ast.CaseClause:
			if o := lc.r.info.Implicits[x]; o != nil && mentionsG(o.Type()) {
				vars[o] = true
			}
		}
		return true
	})

	// Reject any `SetOwned` inside a function that aliases an existing mutable G-node into a
	// second container (while allowing `sync_fs.pruneSubdirs` which ONLY copies `entry` inside
	// `case Entry__file:` where its dynamic variant holds zero mutable collections in `group`!).
	isMutCol := func(t types.Type) bool { return isList(t) && inG(t) }
	foldBad := false
	walk(fn.Body, func(n ast.Node, parents []ast.Node) {
		if foldBad {
			return
		}
		c, isC := n.(*ast.CallExpr)
		if !isC || len(c.Args) != 2 {
			return
		}
		sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !isSel || sel.Sel.Name != "SetOwned" || !inG(lc.r.info.TypeOf(sel.X)) {
			return
		}
		if id, isId := ast.Unparen(c.Args[1]).(*ast.Ident); isId {
			if !lc.isCollectionFreeVariant(id, parents, isMutCol) {
				lcDbg("Tree foldBad in %s on arg %s", fn.Name.Name, id.Name)
				foldBad = true
			}
		}
	})
	if foldBad {
		return false
	}

	// For each variable `v` in `vars`: find all consuming uses (passed to a `treeFn` or mutator,
	// stored in a `CompositeLit`, or returned) and verify NO two consuming uses can execute on the
	// same path AND no non-scalar/non-tagOnly read of `v` occurs AFTER a mutating consumption of `v`!
	for v := range vars {
		type vUse struct {
			node       ast.Node
			consuming  bool      // mutates, stores in CompositeLit, passes to treeFn, or returns
			mutating   bool      // passes to reachesMut or mutator call
			selfUpdate bool      // direct `v = v.Op(...)` reassignment (replaces v linearly)
			afterPos   token.Pos // end of selfUpdate statement (or enclosing loop) after which new v is live
			scalar     bool      // reads only a scalar/non-G field or Len/Size or tagOnly
			getKey     string
			getVar     types.Object // LHS var receiving a Get/GetOr/At result (if any)
			setKey     string
		}
		var uses []vUse
		walk(fn.Body, func(n ast.Node, parents []ast.Node) {
			id, isId := n.(*ast.Ident)
			if !isId || lc.r.info.Uses[id] != v {
				return
			}
			// Ignore `_ = v`
			if len(parents) > 0 {
				if a, ok := parents[len(parents)-1].(*ast.AssignStmt); ok && len(a.Lhs) == 1 && blank(a.Lhs[0]) && a.Rhs[0] == id {
					return
				}
			}
			// Ignore simple alias `v := v__` or reassignment LHS `v__ = ...`
			if len(parents) > 0 {
				if a, ok := parents[len(parents)-1].(*ast.AssignStmt); ok {
					for _, l := range a.Lhs {
						if l == id {
							return
						}
					}
					// Loop turn alias `run := run__`
					if a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 && a.Rhs[0] == id {
						return
					}
				}
			}
			// Walk up field selections `v.A.B` to see what expression uses `v`.
			cur := ast.Expr(id)
			pIdx := len(parents) - 1
			for pIdx >= 0 {
				if sel, ok := parents[pIdx].(*ast.SelectorExpr); ok && sel.X == cur {
					// Check if this is a method call `cur.Method(...)`!
					if pIdx > 0 {
						if call, ok := parents[pIdx-1].(*ast.CallExpr); ok && ast.Unparen(call.Fun) == sel {
							mName := sel.Sel.Name
							switch {
							case mName == "Len" || mName == "Size":
								uses = append(uses, vUse{node: call, scalar: true})
								return
							case (mName == "Get" || mName == "GetOr" || mName == "At") && len(call.Args) >= 1:
								var gVar types.Object
								if pIdx >= 2 {
									if a, isA := parents[pIdx-2].(*ast.AssignStmt); isA && len(a.Lhs) == 1 && len(a.Rhs) == 1 && a.Rhs[0] == call {
										gVar = lc.r.object(a.Lhs[0])
									}
								}
								uses = append(uses, vUse{node: call, getKey: types.ExprString(call.Args[0]), getVar: gVar})
								return
							case ownedForm[mName] != "" || strings.HasSuffix(mName, "Owned"):
								sKey := ""
								if (mName == "Set" || mName == "SetOwned") && len(call.Args) >= 1 {
									sKey = types.ExprString(call.Args[0])
								}
								selfUp := false
								afterPos := call.End()
								if cur == id && pIdx >= 2 {
									if a, isA := parents[pIdx-2].(*ast.AssignStmt); isA && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 && lc.r.object(a.Lhs[0]) == v && a.Rhs[0] == call {
										selfUp = true
										afterPos = a.End()
										for k := pIdx - 3; k >= 0; k-- {
											switch lp := parents[k].(type) {
											case *ast.ForStmt:
												afterPos = lp.End()
											case *ast.RangeStmt:
												afterPos = lp.End()
											}
										}
									}
								}
								uses = append(uses, vUse{node: call, consuming: true, mutating: true, selfUpdate: selfUp, afterPos: afterPos, setKey: sKey})
								return
							case readsOnly[mName]:
								uses = append(uses, vUse{node: call})
								return
							}
						}
					}
					// Field access `cur.Field`: if the field type does NOT mention G, it's a pure scalar read!
					if !mentionsG(lc.r.info.TypeOf(sel)) {
						uses = append(uses, vUse{node: sel, scalar: true})
						return
					}
					cur = sel
					pIdx--
					continue
				}
				break
			}
			// Now check parent of `cur`.
			if pIdx < 0 {
				uses = append(uses, vUse{node: cur, consuming: true})
				return
			}
			switch p := parents[pIdx].(type) {
			case *ast.CallExpr:
				callee := lc.r.object(p.Fun)
				if callee != nil && lc.tagOnly[callee] {
					uses = append(uses, vUse{node: p, scalar: true})
					return
				}
				if callee != nil && !treeFns[callee] && !reachesMut[callee] {
					// Strictly read-only helper (e.g. `get`, `find`, `startIndex`, `visitCount`).
					uses = append(uses, vUse{node: p})
					return
				}
				// Passing `cur` to a mutator helper like `replace(slots, i, val)` or `into(n, w, i, e)`.
				sKey := ""
				if callee != nil && lc.isReplaceHelper(callee) && len(p.Args) >= 3 && p.Args[1] == cur {
					sKey = types.ExprString(p.Args[2])
				}
				// Check if `p` is `into(ctx__, n, w, i, n.Edges.GetOr(i, ...))` (paired parent + extracted child)!
				if callee != nil && len(p.Args) >= 2 && lc.isPairedSlotHelper(callee, p, cur) {
					sKey = lc.pairedHelperKey(callee, p, cur)
				}
				uses = append(uses, vUse{node: p, consuming: true, mutating: callee != nil && reachesMut[callee], setKey: sKey})
			case *ast.KeyValueExpr, *ast.CompositeLit, *ast.ReturnStmt:
				uses = append(uses, vUse{node: cur, consuming: true})
			case *ast.TypeAssertExpr:
				// Type switch `switch t := v.(type)` — consumption tracked on the case variable `t`.
				return
			default:
				uses = append(uses, vUse{node: cur, consuming: true})
			}
		})

		// Verify pairwise compatibility of all uses of `v`!
		for i := 0; i < len(uses); i++ {
			ui := uses[i]
			if !ui.consuming {
				continue
			}
			for j := 0; j < len(uses); j++ {
				if i == j {
					continue
				}
				uj := uses[j]
				if mutuallyExclusive(fn.Body, ui.node, uj.node) {
					continue
				}
				// A direct self-reassignment `v = v.Op(...)` (optionally in a loop) replaces `v`
				// linearly in place, so a subsequent use `uj` strictly after the update/loop sees
				// the single updated value rather than aliasing the pre-update value.
				if ui.selfUpdate && uj.node.Pos() >= ui.afterPos {
					continue
				}
				if uj.selfUpdate && ui.node.Pos() >= uj.afterPos {
					continue
				}
				// Pure scalar / tagOnly read is allowed alongside or even after a mutating call
				// (e.g. `isEmpty(old)` after `erase(old)` in `xarray`, or `n.Used` / `n.Count` / `e.Label`).
				if uj.scalar {
					continue
				}
				// If ui is a same-key overwrite `Set(k, ...)` (or `replace(v, k, ...)` or paired helper)
				// and uj is `Get(k)` / `GetOr(k, ...)` BEFORE ui with the EXACT SAME key `k` -> ALLOWED!
				if uj.getKey != "" && ui.setKey != "" && uj.getKey == ui.setKey && uj.node.End() <= ui.node.Pos() {
					// Make sure uj is NOT inside ui's sibling arguments AFTER ui ran (uj.End() <= ui.Pos() or uj inside ui's arg before set).
					continue
				}
				// Also allow `Get(k)` INSIDE `ui` when `ui` is `into(ctx__, n, w, i, n.Edges.GetOr(i, ...))`!
				if uj.getKey != "" && ui.setKey != "" && uj.getKey == ui.setKey && ui.node.Pos() <= uj.node.Pos() && uj.node.End() <= ui.node.End() {
					continue
				}
				// Any non-consuming read BEFORE a consuming use (e.g. `startIndex(n.Edges, ...)` before `n.Edges.Append` or `into`) is ALLOWED!
				if !uj.consuming && uj.node.End() <= ui.node.Pos() {
					// A `Get`/`GetOr`/`At` before a non-mutating return/pass (like `if t3 := dir.Entries.Get(name); t3.Some { return dir }`)
					// is safe iff the extracted var `uj.getVar` is NEVER used (except `.Some` / `.Ok` / type-switch)
					// on any path compatible with `ui`.
					if uj.getKey == "" {
						continue
					}
					if !ui.mutating && uj.getVar != nil && !lc.varUsedAlongPath(fn.Body, uj.getVar, ui.node) {
						continue
					}
				}
				lcDbg("Tree linearity conflict in %s on var %s: ui=%s (mut=%v setKey=%q) vs uj=%s (cons=%v getKey=%q)",
					fn.Name.Name, v.Name(), types.ExprString(ui.node.(ast.Expr)), ui.mutating, ui.setKey,
					types.ExprString(uj.node.(ast.Expr)), uj.consuming, uj.getKey)
				// Otherwise: two live consuming uses, or a read AFTER a consuming use, or mismatched Get/Set key!
				return false
			}
		}
	}
	return true
}

func (lc *linearChecker) varUsedAlongPath(body *ast.BlockStmt, v types.Object, target ast.Node) bool {
	used := false
	walk(body, func(n ast.Node, parents []ast.Node) {
		if used {
			return
		}
		id, isId := n.(*ast.Ident)
		if !isId || lc.r.info.Uses[id] != v {
			return
		}
		if mutuallyExclusive(body, id, target) {
			return
		}
		// Allow `v.Some` (pure bool check) and `switch x := v.Value.(type)` (only flag if `x` itself is used on `target`'s path!).
		if len(parents) > 0 {
			if sel, isSel := parents[len(parents)-1].(*ast.SelectorExpr); isSel && sel.X == id {
				if sel.Sel.Name == "Some" {
					return
				}
				if sel.Sel.Name == "Value" && len(parents) >= 2 {
					if _, isTA := parents[len(parents)-2].(*ast.TypeAssertExpr); isTA {
						// Check the CaseClause variable on `target`'s branch (if any):
						for i := len(parents) - 3; i >= 0; i-- {
							if ts, isTS := parents[i].(*ast.TypeSwitchStmt); isTS {
								for _, c := range ts.Body.List {
									cc := c.(*ast.CaseClause)
									if cObj := lc.r.info.Implicits[cc]; cObj != nil {
										if lc.varUsedAlongPath(body, cObj, target) {
											used = true
										}
									}
								}
								return
							}
						}
					}
				}
			}
			// Ignore `_ = v`
			if a, isA := parents[len(parents)-1].(*ast.AssignStmt); isA && len(a.Lhs) == 1 && blank(a.Lhs[0]) && a.Rhs[0] == id {
				return
			}
		}
		used = true
	})
	return used
}

func (lc *linearChecker) isCollectionFreeVariant(id *ast.Ident, parents []ast.Node, isMutCol func(types.Type) bool) bool {
	obj := lc.r.info.Uses[id]
	if obj == nil {
		return false
	}
	t := types.Unalias(obj.Type())
	// If `id` is the switched variable of an enclosing `switch x := id.(type) { case V: ... }`,
	// refine its proven dynamic type to `V`!
	for i := len(parents) - 1; i >= 1; i-- {
		cc, isCC := parents[i].(*ast.CaseClause)
		if !isCC || len(cc.List) != 1 {
			continue
		}
		// parents[i-1] is BlockStmt (switch body), parents[i-2] is TypeSwitchStmt.
		if i < 2 {
			continue
		}
		ts, isTS := parents[i-2].(*ast.TypeSwitchStmt)
		if !isTS {
			continue
		}
		var swExpr ast.Expr
		switch a := ts.Assign.(type) {
		case *ast.AssignStmt:
			if len(a.Rhs) == 1 {
				if ta, ok := a.Rhs[0].(*ast.TypeAssertExpr); ok {
					swExpr = ta.X
				}
			}
		case *ast.ExprStmt:
			if ta, ok := a.X.(*ast.TypeAssertExpr); ok {
				swExpr = ta.X
			}
		}
		if swExpr != nil && lc.r.object(swExpr) == obj {
			if ct := lc.r.info.TypeOf(cc.List[0]); ct != nil {
				t = types.Unalias(ct)
				break
			}
		}
	}
	if st, ok := t.Underlying().(*types.Struct); ok {
		for f := range st.Fields() {
			if lc.typeContains(f.Type(), isMutCol) {
				return false
			}
		}
		return true
	}
	return false
}

// isReplaceHelper recognizes tiny single-return `func replace(ctx, xs, i, x) { return xs.Set(i, x) }` wrappers.
func (lc *linearChecker) isReplaceHelper(callee types.Object) bool {
	fn := lc.funcs[callee]
	if fn == nil || len(fn.Body.List) != 1 {
		return false
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	c, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || len(c.Args) != 2 {
		return false
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	return ok && (sel.Sel.Name == "Set" || sel.Sel.Name == "SetOwned") && isList(lc.r.info.TypeOf(sel.X))
}

// isPairedSlotHelper checks whether `callee` (e.g. `patriciatrie.into(ctx__, n, w, i, e)`)
// never reads `parentParam`'s collection field at all and ONLY overwrites it at index `idxParam`.
func (lc *linearChecker) isPairedSlotHelper(callee types.Object, call *ast.CallExpr, parentArg ast.Expr) bool {
	return lc.pairedHelperKey(callee, call, parentArg) != ""
}

func (lc *linearChecker) pairedHelperKey(callee types.Object, call *ast.CallExpr, parentArg ast.Expr) string {
	fn := lc.funcs[callee]
	if fn == nil || fn.Body == nil {
		return ""
	}
	var params []types.Object
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			params = append(params, lc.r.info.Defs[nm])
		}
	}
	if len(params) != len(call.Args) {
		return ""
	}
	pIdx := -1
	for i, a := range call.Args {
		if a == parentArg {
			pIdx = i
			break
		}
	}
	if pIdx < 0 {
		return ""
	}
	parentParam := params[pIdx]
	// Inspect every use of `parentParam` inside `fn.Body`:
	// Every collection-field use MUST be a single `replace(parentParam.<Col>, idxParam, ...)` or
	// `parentParam.<Col>.Set(idxParam, ...)` — zero reads of `parentParam.<Col>`!
	var idxParam types.Object
	colWrites := 0
	ok := true
	walk(fn.Body, func(n ast.Node, parents []ast.Node) {
		if !ok {
			return
		}
		id, isId := n.(*ast.Ident)
		if !isId || lc.r.info.Uses[id] != parentParam {
			return
		}
		if len(parents) == 0 {
			ok = false
			return
		}
		sel, isSel := parents[len(parents)-1].(*ast.SelectorExpr)
		if !isSel || sel.X != id {
			ok = false
			return
		}
		if !isList(lc.r.info.TypeOf(sel)) {
			return // scalar field read like `n.Count`, `n.Total`
		}
		// Must be arg 1 of `replace(ctx__, n.Edges, i, ...)` or receiver of `n.Edges.Set(i, ...)`.
		if len(parents) >= 2 {
			if c, isC := parents[len(parents)-2].(*ast.CallExpr); isC {
				if lc.isReplaceHelper(lc.r.object(c.Fun)) && len(c.Args) == 4 && c.Args[1] == sel {
					if ip := lc.r.object(c.Args[2]); ip != nil && slices.Contains(params, ip) {
						idxParam = ip
						colWrites++
						return
					}
				}
			}
			if s2, isS2 := parents[len(parents)-2].(*ast.SelectorExpr); isS2 && (s2.Sel.Name == "Set" || s2.Sel.Name == "SetOwned") && len(parents) >= 3 {
				if c, isC := parents[len(parents)-3].(*ast.CallExpr); isC && len(c.Args) == 2 {
					if ip := lc.r.object(c.Args[0]); ip != nil && slices.Contains(params, ip) {
						idxParam = ip
						colWrites++
						return
					}
				}
			}
		}
		ok = false
	})
	if !ok || colWrites != 1 || idxParam == nil {
		return ""
	}
	for i, p := range params {
		if p == idxParam {
			return types.ExprString(call.Args[i])
		}
	}
	return ""
}
