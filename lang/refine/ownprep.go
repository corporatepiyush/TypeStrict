// Ownership-enabling preparation passes (run before `inPlace`):
//  1. `cse`: Pure Common Subexpression Elimination within straight-line statement lists.
//     When two statements in the same block unconditionally evaluate the exact same pure
//     user-function call (such as `cut(cut(m, from), to)` appearing twice in `rangemap.assign`),
//     hoisting `cse__N := E` once both halves CPU work AND removes the duplicate use of `m`
//     that previously forced `inPlace` to mark `m` shared and copy the entire dictionary.
//  2. `sinkDefs`: Single-branch definition sinking.
//     When a pure, non-trapping definition `v := expr` (such as `split_` in `patriciatrie.into`)
//     precedes an `if cond { then } else { else }` and `v` is ONLY read inside ONE branch
//     (and never in `cond` or after the `if`), moving `v := expr` into that branch both avoids
//     unused allocations on the other branch AND removes the spurious live-across-keep aliasing
//     of variables captured by `expr` (such as `e.Child`).
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
)

// ---- 1. cse: pure common subexpression elimination ----

// cse hoists duplicate pure top-level function calls within the same statement list.
func (r *refiner) cse(file *ast.File) {
	// Identify pure top-level functions (every top-level func whose signature does not
	// involve IO/STM and whose body makes no effectful runtime calls).
	pureFns := r.findPureTopFuncs(file)
	if len(pureFns) == 0 {
		return
	}

	eachList(file, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i+1 < len(list); i++ {
			// Find the largest pure call expression evaluated unconditionally in list[i].
			cand := r.firstUncondPureCall(list[i], pureFns)
			if cand == nil {
				continue
			}
			key := types.ExprString(cand)
			refs := r.freeObjects(cand)
			if len(refs) == 0 {
				continue // pure zero-arg calls handled elsewhere; focus on calls taking vars
			}

			// Look for identical calls in subsequent statements in this block while none of
			// `refs` is mutated, addressed, or shadowed, and before any control-flow jump.
			var matches []*ast.CallExpr
			for j := i + 1; j < len(list); j++ {
				// Stop before scanning list[j] if list[i..j-1] defined/mutated any ref or jumped.
				if j == i+1 && r.stmtModifiesOrJumps(list[i], refs) {
					break
				}
				found := r.findMatchingCalls(list[j], key, refs)
				matches = append(matches, found...)
				if r.stmtModifiesOrJumps(list[j], refs) {
					break
				}
			}
			if len(matches) == 0 {
				continue
			}
			// Also find any other occurrences of the exact same call inside list[i] itself
			// (along the unconditional spine, or simply replace `cand` + `matches`).
			r.temps++
			cseName := "cse__" + strconv.Itoa(r.temps)
			defStmt := &ast.AssignStmt{
				Lhs: []ast.Expr{ident(cseName)},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{cand},
			}
			replaceSet := map[*ast.CallExpr]bool{cand: true}
			for _, m := range matches {
				replaceSet[m] = true
			}
			rw := func(e ast.Expr) ast.Expr {
				if c, ok := e.(*ast.CallExpr); ok && replaceSet[c] {
					return ident(cseName)
				}
				return e
			}
			rewriteExprs(list[i], rw)
			for j := i + 1; j < len(list); j++ {
				rewriteExprs(list[j], rw)
			}
			list = slices.Insert(list, i, ast.Stmt(defStmt))
			r.counts["cse"]++
			i++
		}
		return list
	})
}

// findPureTopFuncs returns every top-level user function in file whose result is pure
// (not IO/STM and calling no impure/random/effectful lang/rt functions).
func (r *refiner) findPureTopFuncs(file *ast.File) map[types.Object]bool {
	pure := map[types.Object]bool{}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Name.Name == "main" || fn.Name.Name == "init" {
			continue
		}
		obj := r.info.Defs[fn.Name]
		if obj == nil {
			continue
		}
		sig, ok := obj.Type().(*types.Signature)
		if !ok || sig.Results().Len() != 1 {
			continue
		}
		retT := sig.Results().At(0).Type()
		if library(retT, "IO") || library(retT, "STM") || library(retT, "Stream") {
			continue
		}
		// Reject any function that mentions goroutines, channels, or IO/STM types inside.
		impure := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if impure {
				return false
			}
			switch x := n.(type) {
			case *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt:
				impure = true
			case *ast.CallExpr:
				if t := r.info.TypeOf(x); t != nil && (library(t, "IO") || library(t, "STM")) {
					impure = true
				}
			}
			return !impure
		})
		if !impure {
			pure[obj] = true
		}
	}
	return pure
}

