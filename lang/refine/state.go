// Direct-Style User State Monad Worker-Wrapper (`directState`) & Idris Vec Point-Update
// Lowering (`vecPointUpdate`).
//
//  1. `directState`: pairs with Stage-1's flat State-monad `Do(stateMonad, ...)` lowering.
//     Any top-level non-generic function `func f(ctx__ rt.Env, args...) StateT` whose body is
//     `return StateT{Run: func(s S) PairT { body }}` is split into a direct-style worker
//     `func f__srun(ctx__ rt.Env, args..., s S) PairT { body }` (with `s` last so left-to-right
//     Go argument evaluation order is 100% preserved) plus a 1-line wrapper `f`. Every call
//     `f(ctx__, args...).Run(st)` in the program is then lowered to `f__srun(ctx__, args..., st)`
//     with zero closure allocation and full Go inlining. Immutable once-initialized State globals
//     (such as `getVMState`) are likewise inlined at `.Run(st)` call sites.
//
//  2. `vecPointUpdate`: recognizes the canonical Idris `Vec<T, N>` point-update pattern
//     `vec(idx === 0 ? val : regs.nth(0), ..., idx === N-1 ? val : regs.nth(N-1))` after
//     `flattenClosures` and lowers it to `return regs.Set(idx, val)` (when `len(regs.Items) == N`
//     is proven by exact-length inference, or guarded by `if len(regs.Items) == N`), letting
//     the subsequent `inPlace` ownership pass convert it to zero-allocation `regs.SetOwned`.
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
)

type stateWorkerInfo struct {
	decl     *ast.FuncDecl
	fnObj    types.Object
	runField string
	worker   string
	paramCnt int
	lit      *ast.FuncLit
	compType ast.Expr
	keyed    bool
	sParam   string
	sType    ast.Expr
	pairType ast.Expr
}

type stateConstGlobal struct {
	obj      types.Object
	runField string
	sObj     types.Object
	retExpr  ast.Expr
	isIdent  bool // true when `func(s S) Pair { return Pair{Val: s, Next: s} }` (getState)
}