// firstUncondPureCall finds the outermost pure top-level call evaluated unconditionally
// during statement s (before any branch, short-circuit, or closure).
func (r *refiner) firstUncondPureCall(s ast.Stmt, pureFns map[types.Object]bool) *ast.CallExpr {
	var root ast.Expr
	switch x := s.(type) {
	case *ast.AssignStmt:
		if len(x.Rhs) == 1 {
			root = x.Rhs[0]
		}
	case *ast.DeclStmt:
		if gen, ok := x.Decl.(*ast.GenDecl); ok && gen.Tok == token.VAR && len(gen.Specs) == 1 {
			if vs, ok := gen.Specs[0].(*ast.ValueSpec); ok && len(vs.Values) == 1 {
				root = vs.Values[0]
			}
		}
	}
	if root == nil {
		return nil
	}
	return r.uncondPureCallInExpr(root, pureFns)
}

func (r *refiner) uncondPureCallInExpr(e ast.Expr, pureFns map[types.Object]bool) *ast.CallExpr {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.CallExpr:
		if r.isPureCallTree(x, pureFns) {
			return x
		}
		// Check receiver of a method call like `cut(cut(m, from), to).KeysBetween(...)`
		if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
			if c := r.uncondPureCallInExpr(sel.X, pureFns); c != nil {
				return c
			}
		}
		for _, a := range x.Args {
			if c := r.uncondPureCallInExpr(a, pureFns); c != nil {
				return c
			}
		}
	case *ast.SelectorExpr:
		return r.uncondPureCallInExpr(x.X, pureFns)
	}
	return nil
}

// isPureCallTree reports a call to a pure top-level function whose arguments are pure
// (idents, literals, field selectors, non-trapping ops, or nested pure calls) and that
// involves at least one collection/record value (where CSE avoids real work & ownership loss).
func (r *refiner) isPureCallTree(c *ast.CallExpr, pureFns map[types.Object]bool) bool {
	callee := r.object(c.Fun)
	if callee == nil || !pureFns[callee] {
		return false
	}
	// Require result or an argument to hold a List/Dict/record (so we don't bloat code for tiny int helpers).
	interesting := false
	if t := r.info.TypeOf(c); t != nil && holdsStorage(t, map[types.Type]bool{}) {
		interesting = true
	}
	for _, a := range c.Args {
		if !r.isPureCSEArg(a, pureFns) {
			return false
		}
		if t := r.info.TypeOf(a); t != nil && holdsStorage(t, map[types.Type]bool{}) {
			interesting = true
		}
	}
	return interesting
}

func (r *refiner) isPureCSEArg(e ast.Expr, pureFns map[types.Object]bool) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.SelectorExpr:
		return r.isPureCSEArg(x.X, pureFns)
	case *ast.UnaryExpr:
		return (x.Op == token.SUB || x.Op == token.ADD || x.Op == token.NOT || x.Op == token.XOR) && r.isPureCSEArg(x.X, pureFns)
	case *ast.BinaryExpr:
		return x.Op != token.QUO && x.Op != token.REM && r.isPureCSEArg(x.X, pureFns) && r.isPureCSEArg(x.Y, pureFns)
	case *ast.CallExpr:
		if callee := r.object(x.Fun); callee != nil && pureFns[callee] {
			for _, a := range x.Args {
				if !r.isPureCSEArg(a, pureFns) {
					return false
				}
			}
			return true
		}
		if tv, ok := r.info.Types[ast.Unparen(x.Fun)]; ok && tv.IsType() && len(x.Args) == 1 {
			return r.isPureCSEArg(x.Args[0], pureFns)
		}
	}
	return false
}

func (r *refiner) freeObjects(e ast.Expr) map[types.Object]bool {
	objs := map[types.Object]bool{}
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if o := r.info.Uses[id]; o != nil {
				if v, isVar := o.(*types.Var); isVar && !v.IsField() {
					objs[v] = true
				}
			}
		}
		return true
	})
	return objs
}

func (r *refiner) sameObjects(e ast.Expr, want map[types.Object]bool) bool {
	got := r.freeObjects(e)
	if len(got) != len(want) {
		return false
	}
	for o := range want {
		if !got[o] {
			return false
		}
	}
	return true
}

func (r *refiner) findMatchingCalls(s ast.Stmt, key string, refs map[types.Object]bool) []*ast.CallExpr {
	var out []*ast.CallExpr
	ast.Inspect(s, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if types.ExprString(c) == key && r.sameObjects(c, refs) {
				out = append(out, c)
				return false
			}
		}
		return true
	})
	return out
}

func (r *refiner) stmtModifiesOrJumps(s ast.Stmt, refs map[types.Object]bool) bool {
	bad := false
	ast.Inspect(s, func(n ast.Node) bool {
		if bad {
			return false
		}
		switch x := n.(type) {
		case *ast.ReturnStmt, *ast.BranchStmt:
			bad = true
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if o := r.object(l); o != nil && refs[o] {
					bad = true
				}
				if id, ok := l.(*ast.Ident); ok {
					for ref := range refs {
						if ref.Name() == id.Name {
							bad = true
						}
					}
				}
			}
		case *ast.IncDecStmt:
			if o := r.object(x.X); o != nil && refs[o] {
				bad = true
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := r.object(x.X); o != nil && refs[o] {
					bad = true
				}
			}
		}
		return !bad
	})
	return bad
}

// ---- 2. sinkDefs: sink single-branch pure definitions into their sole if/else branch ----

// sinkDefs moves a pure, non-trapping definition `v := expr` (or `var v T = expr`) immediately
// preceding `if cond { then } else { else }` into the single branch that reads `v`, eliminating
// wasted allocations on the other branch and freeing captured fields for `inPlace`.
func (r *refiner) sinkDefs(file *ast.File) {
	eachList(file, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i+1 < len(list); i++ {
			vObj, rhs, ok := r.matchSinkableDef(list[i])
			if !ok {
				continue
			}
			// Find an immediately following `if`, skipping Stage-1 `_ = x` discards and
			// Stage-1 conditional temp declarations (`var t2 Node`).
			ifIdx := i + 1
			var dropDiscards []int
			for ifIdx < len(list) {
				if a, ok := list[ifIdx].(*ast.AssignStmt); ok && len(a.Lhs) == 1 && len(a.Rhs) == 1 && blank(a.Lhs[0]) {
					if r.object(a.Rhs[0]) == vObj {
						dropDiscards = append(dropDiscards, ifIdx)
					}
					ifIdx++
					continue
				}
				if isZeroVarDecl(list[ifIdx]) {
					ifIdx++
					continue
				}
				break
			}
			if ifIdx >= len(list) {
				continue
			}
			ifStmt, ok := list[ifIdx].(*ast.IfStmt)
			if !ok || ifStmt.Init != nil || ifStmt.Else == nil {
				continue
			}
			elseBlock, ok := ifStmt.Else.(*ast.BlockStmt)
			if !ok {
				continue
			}
			// v must NOT be used in cond or anywhere after ifStmt (excluding `_ = v`).
			if r.uses(ifStmt.Cond, vObj) {
				continue
			}
			usedAfter := false
			for _, later := range list[ifIdx+1:] {
				if r.uses(later, vObj) {
					usedAfter = true
					break
				}
			}
			if usedAfter {
				continue
			}
			inThen := r.uses(ifStmt.Body, vObj)
			inElse := r.uses(elseBlock, vObj)
			if inThen == inElse {
				continue // used in both branches or neither
			}
			// Verify `rhs` is pure & non-trapping (cannot trap before `ifStmt.Cond` runs)
			// and none of its free variables are mutated by `ifStmt.Cond` or shadowed.
			if !r.isNonTrappingPureExpr(rhs) {
				continue
			}
			refs := r.freeObjects(rhs)
			if r.exprMutatesAny(ifStmt.Cond, refs) {
				continue
			}
			target := ifStmt.Body
			if inElse {
				target = elseBlock
			}
			// Check no free variable of rhs is shadowed inside target before vObj is used.
			if r.shadowsAny(target, refs) {
				continue
			}
			defStmt := list[i]
			target.List = slices.Insert(target.List, 0, defStmt)
			// Delete `_ = v` discards (from highest index down) and then list[i].
			for di := len(dropDiscards) - 1; di >= 0; di-- {
				list = slices.Delete(list, dropDiscards[di], dropDiscards[di]+1)
			}
			list = slices.Delete(list, i, i+1)
			r.counts["sunk-defs"]++
			i--
		}
		return list
	})
}

func (r *refiner) matchSinkableDef(s ast.Stmt) (types.Object, ast.Expr, bool) {
	switch x := s.(type) {
	case *ast.AssignStmt:
		if x.Tok != token.DEFINE || len(x.Lhs) != 1 || len(x.Rhs) != 1 {
			return nil, nil, false
		}
		id, ok := x.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
			return nil, nil, false
		}
		obj := r.info.Defs[id]
		return obj, x.Rhs[0], obj != nil
	case *ast.DeclStmt:
		gen, ok := x.Decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
			return nil, nil, false
		}
		vs, ok := gen.Specs[0].(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 || vs.Names[0].Name == "_" {
			return nil, nil, false
		}
		obj := r.info.Defs[vs.Names[0]]
		return obj, vs.Values[0], obj != nil
	}
	return nil, nil, false
}