// directState splits State-returning functions into zero-allocation `f__srun` workers
// and rewrites every `f(...).Run(st)` call site directly to `f__srun(..., st)`.
func (r *refiner) directState(file *ast.File) {
	taken := map[string]bool{}
	for _, d := range file.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			if x.Recv == nil {
				taken[x.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, sp := range x.Specs {
				if vs, ok := sp.(*ast.ValueSpec); ok {
					for _, nm := range vs.Names {
						taken[nm.Name] = true
					}
				}
			}
		}
	}

	// 1. Collect candidate State-returning top-level functions.
	candidates := map[types.Object]*stateWorkerInfo{}
	var order []*stateWorkerInfo
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Body == nil || len(fn.Body.List) != 1 {
			continue
		}
		fnObj := r.info.Defs[fn.Name]
		if fnObj == nil {
			continue
		}
		sig, ok := fnObj.Type().(*types.Signature)
		if !ok || sig.Results().Len() != 1 {
			continue
		}
		runField, ok := singleFuncStructField(sig.Results().At(0).Type())
		if !ok {
			continue
		}
		ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		comp, lit, keyed, ok := matchStateStructLit(ret.Results[0], runField)
		if !ok || lit.Body == nil || lit.Type.Params == nil || lit.Type.Results == nil || len(lit.Type.Results.List) != 1 {
			continue
		}
		// Require single parameter on the Run closure.
		sName, sType, ok := singleClosureParam(lit.Type.Params)
		if !ok {
			continue
		}
		wName := fn.Name.Name + "__srun"
		if taken[wName] {
			continue
		}
		info := &stateWorkerInfo{
			decl:     fn,
			fnObj:    fnObj,
			runField: runField,
			worker:   wName,
			paramCnt: sig.Params().Len(),
			lit:      lit,
			compType: comp.Type,
			keyed:    keyed,
			sParam:   sName,
			sType:    sType,
			pairType: lit.Type.Results.List[0].Type,
		}
		candidates[fnObj] = info
		order = append(order, info)
	}

	// 2. Also detect immutable package-level State globals assigned once in `main`
	//    (e.g. `getVMState = State[VMState]{Run: func(s VMState) record9[VMState] { return record9[VMState]{Value: s, Next: s} }}`).
	constGlobals := r.findConstStateGlobals(file)

	// 3. Find which candidate functions actually have at least one direct `f(...).Run(st)` call site.
	calledDirect := map[types.Object]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		outerCall, ok := n.(*ast.CallExpr)
		if !ok || len(outerCall.Args) != 1 {
			return true
		}
		sel, ok := ast.Unparen(outerCall.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		innerCall, ok := ast.Unparen(sel.X).(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := ast.Unparen(innerCall.Fun).(*ast.Ident); ok {
			if obj := r.info.Uses[id]; obj != nil {
				if info := candidates[obj]; info != nil && info.runField == sel.Sel.Name && len(innerCall.Args) == info.paramCnt {
					calledDirect[obj] = true
				}
			}
		}
		return true
	})

	// 4. Split every directly-invoked candidate into `f__srun` + thin wrapper `f`.
	active := map[types.Object]*stateWorkerInfo{}
	var newDecls []ast.Decl
	for _, info := range order {
		if !calledDirect[info.fnObj] {
			continue
		}
		active[info.fnObj] = info
		fn := info.decl

		// Collect outer parameter names, filling any blanks so wrapper can forward them.
		usedNames := map[string]bool{}
		var outerParamNames []string
		var workerParams []*ast.Field
		var wrapperParams []*ast.Field
		paramIdx := 0
		if fn.Type.Params != nil {
			for _, field := range fn.Type.Params.List {
				for _, nm := range field.Names {
					pName := nm.Name
					if pName == "_" {
						pName = "sp__" + strconv.Itoa(paramIdx)
						nm.Name = pName
					}
					usedNames[pName] = true
					outerParamNames = append(outerParamNames, pName)
					workerParams = append(workerParams, &ast.Field{
						Names: []*ast.Ident{ident(pName)},
						Type:  cloneExprPlain(field.Type),
					})
					wrapperParams = append(wrapperParams, &ast.Field{
						Names: []*ast.Ident{ident(pName)},
						Type:  cloneExprPlain(field.Type),
					})
					paramIdx++
				}
			}
		}
		// Ensure closure's state parameter does not collide with outer function parameters.
		sName := info.sParam
		if sName == "_" {
			sName = "_"
		} else if usedNames[sName] {
			fresh := "st__srun"
			for usedNames[fresh] {
				fresh += "_"
			}
			if sId := info.lit.Type.Params.List[0].Names[0]; sId != nil {
				if sObj := r.info.Defs[sId]; sObj != nil {
					renameIdentObj(info.lit.Body, sObj, fresh, r.info)
				}
			}
			sName = fresh
		}
		workerParams = append(workerParams, &ast.Field{
			Names: []*ast.Ident{ident(sName)},
			Type:  cloneExprPlain(info.sType),
		})

		workerDecl := &ast.FuncDecl{
			Name: ident(info.worker),
			Type: &ast.FuncType{
				Params:  &ast.FieldList{List: workerParams},
				Results: &ast.FieldList{List: []*ast.Field{{Type: cloneExprPlain(info.pairType)}}},
			},
			Body: info.lit.Body,
		}
		newDecls = append(newDecls, workerDecl)

		// Rewrite `f` into thin 1-line wrapper preserving first-class State values.
		wrapStateName := "s__wrap"
		for usedNames[wrapStateName] {
			wrapStateName += "_"
		}
		callArgs := make([]ast.Expr, 0, len(outerParamNames)+1)
		for _, pn := range outerParamNames {
			callArgs = append(callArgs, ident(pn))
		}
		callArgs = append(callArgs, ident(wrapStateName))
		wrapCall := &ast.CallExpr{Fun: ident(info.worker), Args: callArgs}
		wrapLit := &ast.FuncLit{
			Type: &ast.FuncType{
				Params:  &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ident(wrapStateName)}, Type: cloneExprPlain(info.sType)}}},
				Results: &ast.FieldList{List: []*ast.Field{{Type: cloneExprPlain(info.pairType)}}},
			},
			Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{wrapCall}}}},
		}
		var elt ast.Expr = wrapLit
		if info.keyed {
			elt = &ast.KeyValueExpr{Key: ident(info.runField), Value: wrapLit}
		}
		fn.Type.Params = &ast.FieldList{List: wrapperParams}
		fn.Body = &ast.BlockStmt{List: []ast.Stmt{
			&ast.ReturnStmt{Results: []ast.Expr{
				&ast.CompositeLit{Type: cloneExprPlain(info.compType), Elts: []ast.Expr{elt}},
			}},
		}}
		r.counts["direct-state"]++
	}

	if len(active) == 0 && len(constGlobals) == 0 {
		return
	}
	file.Decls = append(file.Decls, newDecls...)

	// 5a. Collapse identity `getState` 3-line idioms:
	//       r := getVMState.Run(st); st = r.Next; v := r.Value
	//     directly into `v := st` so no spurious `Pair{Value: st, Next: st}` struct copy
	//     aliases `st` across subsequent ownership analysis (`inPlace`).
	if len(constGlobals) > 0 {
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if obj := r.info.Defs[fn.Name]; obj != nil && active[obj] != nil {
				continue
			}
			eachListIn(fn.Body, func(list []ast.Stmt) []ast.Stmt {
				list = slices.Clone(list)
				for i := 0; i+2 < len(list); i++ {
					a0, ok0 := list[i].(*ast.AssignStmt)
					a1, ok1 := list[i+1].(*ast.AssignStmt)
					a2, ok2 := list[i+2].(*ast.AssignStmt)
					if !ok0 || !ok1 || !ok2 || a0.Tok != token.DEFINE || a1.Tok != token.ASSIGN || a2.Tok != token.DEFINE ||
						len(a0.Lhs) != 1 || len(a0.Rhs) != 1 || len(a1.Lhs) != 1 || len(a1.Rhs) != 1 || len(a2.Lhs) != 1 || len(a2.Rhs) != 1 {
						continue
					}
					rId, okR := a0.Lhs[0].(*ast.Ident)
					outerCall, okC := ast.Unparen(a0.Rhs[0]).(*ast.CallExpr)
					if !okR || !okC || len(outerCall.Args) != 1 {
						continue
					}
					sel, okS := ast.Unparen(outerCall.Fun).(*ast.SelectorExpr)
					if !okS {
						continue
					}
					gId, okG := ast.Unparen(sel.X).(*ast.Ident)
					stArg, okArg := ast.Unparen(outerCall.Args[0]).(*ast.Ident)
					if !okG || !okArg {
						continue
					}
					gObj := r.info.Uses[gId]
					cg := constGlobals[gObj]
					if cg == nil || !cg.isIdent || cg.runField != sel.Sel.Name {
						continue
					}
					// Verify a1 is `st = r.<Next>` and a2 is `v := r.<Val>`.
					lhs1, okL1 := a1.Lhs[0].(*ast.Ident)
					rhs1, okR1 := ast.Unparen(a1.Rhs[0]).(*ast.SelectorExpr)
					rhs2, okR2 := ast.Unparen(a2.Rhs[0]).(*ast.SelectorExpr)
					if !okL1 || !okR1 || !okR2 || lhs1.Name != stArg.Name {
						continue
					}
					r1Id, ok1Id := ast.Unparen(rhs1.X).(*ast.Ident)
					r2Id, ok2Id := ast.Unparen(rhs2.X).(*ast.Ident)
					if !ok1Id || !ok2Id || r1Id.Name != rId.Name || r2Id.Name != rId.Name {
						continue
					}
					// Ensure rId is never referenced after statement i+2.
					usedLater := false
					for j := i + 3; j < len(list); j++ {
						ast.Inspect(list[j], func(n ast.Node) bool {
							if id, ok := n.(*ast.Ident); ok && id.Name == rId.Name {
								usedLater = true
							}
							return !usedLater
						})
					}
					if usedLater {
						continue
					}
					a2.Rhs[0] = ident(stArg.Name)
					list = slices.Delete(list, i, i+2)
					r.counts["direct-state"]++
				}
				return list
			})
		}
	}

	// 5b. Rewrite all `f(...).Run(st)` -> `f__srun(..., st)` and remaining `constGlobal.Run(st)` -> inline expr.
	var rw func(e ast.Expr) ast.Expr
	rw = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		walkExprChildren(e, rw)
		outerCall, ok := e.(*ast.CallExpr)
		if !ok || len(outerCall.Args) != 1 {
			return e
		}
		sel, ok := ast.Unparen(outerCall.Fun).(*ast.SelectorExpr)
		if !ok {
			return e
		}
		// Case A: `f(ctx__, args...).Run(st)` -> `f__srun(ctx__, args..., st)`
		if innerCall, ok := ast.Unparen(sel.X).(*ast.CallExpr); ok {
			if id, ok := ast.Unparen(innerCall.Fun).(*ast.Ident); ok {
				if obj := r.info.Uses[id]; obj != nil {
					if info := active[obj]; info != nil && info.runField == sel.Sel.Name && len(innerCall.Args) == info.paramCnt {
						args := append(slices.Clone(innerCall.Args), outerCall.Args[0])
						r.counts["direct-state"]++
						return &ast.CallExpr{Fun: ident(info.worker), Args: args}
					}
				}
			}
		}
		// Case B: `constGlobal.Run(identSt)` -> cloned body expr with `s -> identSt`.
		if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
			if obj := r.info.Uses[id]; obj != nil {
				if cg := constGlobals[obj]; cg != nil && cg.runField == sel.Sel.Name {
					if argId, okArg := ast.Unparen(outerCall.Args[0]).(*ast.Ident); okArg {
						r.counts["direct-state"]++
						return r.cloneSubst(cg.retExpr, map[types.Object]ast.Expr{cg.sObj: ident(argId.Name)})
					}
				}
			}
		}
		return e
	}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			// Do not rewrite the newly created wrapper bodies back into infinite recursion.
			if obj := r.info.Defs[fn.Name]; obj != nil && active[obj] != nil {
				continue
			}
			rewriteNodeExprs(fn.Body, rw)
		}
	}

	// 6. Prune unreferenced State wrapper functions whose call sites were all rewritten
	//    to `f__srun` so their escaping `func(s__wrap)` closures never poison `inPlace`.
	if len(active) > 0 {
		referenced := map[types.Object]bool{}
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok {
				if obj := r.info.Defs[fn.Name]; obj != nil && active[obj] != nil {
					continue
				}
			}
			ast.Inspect(d, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if obj := r.info.Uses[id]; obj != nil && active[obj] != nil {
						referenced[obj] = true
					}
				}
				return true
			})
		}
		kept := file.Decls[:0]
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name != "main" && fn.Name.Name != "init" {
				if obj := r.info.Defs[fn.Name]; obj != nil && active[obj] != nil && !referenced[obj] {
					continue
				}
			}
			kept = append(kept, d)
		}
		file.Decls = kept
	}
}