func isZeroVarDecl(s ast.Stmt) bool {
	decl, ok := s.(*ast.DeclStmt)
	if !ok {
		return false
	}
	gen, ok := decl.Decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return false
	}
	vs, ok := gen.Specs[0].(*ast.ValueSpec)
	return ok && len(vs.Names) == 1 && len(vs.Values) == 0
}

// isNonTrappingPureExpr reports an expression guaranteed to be pure and never trap
// (so sinking it past `if cond` cannot alter trap semantics).
func (r *refiner) isNonTrappingPureExpr(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.UnaryExpr:
		return (x.Op == token.SUB || x.Op == token.ADD || x.Op == token.NOT || x.Op == token.XOR) && r.isNonTrappingPureExpr(x.X)
	case *ast.BinaryExpr:
		return x.Op != token.QUO && x.Op != token.REM && r.isNonTrappingPureExpr(x.X) && r.isNonTrappingPureExpr(x.Y)
	case *ast.SelectorExpr:
		return r.isNonTrappingPureExpr(x.X)
	case *ast.CompositeLit:
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				if !r.isNonTrappingPureExpr(kv.Value) {
					return false
				}
			} else if !r.isNonTrappingPureExpr(el) {
				return false
			}
		}
		return true
	case *ast.CallExpr:
		if tv, ok := r.info.Types[ast.Unparen(x.Fun)]; ok && tv.IsType() && len(x.Args) == 1 {
			return r.isNonTrappingPureExpr(x.Args[0])
		}
		fun := ast.Unparen(x.Fun)
		if idx, ok := fun.(*ast.IndexExpr); ok {
			fun = ast.Unparen(idx.X)
		}
		if sel, ok := fun.(*ast.SelectorExpr); ok {
			if pkg, ok := r.object(sel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
				switch sel.Sel.Name {
				case "ListOf", "Slice", "Length", "NewDict", "Some", "None", "Utf8":
					for _, a := range x.Args {
						if !r.isNonTrappingPureExpr(a) {
							return false
						}
					}
					return true
				}
			}
			// Non-trapping read-only methods on Bytes/List/Dict
			switch sel.Sel.Name {
			case "Len", "Size", "Length", "Slice", "Get", "GetOr", "ByteAt":
				if !r.isNonTrappingPureExpr(sel.X) {
					return false
				}
				for _, a := range x.Args {
					if !r.isNonTrappingPureExpr(a) {
						return false
					}
				}
				return true
			}
		}
	}
	return false
}

func (r *refiner) exprMutatesAny(e ast.Expr, refs map[types.Object]bool) bool {
	bad := false
	ast.Inspect(e, func(n ast.Node) bool {
		if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.AND {
			if o := r.object(u.X); o != nil && refs[o] {
				bad = true
				return false
			}
		}
		return !bad
	})
	return bad
}

func (r *refiner) shadowsAny(block *ast.BlockStmt, refs map[types.Object]bool) bool {
	names := map[string]bool{}
	for o := range refs {
		names[o.Name()] = true
	}
	found := false
	ast.Inspect(block, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && names[id.Name] && r.info.Defs[id] != nil {
			found = true
			return false
		}
		return !found
	})
	return found
}

// ---- 3. simplifyConds: eliminate redundant inner branches proven true by an enclosing `if` ----

// simplifyConds collapses redundant conditional branches inside an outer `if cond { ... }`
// (such as Stage 1 emitting `if b__ < blockCount__ { if b__ < blockCount__ { ... } else { ctr__ } }`
// in `crypto_aes.ctrBlocksLoop` or `smaller := (i__ < high) && ...` in `quicksort.partition`).
// Eliminating dead `else` branches before `inPlace` stops dead reads from poisoning ownership.
func (r *refiner) simplifyConds(file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		r.simplifyCondList(fn.Body.List, map[string]map[types.Object]bool{})
	}
}

func (r *refiner) isPureSimpleCond(e ast.Expr) bool {
	e = ast.Unparen(e)
	if id, ok := e.(*ast.Ident); ok {
		return r.isPureSimpleArg(id)
	}
	bin, ok := e.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch bin.Op {
	case token.LSS, token.LEQ, token.GTR, token.GEQ, token.EQL, token.NEQ:
		return r.isPureSimpleArg(bin.X) && r.isPureSimpleArg(bin.Y)
	}
	return false
}