func singleFuncStructField(t types.Type) (string, bool) {
	if t == nil {
		return "", false
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok || st.NumFields() != 1 {
		return "", false
	}
	f := st.Field(0)
	sig, ok := f.Type().Underlying().(*types.Signature)
	if !ok || sig.Params().Len() != 1 || sig.Results().Len() != 1 || sig.Variadic() {
		return "", false
	}
	return f.Name(), true
}

func matchStateStructLit(e ast.Expr, runField string) (*ast.CompositeLit, *ast.FuncLit, bool, bool) {
	comp, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || len(comp.Elts) != 1 || comp.Type == nil {
		return nil, nil, false, false
	}
	switch el := comp.Elts[0].(type) {
	case *ast.KeyValueExpr:
		k, ok := el.Key.(*ast.Ident)
		if !ok || k.Name != runField {
			return nil, nil, false, false
		}
		lit, ok := ast.Unparen(el.Value).(*ast.FuncLit)
		return comp, lit, true, ok
	default:
		lit, ok := ast.Unparen(el).(*ast.FuncLit)
		return comp, lit, false, ok
	}
}

func singleClosureParam(fl *ast.FieldList) (string, ast.Expr, bool) {
	if fl == nil || len(fl.List) != 1 || len(fl.List[0].Names) != 1 {
		return "", nil, false
	}
	return fl.List[0].Names[0].Name, fl.List[0].Type, true
}

func (r *refiner) findConstStateGlobals(file *ast.File) map[types.Object]*stateConstGlobal {
	// Collect package-level var objects of single-func struct type.
	candidates := map[types.Object]string{}
	for _, d := range file.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, sp := range gen.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok || len(vs.Values) != 0 {
				continue
			}
			for _, nm := range vs.Names {
				obj := r.info.Defs[nm]
				if obj == nil {
					continue
				}
				if rf, ok := singleFuncStructField(obj.Type()); ok {
					candidates[obj] = rf
				}
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	assigns := map[types.Object][]*ast.AssignStmt{}
	ast.Inspect(file, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			if obj := r.object(a.Lhs[0]); obj != nil {
				if _, ok := candidates[obj]; ok {
					assigns[obj] = append(assigns[obj], a)
				}
			}
		}
		return true
	})
	out := map[types.Object]*stateConstGlobal{}
	for obj, rf := range candidates {
		list := assigns[obj]
		if len(list) != 1 {
			continue
		}
		_, lit, _, ok := matchStateStructLit(list[0].Rhs[0], rf)
		if !ok || lit.Body == nil || len(lit.Body.List) != 1 {
			continue
		}
		ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		if lit.Type.Params == nil || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 1 {
			continue
		}
		sObj := r.info.Defs[lit.Type.Params.List[0].Names[0]]
		if sObj == nil {
			continue
		}
		// Ensure return expression references ONLY sObj (no outer locals) and is pure.
		pure := true
		ast.Inspect(ret.Results[0], func(n ast.Node) bool {
			if !pure {
				return false
			}
			switch x := n.(type) {
			case *ast.CallExpr, *ast.FuncLit:
				pure = false
			case *ast.Ident:
				if u := r.info.Uses[x]; u != nil {
					if v, isVar := u.(*types.Var); isVar && !v.IsField() && v != sObj {
						pure = false
					}
				}
			}
			return pure
		})
		if pure {
			isIdent := false
			if cl, ok := ast.Unparen(ret.Results[0]).(*ast.CompositeLit); ok && len(cl.Elts) == 2 {
				allS := true
				for _, el := range cl.Elts {
					v := el
					if kv, ok := el.(*ast.KeyValueExpr); ok {
						v = kv.Value
					}
					id, okId := ast.Unparen(v).(*ast.Ident)
					if !okId || r.info.Uses[id] != sObj {
						allS = false
						break
					}
				}
				isIdent = allS
			}
			out[obj] = &stateConstGlobal{obj: obj, runField: rf, sObj: sObj, retExpr: ret.Results[0], isIdent: isIdent}
		}
	}
	return out
}