func (r *refiner) simplifyCondList(list []ast.Stmt, known map[string]map[types.Object]bool) []ast.Stmt {
	for i := 0; i < len(list); i++ {
		switch s := list[i].(type) {
		case *ast.IfStmt:
			if s.Init != nil {
				r.killKnownInStmt(s.Init, known)
			}
			// Simplify `(C) && rest` -> `rest` when C is already proven true!
			if bin, ok := ast.Unparen(s.Cond).(*ast.BinaryExpr); ok && bin.Op == token.LAND {
				if r.isPureSimpleCond(bin.X) {
					if refs, has := known[types.ExprString(ast.Unparen(bin.X))]; has && r.sameObjects(bin.X, refs) {
						s.Cond = bin.Y
						r.counts["simplified-conds"]++
					}
				}
			}
			// If `s.Cond` is already proven true, replace `if s.Cond { Body } else { Else }` with `Body`!
			if s.Init == nil && r.isPureSimpleCond(s.Cond) {
				if refs, has := known[types.ExprString(ast.Unparen(s.Cond))]; has && r.sameObjects(s.Cond, refs) {
					inner := r.simplifyCondList(s.Body.List, cloneKnown(known))
					// Replace `s` with a BlockStmt containing `inner` (or splice directly when no top-level decl conflicts).
					if len(inner) == 1 && !declaresVar(inner[0]) {
						list[i] = inner[0]
					} else {
						list[i] = &ast.BlockStmt{List: inner}
					}
					r.counts["simplified-conds"]++
					r.killKnownInStmt(list[i], known)
					continue
				}
			}
			// Otherwise recurse into Body (with `s.Cond` added if pure) and Else.
			thenKnown := cloneKnown(known)
			if r.isPureSimpleCond(s.Cond) {
				if refs := r.freeObjects(s.Cond); len(refs) > 0 {
					thenKnown[types.ExprString(ast.Unparen(s.Cond))] = refs
				}
			}
			s.Body.List = r.simplifyCondList(s.Body.List, thenKnown)
			if s.Else != nil {
				if eb, ok := s.Else.(*ast.BlockStmt); ok {
					eb.List = r.simplifyCondList(eb.List, cloneKnown(known))
				} else if eif, ok := s.Else.(*ast.IfStmt); ok {
					res := r.simplifyCondList([]ast.Stmt{eif}, cloneKnown(known))
					if len(res) == 1 {
						s.Else = res[0]
					}
				}
			}
			r.killKnownInStmt(s, known)

		case *ast.AssignStmt:
			// Simplify `x := (C) && rest` -> `x := rest` when C is proven true!
			for idx := range s.Rhs {
				if bin, ok := ast.Unparen(s.Rhs[idx]).(*ast.BinaryExpr); ok && bin.Op == token.LAND {
					if r.isPureSimpleCond(bin.X) {
						if refs, has := known[types.ExprString(ast.Unparen(bin.X))]; has && r.sameObjects(bin.X, refs) {
							s.Rhs[idx] = bin.Y
							r.counts["simplified-conds"]++
						}
					}
				}
			}
			r.killKnownInStmt(s, known)

		case *ast.BlockStmt:
			s.List = r.simplifyCondList(s.List, known)
		case *ast.LabeledStmt:
			res := r.simplifyCondList([]ast.Stmt{s.Stmt}, known)
			if len(res) == 1 {
				s.Stmt = res[0]
			}
		case *ast.ForStmt:
			// Inside a loop, kill any known condition referencing loop-mutated vars before entering body.
			r.killKnownInStmt(s.Body, known)
			if s.Post != nil {
				r.killKnownInStmt(s.Post, known)
			}
			loopKnown := cloneKnown(known)
			if s.Cond != nil && r.isPureSimpleCond(s.Cond) {
				if refs := r.freeObjects(s.Cond); len(refs) > 0 {
					loopKnown[types.ExprString(ast.Unparen(s.Cond))] = refs
				}
			}
			s.Body.List = r.simplifyCondList(s.Body.List, loopKnown)
		case *ast.RangeStmt:
			r.killKnownInStmt(s.Body, known)
			s.Body.List = r.simplifyCondList(s.Body.List, cloneKnown(known))
		case *ast.SwitchStmt:
			for _, c := range s.Body.List {
				cc := c.(*ast.CaseClause)
				cc.Body = r.simplifyCondList(cc.Body, cloneKnown(known))
			}
			r.killKnownInStmt(s.Body, known)
		case *ast.TypeSwitchStmt:
			for _, c := range s.Body.List {
				cc := c.(*ast.CaseClause)
				cc.Body = r.simplifyCondList(cc.Body, cloneKnown(known))
			}
			r.killKnownInStmt(s.Body, known)
		default:
			r.killKnownInStmt(s, known)
		}
	}
	return list
}

func cloneKnown(m map[string]map[types.Object]bool) map[string]map[types.Object]bool {
	out := make(map[string]map[types.Object]bool, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func declaresVar(s ast.Stmt) bool {
	if _, ok := s.(*ast.DeclStmt); ok {
		return true
	}
	if a, ok := s.(*ast.AssignStmt); ok && a.Tok == token.DEFINE {
		return true
	}
	return false
}

func (r *refiner) killKnownInStmt(s ast.Stmt, known map[string]map[types.Object]bool) {
	if len(known) == 0 || s == nil {
		return
	}
	ast.Inspect(s, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				o := r.object(l)
				id, isId := l.(*ast.Ident)
				for k, refs := range known {
					if o != nil && refs[o] {
						delete(known, k)
						continue
					}
					if isId {
						for ref := range refs {
							if ref.Name() == id.Name {
								delete(known, k)
								break
							}
						}
					}
				}
			}
		case *ast.IncDecStmt:
			if o := r.object(x.X); o != nil {
				for k, refs := range known {
					if refs[o] {
						delete(known, k)
					}
				}
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := r.object(x.X); o != nil {
					for k, refs := range known {
						if refs[o] {
							delete(known, k)
						}
					}
				}
			}
		}
		return true
	})
}

// ---- 4. freshSeedGlobals: inline small read-only seed globals (`rt.Filled(N, zero)` & empty-list records) ----
//
// Programs like `sha512`, `blake2s`, and `protobuf_varint` declare immutable package-level
// constant seeds (`const zeroBlock16 = filled(16, 0)`, `const emptyMsg = { ..., samples: [], deltas: [] }`)
// and pass them to builder/decoder loops. Because a package-level global is always shared
// across calls, `inPlace` cannot prove the parameter unique, forcing persistent copies inside
// the callee (`sha512`: 214 MB in `compressLoop`; `protobuf_varint`: 31 MB in `decodePacked*`).
//
// Replacing `g` with a fresh cloned seed expression at call sites that pass `g` to a mutating
// parameter preserves exact immutable semantics while giving `inPlace` a fresh allocation
// (and enabling `stackFilled` to stack-allocate `new([N]T)[:]`).
func (r *refiner) freshSeedGlobals(file *ast.File) {
	// 1. Collect all package-level variables and their single initialization expressions.
	pkgGlobals := map[types.Object]bool{}
	initExprs := map[types.Object]ast.Expr{}
	assignCount := map[types.Object]int{}
	disqualified := map[types.Object]bool{}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, nm := range vs.Names {
				obj := r.info.Defs[nm]
				if obj == nil {
					continue
				}
				pkgGlobals[obj] = true
				if i < len(vs.Values) {
					initExprs[obj] = vs.Values[i]
					assignCount[obj] = 1
				}
			}
		}
	}
	if len(pkgGlobals) == 0 {
		return
	}
	if setup := findMainSetup(file); setup != nil {
		for _, s := range setup.List {
			a, ok := s.(*ast.AssignStmt)
			if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			if obj := r.object(a.Lhs[0]); obj != nil && pkgGlobals[obj] {
				initExprs[obj] = a.Rhs[0]
			}
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if obj := r.object(l); obj != nil && pkgGlobals[obj] {
					assignCount[obj]++
				}
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if obj := r.object(x.X); obj != nil && pkgGlobals[obj] {
					disqualified[obj] = true
				}
			}
		}
		return true
	})

	// 2. Fixed-point classify read-only seed globals:
	//    - `rt.Filled(constN, constVal)` (0 < constN <= 256)
	//    - empty `rt.ListOf[T]()` or `rt.NewDict[K, V](ord)`
	//    - `main`-package struct composite literals whose fields are pure constants,
	//      seed expressions, read-only container-free globals (e.g. `emptyHeader`), or
	//      other classified seed globals (e.g. `emptyMetrics` inside `emptyMsg`).
	seedExprs := map[types.Object]ast.Expr{}
	isReadOnlyGlobal := func(obj types.Object) bool {
		return obj != nil && pkgGlobals[obj] && assignCount[obj] == 1 && !disqualified[obj]
	}
	var isSeedExpr func(e ast.Expr) bool
	isSeedExpr = func(e ast.Expr) bool {
		e = ast.Unparen(e)
		if r.isSmallConstFilled(e) || isEmptyListOfCall(r, e) || r.isEmptyNewDictCall(e) {
			return true
		}
		if comp, ok := e.(*ast.CompositeLit); ok && len(comp.Elts) <= 24 {
			if t := r.info.TypeOf(comp); t != nil && record(t) != nil && !isResultOrOption(t) {
				hasContainer := false
				for _, el := range comp.Elts {
					val := el
					if kv, isKV := el.(*ast.KeyValueExpr); isKV {
						val = kv.Value
					}
					vt := r.info.TypeOf(val)
					if vt == nil {
						return false
					}
					if typeHasContainer(vt) {
						hasContainer = true
						if obj := r.object(val); obj != nil && seedExprs[obj] != nil {
							continue
						}
						if !isSeedExpr(val) {
							return false
						}
					} else {
						if r.isPureConstValue(val) {
							continue
						}
						if obj := r.object(val); isReadOnlyGlobal(obj) && !typeHasContainer(obj.Type()) {
							continue
						}
						return false
					}
				}
				return hasContainer
			}
		}
		return false
	}
	for changed := true; changed; {
		changed = false
		for obj, expr := range initExprs {
			if seedExprs[obj] != nil || !isReadOnlyGlobal(obj) {
				continue
			}
			if typeHasContainer(obj.Type()) && isSeedExpr(expr) {
				seedExprs[obj] = expr
				changed = true
			}
		}
	}
	if len(seedExprs) == 0 {
		return
	}

	// Expand nested seed globals inside seed expressions so each substituted expression is
	// completely self-contained and fresh (`emptyMsg` -> inline `emptyMetrics`'s `ListOf()`).
	var expandSeed func(e ast.Expr) ast.Expr
	expandSeed = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		if obj := r.object(ast.Unparen(e)); obj != nil && seedExprs[obj] != nil {
			return expandSeed(seedExprs[obj])
		}
		switch x := ast.Unparen(e).(type) {
		case *ast.CompositeLit:
			elts := make([]ast.Expr, len(x.Elts))
			for i, el := range x.Elts {
				if kv, isKV := el.(*ast.KeyValueExpr); isKV {
					elts[i] = &ast.KeyValueExpr{Key: r.cloneSubst(kv.Key, nil), Value: expandSeed(kv.Value)}
				} else {
					elts[i] = expandSeed(el)
				}
			}
			return &ast.CompositeLit{Type: r.cloneSubst(x.Type, nil), Elts: elts}
		}
		return r.cloneSubst(e, nil)
	}

	// 3. Identify top-level functions and which container-bearing parameters are mutated inside them
	// (directly on `p` or `p.Field...`, or transitively passed as `p` or `p.Field...` to a mutated param).
	type paramKey struct {
		fn  types.Object
		idx int
	}
	fnParams := map[types.Object][]types.Object{}
	fnDecls := map[types.Object]*ast.FuncDecl{}
	fnParamOf := map[types.Object]map[types.Object]int{}
	mutated := map[paramKey]bool{}

	rootVarOf := func(e ast.Expr) types.Object {
		for {
			e = ast.Unparen(e)
			if sel, ok := e.(*ast.SelectorExpr); ok {
				e = sel.X
				continue
			}
			return r.object(e)
		}
	}

	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		fnObj := r.info.Defs[fn.Name]
		if fnObj == nil {
			continue
		}
		var ps []types.Object
		for _, f := range fn.Type.Params.List {
			for _, nm := range f.Names {
				ps = append(ps, r.info.Defs[nm])
			}
		}
		fnParams[fnObj] = ps
		fnDecls[fnObj] = fn
		paramOf := map[types.Object]int{}
		for i, p := range ps {
			if p != nil && typeHasContainer(p.Type()) {
				paramOf[p] = i
			}
		}
		fnParamOf[fnObj] = paramOf
		if len(paramOf) == 0 {
			continue
		}
		// Track direct aliases `q := p` or `q := p.Field` inside fn.Body.
		for aliasChanged := true; aliasChanged; {
			aliasChanged = false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
					if ro := rootVarOf(a.Rhs[0]); ro != nil {
						if idx, ok := paramOf[ro]; ok {
							if lo := r.object(a.Lhs[0]); lo != nil && paramOf[lo] == 0 {
								if _, exists := paramOf[lo]; !exists {
									paramOf[lo] = idx
									aliasChanged = true
								}
							}
						}
					}
				}
				return true
			})
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if copies[sel.Sel.Name] || shares[sel.Sel.Name] || ownedForm[sel.Sel.Name] != "" {
				if isList(r.info.TypeOf(sel.X)) {
					if ro := rootVarOf(sel.X); ro != nil {
						if idx, ok := paramOf[ro]; ok {
							mutated[paramKey{fnObj, idx}] = true
						}
					}
				}
			}
			return true
		})
	}
	// Transitive propagation: if fn passes `p` or `p.Field` to callee's mutated param j, mark (fn, i).
	for changed := true; changed; {
		changed = false
		for fnObj, fn := range fnDecls {
			paramOf := fnParamOf[fnObj]
			if len(paramOf) == 0 {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id, ok := ast.Unparen(c.Fun).(*ast.Ident)
				if !ok {
					return true
				}
				callee := r.info.Uses[id]
				if fnDecls[callee] == nil {
					return true
				}
				for j, arg := range c.Args {
					if !mutated[paramKey{callee, j}] {
						continue
					}
					if ao := rootVarOf(arg); ao != nil {
						if idx, ok := paramOf[ao]; ok && !mutated[paramKey{fnObj, idx}] {
							mutated[paramKey{fnObj, idx}] = true
							changed = true
						}
					}
				}
				return true
			})
		}
	}

	// 4. Replace read-only seed global arguments with fresh expanded seed expressions at mutating call sites.
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := ast.Unparen(c.Fun).(*ast.Ident)
			if !ok {
				return true
			}
			callee := r.info.Uses[id]
			if fnDecls[callee] == nil {
				return true
			}
			for j, arg := range c.Args {
				if !mutated[paramKey{callee, j}] {
					continue
				}
				if ao := r.object(arg); ao != nil {
					if seedExprs[ao] != nil {
						c.Args[j] = expandSeed(seedExprs[ao])
						r.counts["fresh-seeds"]++
					}
				}
			}
			return true
		})
	}
}