// ---- vecPointUpdate: lower N-way Vec<T, N> point-update `rt.ListOf(fc__1..N)` -> `regs.Set(idx, val)` ----

func (r *refiner) vecPointUpdate(file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		stmts := fn.Body.List
		if len(stmts) < 5 || len(stmts)%2 != 1 {
			continue
		}
		n := (len(stmts) - 1) / 2
		ret, ok := stmts[len(stmts)-1].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
		if !ok || len(call.Args) != n {
			continue
		}
		fun := ast.Unparen(call.Fun)
		if ix, isIx := fun.(*ast.IndexExpr); isIx {
			fun = ast.Unparen(ix.X)
		}
		sel, ok := fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "ListOf" || !isRTPkg(r, sel.X) {
			continue
		}

		var idxObj, valObj, regsObj types.Object
		var regsName, idxName, valName string
		matched := true
		for k := 0; k < n; k++ {
			declStmt, okD := stmts[2*k].(*ast.DeclStmt)
			ifStmt, okI := stmts[2*k+1].(*ast.IfStmt)
			if !okD || !okI || ifStmt.Init != nil {
				matched = false
				break
			}
			gen, okG := declStmt.Decl.(*ast.GenDecl)
			if !okG || gen.Tok != token.VAR || len(gen.Specs) != 1 {
				matched = false
				break
			}
			vs, okV := gen.Specs[0].(*ast.ValueSpec)
			if !okV || len(vs.Names) != 1 || len(vs.Values) != 0 {
				matched = false
				break
			}
			tmpId := vs.Names[0]
			tmpObj := r.info.Defs[tmpId]
			argId, okA := ast.Unparen(call.Args[k]).(*ast.Ident)
			if !okA || r.info.Uses[argId] != tmpObj || tmpObj == nil {
				matched = false
				break
			}
			// Match `if idx == rt.Int(k)`
			cond, okC := ast.Unparen(ifStmt.Cond).(*ast.BinaryExpr)
			if !okC || cond.Op != token.EQL {
				matched = false
				break
			}
			cIdxId, okCI := ast.Unparen(cond.X).(*ast.Ident)
			if !okCI || !isIntConstExpr(cond.Y, int64(k)) {
				matched = false
				break
			}
			// Match `{ tmp = val } else { tmp = regs.Items[k] }`
			thenBlock := ifStmt.Body
			elseBlock, okE := ifStmt.Else.(*ast.BlockStmt)
			if thenBlock == nil || !okE || len(thenBlock.List) != 1 || len(elseBlock.List) != 1 {
				matched = false
				break
			}
			thenAsgn, okTA := thenBlock.List[0].(*ast.AssignStmt)
			elseAsgn, okEA := elseBlock.List[0].(*ast.AssignStmt)
			if !okTA || !okEA || thenAsgn.Tok != token.ASSIGN || elseAsgn.Tok != token.ASSIGN ||
				len(thenAsgn.Lhs) != 1 || len(thenAsgn.Rhs) != 1 || len(elseAsgn.Lhs) != 1 || len(elseAsgn.Rhs) != 1 {
				matched = false
				break
			}
			if r.object(thenAsgn.Lhs[0]) != tmpObj || r.object(elseAsgn.Lhs[0]) != tmpObj {
				matched = false
				break
			}
			vId, okVI := ast.Unparen(thenAsgn.Rhs[0]).(*ast.Ident)
			if !okVI {
				matched = false
				break
			}
			rId, okRI := matchListIndexConst(r, elseAsgn.Rhs[0], int64(k))
			if !okRI {
				matched = false
				break
			}
			ciObj, viObj, riObj := r.info.Uses[cIdxId], r.info.Uses[vId], r.info.Uses[rId]
			if ciObj == nil || viObj == nil || riObj == nil || !library(riObj.Type(), "List") {
				matched = false
				break
			}
			if k == 0 {
				idxObj, valObj, regsObj = ciObj, viObj, riObj
				idxName, valName, regsName = cIdxId.Name, vId.Name, rId.Name
			} else if ciObj != idxObj || viObj != valObj || riObj != regsObj {
				matched = false
				break
			}
		}
		if !matched || regsObj == nil {
			continue
		}
		// Replace body with exact-length guarded `regs.Set(idx, val)` so `len(regs.Items) == N`
		// is 100% sound for every possible runtime slice length, while `inPlace` promotes
		// `regs.Set(idx, val)` to zero-allocation `regs.SetOwned(idx, val)`.
		setRet := &ast.ReturnStmt{Results: []ast.Expr{
			&ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident(regsName), Sel: ident("Set")},
				Args: []ast.Expr{ident(idxName), ident(valName)},
			},
		}}
		guard := &ast.IfStmt{
			Cond: &ast.BinaryExpr{
				X: &ast.CallExpr{
					Fun:  ident("len"),
					Args: []ast.Expr{&ast.SelectorExpr{X: ident(regsName), Sel: ident("Items")}},
				},
				Op: token.EQL,
				Y:  &ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(n)},
			},
			Body: &ast.BlockStmt{List: []ast.Stmt{setRet}},
		}
		fn.Body.List = slices.Insert(fn.Body.List, 0, ast.Stmt(guard))
		r.counts["vec-set"]++
	}
}

func isIntConstExpr(e ast.Expr, want int64) bool {
	e = ast.Unparen(e)
	if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.INT {
		v, err := strconv.ParseInt(lit.Value, 0, 64)
		return err == nil && v == want
	}
	if call, ok := e.(*ast.CallExpr); ok && len(call.Args) == 1 {
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Int" {
			return isIntConstExpr(call.Args[0], want)
		}
	}
	return false
}

func matchListIndexConst(r *refiner, e ast.Expr, want int64) (*ast.Ident, bool) {
	e = ast.Unparen(e)
	// Form A: `regs.Items[k]`
	if ix, ok := e.(*ast.IndexExpr); ok && isIntConstExpr(ix.Index, want) {
		if sel, ok := ast.Unparen(ix.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" {
			if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
				return id, true
			}
		}
	}
	// Form B: `regs.At(rt.Int(k))`
	if call, ok := e.(*ast.CallExpr); ok && len(call.Args) == 1 && isIntConstExpr(call.Args[0], want) {
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "At" {
			if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
				return id, true
			}
		}
	}
	return nil, false
}