func typeHasContainer(t types.Type) bool {
	return typeHasContainerSeen(t, map[*types.Struct]bool{})
}

func typeHasContainerSeen(t types.Type, seen map[*types.Struct]bool) bool {
	if t == nil {
		return false
	}
	if isList(t) {
		return true
	}
	s := record(t)
	if s == nil || seen[s] {
		return false
	}
	seen[s] = true
	for f := range s.Fields() {
		if typeHasContainerSeen(f.Type(), seen) {
			return true
		}
	}
	return false
}

func (r *refiner) isEmptyNewDictCall(e ast.Expr) bool {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return false
	}
	fun := ast.Unparen(c.Fun)
	if ix, isIx := fun.(*ast.IndexListExpr); isIx {
		fun = ast.Unparen(ix.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "NewDict" && isRTPkg(r, sel.X) && r.isPureSimpleArg(c.Args[0])
}

// isSmallConstFilled reports whether e is `rt.Filled[T](constN, constVal)` with 0 < constN <= 256
// and a pure compile-time constant element value (literal, const, or constant type conversion).
func (r *refiner) isSmallConstFilled(e ast.Expr) bool {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != 2 {
		return false
	}
	fun := ast.Unparen(c.Fun)
	if ix, isIx := fun.(*ast.IndexExpr); isIx {
		fun = ast.Unparen(ix.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Filled" || !isRTPkg(r, sel.X) {
		return false
	}
	n, okN := r.evalSimpleConstInt(c.Args[0])
	if !okN || n <= 0 || n > 256 {
		return false
	}
	return r.isPureConstValue(c.Args[1])
}

func (r *refiner) evalSimpleConstInt(e ast.Expr) (int64, bool) {
	e = ast.Unparen(e)
	if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 {
		if tv, okT := r.info.Types[ast.Unparen(c.Fun)]; okT && tv.IsType() {
			e = ast.Unparen(c.Args[0])
		}
	}
	if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.INT {
		v, err := strconv.ParseInt(lit.Value, 0, 64)
		return v, err == nil
	}
	if tv, ok := r.info.Types[e]; ok && tv.Value != nil {
		if v, err := strconv.ParseInt(tv.Value.ExactString(), 0, 64); err == nil {
			return v, true
		}
	}
	return 0, false
}

func (r *refiner) isPureConstValue(e ast.Expr) bool {
	e = ast.Unparen(e)
	if tv, ok := r.info.Types[e]; ok && tv.Value != nil {
		return true
	}
	switch x := e.(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		if x.Name == "true" || x.Name == "false" {
			return true
		}
		_, isConst := r.info.Uses[x].(*types.Const)
		return isConst
	case *ast.UnaryExpr:
		return (x.Op == token.SUB || x.Op == token.XOR || x.Op == token.NOT) && r.isPureConstValue(x.X)
	case *ast.CallExpr:
		if tv, ok := r.info.Types[ast.Unparen(x.Fun)]; ok && tv.IsType() && len(x.Args) == 1 {
			return r.isPureConstValue(x.Args[0])
		}
	}
	return false
}
