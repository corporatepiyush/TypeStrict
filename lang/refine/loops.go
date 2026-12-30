// Loop-level and whole-program Stage-2 optimizations:
//  1. `constGlobals`: promotes immutable package-level integer/bool/string `var`s
//     initialized once in `main()`'s setup prefix into true Go `const` declarations.
//     This eliminates global memory loads AND feeds exact constants into `safeArith`.
//  2. `inlineLeaves`: inlines tiny single-return pure leaf functions (e.g. `ix(i, j)`,
//     `letter(n)`, `bit(i)`, `at(xs, i)`) at call sites so `safeArith` sees full
//     expressions across helper boundaries without duplicating or reordering arguments.
//  3. `directWrites`: lowers loop-carried `x = x.SetOwned(i, v)` / `x.SwapOwned(i, j)`
//     assignments into direct in-place slice writes so `x` stops being reassigned every
//     turn, letting Go's SSA backend keep `x.Items` in CPU registers across the loop.
//  4. `elideChecks`: proves when a whole program never invokes any cancellable `lang/rt`
//     entrypoint (`Scoped`, `Both`, `Parallel`, `Timeout_`, `Together`, `Listening`,
//     `WithListener`, `Serve`, `WithServer`, `Scope.Fork`), so `ctx__.stop` is always
//     `nil` and every `rt.Check(ctx__)` loop poll is a guaranteed no-op that can be removed.
package refine

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strconv"
)

// ---- 0. inlineLocalClosures: inline non-escaping single-return local helper lambdas ----

// inlineLocalClosures eliminates tiny local closure helpers emitted inside loops such as
// `var at func(rt.Int) rt.Int; at = func(k rt.Int) rt.Int { return value(ctx__, text.At(i.Add(k)).OrElse(0)) }`
// (e.g. `base64.decode`), which would otherwise allocate/invoke a closure on every loop turn
// and hide `Bytes.At(...).OrElse(...)` from `fastReads` and `safeArith`.
func (r *refiner) inlineLocalClosures(file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		eachListIn(fn.Body, func(list []ast.Stmt) []ast.Stmt {
			// Work on a cloned slice header/backing array so deleting statements never zeroes
			// tail slots of the live AST's b.List while subsequent iterations call walk(fn.Body).
			list = slices.Clone(list)
			for i := 0; i < len(list); i++ {
				var fnObj types.Object
				var lit *ast.FuncLit
				dropCount := 0
				// Match Pattern A: `var f func(...) R; f = func(...) R { return expr }`
				if i+1 < len(list) {
					if obj := matchZeroFuncVarDecl(r, list[i]); obj != nil {
						if a, ok := list[i+1].(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 && r.object(a.Lhs[0]) == obj {
							if fl, ok := ast.Unparen(a.Rhs[0]).(*ast.FuncLit); ok {
								fnObj, lit, dropCount = obj, fl, 2
							}
						}
					}
				}
				// Match Pattern B: `f := func(...) R { return expr }`
				if lit == nil {
					if a, ok := list[i].(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
						if fl, ok := ast.Unparen(a.Rhs[0]).(*ast.FuncLit); ok {
							if obj := r.object(a.Lhs[0]); obj != nil {
								fnObj, lit, dropCount = obj, fl, 1
							}
						}
					}
				}
				if fnObj == nil || lit == nil || lit.Body == nil || len(lit.Body.List) != 1 {
					continue
				}
				ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
				if !ok || len(ret.Results) != 1 {
					continue
				}
				var params []types.Object
				if lit.Type.Params != nil {
					for _, field := range lit.Type.Params.List {
						for _, nm := range field.Names {
							params = append(params, r.info.Defs[nm])
						}
					}
				}
				sig, ok := fnObj.Type().(*types.Signature)
				if !ok || sig.Results().Len() != 1 {
					continue
				}
				et := r.info.TypeOf(ret.Results[0])
				if et == nil || !types.Identical(et, sig.Results().At(0).Type()) {
					continue
				}
				if !r.isInlineableLocalClosureBody(fnObj, params, ret.Results[0]) {
					continue
				}
				captured := map[types.Object]bool{}
				ast.Inspect(ret.Results[0], func(n ast.Node) bool {
					if id, isId := n.(*ast.Ident); isId {
						if obj := r.info.Uses[id]; obj != nil {
							if v, isVar := obj.(*types.Var); isVar && !v.IsField() && (v.Pos() < lit.Pos() || v.Pos() > lit.End()) {
								captured[v] = true
							}
						}
					}
					return true
				})
				callSites := map[*ast.CallExpr]bool{}
				discardStmts := map[ast.Stmt]bool{}
				safe := true
				restStart := i + dropCount
				restPos := token.NoPos
				restEnd := token.NoPos
				if restStart < len(list) {
					restPos = list[restStart].Pos()
					restEnd = list[len(list)-1].End()
				}
				walk(fn.Body, func(n ast.Node, parents []ast.Node) {
					if !safe {
						return
					}
					id, isId := n.(*ast.Ident)
					if !isId || r.info.Uses[id] != fnObj {
						return
					}
					if dropCount == 2 && len(parents) > 0 && parents[len(parents)-1] == list[i+1] {
						return
					}
					// Ignore Stage-1 `_ = f` discard statements.
					if len(parents) > 0 {
						if a, isA := parents[len(parents)-1].(*ast.AssignStmt); isA && len(a.Lhs) == 1 && len(a.Rhs) == 1 && blank(a.Lhs[0]) && a.Rhs[0] == id {
							discardStmts[a] = true
							return
						}
					}
					if restPos == token.NoPos || id.Pos() < restPos || id.End() > restEnd {
						safe = false
						return
					}
					if len(parents) == 0 {
						safe = false
						return
					}
					c, isC := parents[len(parents)-1].(*ast.CallExpr)
					if !isC || ast.Unparen(c.Fun) != id || len(c.Args) != len(params) {
						safe = false
						return
					}
					if inside[*ast.FuncLit](parents) {
						safe = false
						return
					}
					for ai, a := range c.Args {
						if !r.isPureSimpleArg(a) {
							safe = false
							return
						}
						at := r.info.TypeOf(a)
						if at == nil || !types.Identical(at, params[ai].Type()) {
							safe = false
							return
						}
					}
					callSites[c] = true
				})
				if !safe || len(callSites) == 0 {
					continue
				}
				lastCallEnd := token.NoPos
				for c := range callSites {
					if c.End() > lastCallEnd {
						lastCallEnd = c.End()
					}
				}
				for _, st := range list[restStart:] {
					if st.Pos() >= lastCallEnd {
						break
					}
					ast.Inspect(st, func(n ast.Node) bool {
						if !safe {
							return false
						}
						switch x := n.(type) {
						case *ast.AssignStmt:
							if x.Tok != token.DEFINE {
								for _, l := range x.Lhs {
									if captured[r.object(l)] && x.Pos() < lastCallEnd {
										safe = false
									}
								}
							}
						case *ast.IncDecStmt:
							if captured[r.object(x.X)] && x.Pos() < lastCallEnd {
								safe = false
							}
						}
						return safe
					})
				}
				if !safe {
					continue
				}
				var rw func(e ast.Expr) ast.Expr
				rw = func(e ast.Expr) ast.Expr {
					if e == nil {
						return nil
					}
					walkExprChildren(e, rw)
					c, isC := e.(*ast.CallExpr)
					if !isC || !callSites[c] {
						return e
					}
					subst := map[types.Object]ast.Expr{}
					for pi, p := range params {
						subst[p] = c.Args[pi]
					}
					r.counts["inlined-closures"]++
					return parens(r.cloneSubst(ret.Results[0], subst))
				}
				for j := restStart; j < len(list); j++ {
					rewriteNodeExprs(list[j], rw)
				}
				// Delete any `_ = f` discard statements alongside the closure def/assign.
				list = slices.Delete(list, i, i+dropCount)
				if len(discardStmts) > 0 {
					out := list[:0]
					for _, st := range list {
						if !discardStmts[st] {
							out = append(out, st)
						}
					}
					list = out
				}
				i--
			}
			return list
		})
	}
}

func matchZeroFuncVarDecl(r *refiner, s ast.Stmt) types.Object {
	decl, ok := s.(*ast.DeclStmt)
	if !ok {
		return nil
	}
	gen, ok := decl.Decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return nil
	}
	vs, ok := gen.Specs[0].(*ast.ValueSpec)
	if !ok || len(vs.Names) != 1 || len(vs.Values) != 0 {
		return nil
	}
	if _, isFunc := vs.Type.(*ast.FuncType); !isFunc {
		return nil
	}
	return r.info.Defs[vs.Names[0]]
}

func (r *refiner) isInlineableLocalClosureBody(fnObj types.Object, params []types.Object, expr ast.Expr) bool {
	paramSet := map[types.Object]int{}
	for _, p := range params {
		if p == nil {
			return false
		}
		paramSet[p] = 0
	}
	nodes := 0
	ok := true
	ast.Inspect(expr, func(n ast.Node) bool {
		if !ok || n == nil {
			return false
		}
		nodes++
		if nodes > 32 {
			ok = false
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			ok = false
			return false
		case *ast.Ident:
			obj := r.info.Uses[x]
			if obj == fnObj {
				ok = false
				return false
			}
			if cnt, isParam := paramSet[obj]; isParam {
				if cnt > 0 {
					ok = false
					return false
				}
				paramSet[obj] = cnt + 1
			}
		case *ast.CallExpr:
			if sel, isSel := ast.Unparen(x.Fun).(*ast.SelectorExpr); isSel {
				if copies[sel.Sel.Name] || shares[sel.Sel.Name] || ownedForm[sel.Sel.Name] != "" {
					ok = false
					return false
				}
			}
		}
		return true
	})
	return ok
}

// ---- 1. constGlobals: promote immutable single-init package vars to Go consts ----

// constGlobals converts package-level `var x T` initialized once at the start of `main()`
// with a pure constant expression into `const x T = <value>`.
func (r *refiner) constGlobals(file *ast.File) {
	// Find the setup body inside `func main() { ... rt.Run(rt.IO[rt.Unit](func(ctx__ rt.Env) ... { ... })) }`.
	setup := findMainSetup(file)
	if setup == nil {
		return
	}
	// Collect candidate package-level uninitialized vars of int/bool/string type.
	type varDeclRef struct {
		decl *ast.GenDecl
		spec *ast.ValueSpec
		obj  *types.Var
	}
	pkgScope := r.info.Defs[file.Name]
	_ = pkgScope
	candidates := map[types.Object]*varDeclRef{}
	for _, d := range file.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
			continue
		}
		vs := gen.Specs[0].(*ast.ValueSpec)
		if len(vs.Names) != 1 || len(vs.Values) != 0 {
			continue
		}
		obj, ok := r.info.Defs[vs.Names[0]].(*types.Var)
		if !ok || obj.Name() == "ctx__" {
			continue
		}
		if !isPromotableConstType(obj.Type()) {
			continue
		}
		candidates[obj] = &varDeclRef{decl: gen, spec: vs, obj: obj}
	}
	if len(candidates) == 0 {
		return
	}
	// Count writes and address-takes across the entire file: only vars written once and
	// never addressed may become Go `const`s.
	writes := map[types.Object]int{}
	addressed := map[types.Object]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if o := r.object(l); o != nil {
					writes[o]++
				}
			}
		case *ast.IncDecStmt:
			if o := r.object(x.X); o != nil {
				writes[o]++
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := r.object(x.X); o != nil {
					addressed[o] = true
				}
			}
		}
		return true
	})

	// Evaluate the contiguous prefix of top-level `v = rhs` statements inside main()'s setup.
	knownInts := map[types.Object]intVal{}
	knownBools := map[types.Object]bool{}
	knownStrings := map[types.Object]string{}
	dropStmt := map[int]bool{}

	for i, s := range setup.List {
		a, ok := s.(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			break // stop at first non-setup statement (return / call / branch)
		}
		obj := r.object(a.Lhs[0])
		ref := candidates[obj]
		if ref == nil || writes[obj] != 1 || addressed[obj] {
			continue
		}
		if spec, isInt := intSpecOf(obj.Type()); isInt {
			if val, ok := r.evalConstInt(a.Rhs[0], spec, knownInts); ok {
				ref.decl.Tok = token.CONST
				ref.spec.Values = []ast.Expr{intValExpr(val)}
				knownInts[obj] = val
				dropStmt[i] = true
				r.counts["const-globals"]++
			}
			continue
		}
		if basic, ok := obj.Type().Underlying().(*types.Basic); ok {
			if basic.Kind() == types.Bool {
				if b, ok := r.evalConstBool(a.Rhs[0], knownBools); ok {
					ref.decl.Tok = token.CONST
					ref.spec.Values = []ast.Expr{ident(strconv.FormatBool(b))}
					knownBools[obj] = b
					dropStmt[i] = true
					r.counts["const-globals"]++
				}
			} else if basic.Kind() == types.String {
				if str, ok := r.evalConstString(a.Rhs[0], knownStrings); ok {
					ref.decl.Tok = token.CONST
					ref.spec.Values = []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(str)}}
					knownStrings[obj] = str
					dropStmt[i] = true
					r.counts["const-globals"]++
				}
			}
		}
	}
	if len(dropStmt) > 0 {
		out := make([]ast.Stmt, 0, len(setup.List)-len(dropStmt))
		for i, s := range setup.List {
			if !dropStmt[i] {
				out = append(out, s)
			}
		}
		setup.List = out
	}
}

// findMainSetup returns the body block of `rt.Run(rt.IO[rt.Unit](func(ctx__ rt.Env) ... { ... }))`.
func findMainSetup(file *ast.File) *ast.BlockStmt {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != "main" || fn.Body == nil {
			continue
		}
		for _, s := range fn.Body.List {
			es, ok := s.(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, ok := es.X.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				continue
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Run" {
				continue
			}
			// rt.IO[rt.Unit](func(ctx__ rt.Env) (rt.Unit, any) { ... })
			conv, ok := call.Args[0].(*ast.CallExpr)
			if !ok || len(conv.Args) != 1 {
				continue
			}
			if lit, ok := conv.Args[0].(*ast.FuncLit); ok {
				return lit.Body
			}
		}
	}
	return nil
}

func isPromotableConstType(t types.Type) bool {
	if _, ok := intSpecOf(t); ok {
		return true
	}
	if b, ok := t.(*types.Basic); ok {
		return b.Kind() == types.Bool || b.Kind() == types.String
	}
	return false
}

// intVal holds an exact constant value of a known lang/rt integer type.
type intVal struct {
	spec intSpec
	s    int64
	u    uint64
}

func intValExpr(v intVal) ast.Expr {
	if v.spec.unsigned {
		return &ast.BasicLit{Kind: token.INT, Value: strconv.FormatUint(v.u, 10)}
	}
	if v.s < 0 {
		if v.s == -9223372036854775808 {
			// -1 << 63 avoids overflowing positive 9223372036854775808 literal parsing
			return &ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.INT, Value: "9223372036854775808"}}
		}
		return &ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(-v.s, 10)}}
	}
	return &ast.BasicLit{Kind: token.INT, Value: strconv.FormatInt(v.s, 10)}
}

func (r *refiner) evalConstBool(e ast.Expr, known map[types.Object]bool) (bool, bool) {
	e = ast.Unparen(e)
	if tv, ok := r.info.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.Bool {
		return constant.BoolVal(tv.Value), true
	}
	if o := r.object(e); o != nil {
		b, ok := known[o]
		return b, ok
	}
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.NOT {
		if b, ok := r.evalConstBool(u.X, known); ok {
			return !b, true
		}
	}
	return false, false
}

func (r *refiner) evalConstString(e ast.Expr, known map[types.Object]string) (string, bool) {
	e = ast.Unparen(e)
	if tv, ok := r.info.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value), true
	}
	if o := r.object(e); o != nil {
		s, ok := known[o]
		return s, ok
	}
	return "", false
}

// evalConstInt evaluates a pure integer constant expression (including checked Add/Sub/Mul
// and native bitwise/shift ops over literals and already-promoted constants). Any overflow
// returns (_, false) so the runtime trap in main() is preserved verbatim.
func (r *refiner) evalConstInt(e ast.Expr, want intSpec, known map[types.Object]intVal) (intVal, bool) {
	e = ast.Unparen(e)
	if tv, ok := r.info.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.Int {
		if want.unsigned {
			if u, ok := constant.Uint64Val(tv.Value); ok && u <= want.uMax {
				return intVal{spec: want, u: u}, true
			}
		} else {
			if s, ok := constant.Int64Val(tv.Value); ok && s >= want.sMin && s <= want.sMax {
				return intVal{spec: want, s: s}, true
			}
		}
		return intVal{}, false
	}
	switch x := e.(type) {
	case *ast.Ident:
		if o := r.info.Uses[x]; o != nil {
			if v, ok := known[o]; ok && v.spec.name == want.name {
				return v, true
			}
		}
	case *ast.UnaryExpr:
		v, ok := r.evalConstInt(x.X, want, known)
		if !ok {
			return intVal{}, false
		}
		switch x.Op {
		case token.SUB:
			if want.unsigned {
				return intVal{}, false
			}
			if v.s == want.sMin {
				return intVal{}, false
			}
			return intVal{spec: want, s: -v.s}, true
		case token.XOR:
			if want.unsigned {
				return intVal{spec: want, u: (^v.u) & want.uMax}, true
			}
			return intVal{spec: want, s: ^v.s}, true
		}
	case *ast.BinaryExpr:
		a, okA := r.evalConstInt(x.X, want, known)
		if !okA {
			return intVal{}, false
		}
		if x.Op == token.SHL || x.Op == token.SHR {
			sh, okS := r.evalConstInt(x.Y, intSpecs["Int"], known)
			if !okS || sh.s < 0 {
				return intVal{}, false
			}
			k := uint(min(sh.s, 64))
			if want.unsigned {
				if x.Op == token.SHL {
					return intVal{spec: want, u: (a.u << k) & want.uMax}, true
				}
				return intVal{spec: want, u: a.u >> k}, true
			}
			if x.Op == token.SHL {
				// Avoid shifting signed value if it changes sign/overflows width
				if want.name == "Int" && k < 64 {
					return intVal{spec: want, s: a.s << k}, true
				}
				return intVal{}, false
			}
			return intVal{spec: want, s: a.s >> k}, true
		}
		b, okB := r.evalConstInt(x.Y, want, known)
		if !okB {
			return intVal{}, false
		}
		switch x.Op {
		case token.AND:
			if want.unsigned {
				return intVal{spec: want, u: a.u & b.u}, true
			}
			return intVal{spec: want, s: a.s & b.s}, true
		case token.OR:
			if want.unsigned {
				return intVal{spec: want, u: a.u | b.u}, true
			}
			return intVal{spec: want, s: a.s | b.s}, true
		case token.XOR:
			if want.unsigned {
				return intVal{spec: want, u: a.u ^ b.u}, true
			}
			return intVal{spec: want, s: a.s ^ b.s}, true
		case token.QUO:
			if want.unsigned {
				if b.u == 0 {
					return intVal{}, false
				}
				return intVal{spec: want, u: a.u / b.u}, true
			}
			if b.s == 0 || (a.s == want.sMin && b.s == -1) {
				return intVal{}, false
			}
			return intVal{spec: want, s: a.s / b.s}, true
		case token.REM:
			if want.unsigned {
				if b.u == 0 {
					return intVal{}, false
				}
				return intVal{spec: want, u: a.u % b.u}, true
			}
			if b.s == 0 {
				return intVal{}, false
			}
			return intVal{spec: want, s: a.s % b.s}, true
		}
	case *ast.CallExpr:
		// Type conversion `rt.<Want>(arg)`
		if len(x.Args) == 1 && isTypeConv(r.info, x.Fun, want.name) {
			if srcSpec, okS := intSpecOf(r.info.TypeOf(x.Args[0])); okS {
				if srcVal, okV := r.evalConstInt(x.Args[0], srcSpec, known); okV {
					return castIntVal(srcVal, want)
				}
			}
		}
		sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr)
		if !ok || len(x.Args) != 1 {
			return intVal{}, false
		}
		a, okA := r.evalConstInt(sel.X, want, known)
		if !okA {
			return intVal{}, false
		}
		if sel.Sel.Name == "ShiftLeft" || sel.Sel.Name == "ShiftRight" {
			sh, okS := r.evalConstInt(x.Args[0], intSpecs["Int"], known)
			if !okS || sh.s < 0 {
				return intVal{}, false
			}
			k := uint(min(sh.s, 64))
			if want.unsigned {
				if sel.Sel.Name == "ShiftLeft" {
					return intVal{spec: want, u: (a.u << k) & want.uMax}, true
				}
				return intVal{spec: want, u: a.u >> k}, true
			}
			if sel.Sel.Name == "ShiftLeft" {
				if want.name == "Int" {
					return intVal{spec: want, s: a.s << k}, true
				}
				return intVal{}, false
			}
			return intVal{spec: want, s: a.s >> k}, true
		}
		b, okB := r.evalConstInt(x.Args[0], want, known)
		if !okB {
			return intVal{}, false
		}
		switch sel.Sel.Name {
		case "Add":
			if want.unsigned {
				if a.u > want.uMax-b.u {
					return intVal{}, false
				}
				return intVal{spec: want, u: a.u + b.u}, true
			}
			s, fits := sAddFits(a.s, b.s, want.sMin, want.sMax)
			if !fits {
				return intVal{}, false
			}
			return intVal{spec: want, s: s}, true
		case "Sub":
			if want.unsigned {
				if a.u < b.u {
					return intVal{}, false
				}
				return intVal{spec: want, u: a.u - b.u}, true
			}
			d, fits := sSubFits(a.s, b.s, want.sMin, want.sMax)
			if !fits {
				return intVal{}, false
			}
			return intVal{spec: want, s: d}, true
		case "Mul":
			if want.unsigned {
				iv, fits := mulRange(intInterval{spec: want, uLo: a.u, uHi: a.u}, intInterval{spec: want, uLo: b.u, uHi: b.u})
				if !fits {
					return intVal{}, false
				}
				return intVal{spec: want, u: iv.uLo}, true
			}
			p, fits := sMulFits(a.s, b.s, want.sMin, want.sMax)
			if !fits {
				return intVal{}, false
			}
			return intVal{spec: want, s: p}, true
		case "Div":
			if want.unsigned {
				if b.u == 0 {
					return intVal{}, false
				}
				return intVal{spec: want, u: a.u / b.u}, true
			}
			if b.s == 0 || (a.s == want.sMin && b.s == -1) {
				return intVal{}, false
			}
			return intVal{spec: want, s: a.s / b.s}, true
		}
	}
	return intVal{}, false
}

func castIntVal(src intVal, dst intSpec) (intVal, bool) {
	if !src.spec.unsigned && !dst.unsigned {
		if src.s >= dst.sMin && src.s <= dst.sMax {
			return intVal{spec: dst, s: src.s}, true
		}
	} else if src.spec.unsigned && dst.unsigned {
		if src.u <= dst.uMax {
			return intVal{spec: dst, u: src.u}, true
		}
	} else if src.spec.unsigned && !dst.unsigned {
		if src.u <= uint64(dst.sMax) {
			return intVal{spec: dst, s: int64(src.u)}, true
		}
	} else if !src.spec.unsigned && dst.unsigned {
		if src.s >= 0 && uint64(src.s) <= dst.uMax {
			return intVal{spec: dst, u: uint64(src.s)}, true
		}
	}
	return intVal{}, false
}

// ---- 2. inlineLeaves: inline tiny single-return pure leaf helpers ----

type leafInfo struct {
	fn             *ast.FuncDecl
	params         []types.Object // excluding ctx__ at index 0
	expr           ast.Expr
	isStructUpdate bool
	multiUseParams map[types.Object]bool // params read via distinct field selections (must get pure simple args)
}

// inlineLeaves expands calls to tiny pure single-return leaf functions like `ix(ctx__, i, j)`
// so Stage-2 `safeArith` can prove index arithmetic overflow-free across helper calls.
func (r *refiner) inlineLeaves(file *ast.File) {
	leaves := map[types.Object]*leafInfo{}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Body == nil {
			continue
		}
		if fn.Name.Name == "main" || fn.Name.Name == "init" || len(fn.Body.List) != 1 {
			continue
		}
		ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			continue
		}
		// Must take ctx__ as first parameter and return one concrete value.
		var params []types.Object
		for _, field := range fn.Type.Params.List {
			for _, name := range field.Names {
				params = append(params, r.info.Defs[name])
			}
		}
		if len(params) < 2 || params[0] == nil || params[0].Name() != "ctx__" {
			continue
		}
		fnObj := r.info.Defs[fn.Name]
		fnSig, ok := fnObj.Type().(*types.Signature)
		if !ok || fnSig.Results().Len() != 1 {
			continue
		}
		expr := ret.Results[0]
		// Only inline when the return expression has the exact same Go type as the
		// declared return type (avoiding widening e.g. struct variant -> union interface
		// which would change the inferred type of `held := wrap(ctx__, xs)`).
		et := r.info.TypeOf(expr)
		if et == nil || !types.Identical(et, fnSig.Results().At(0).Type()) {
			continue
		}
		isSU, multiUse := r.isPureStructUpdateLeaf(fnObj, params[0], params[1:], expr)
		if !isSU && !r.isInlineableLeaf(fnObj, params[0], params[1:], expr) {
			continue
		}
		leaves[fnObj] = &leafInfo{fn: fn, params: params[1:], expr: expr, isStructUpdate: isSU, multiUseParams: multiUse}
	}
	if len(leaves) == 0 {
		return
	}
	// Replace matching calls inside every function body (skipping self-recursion or
	// direct mutual-recursion cycles; one pass per call site, capped by node budget).
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		curFnObj := r.info.Defs[fn.Name]
		var rewrite func(e ast.Expr) ast.Expr
		rewrite = func(e ast.Expr) ast.Expr {
			if e == nil {
				return nil
			}
			walkExprChildren(e, rewrite)
			call, ok := e.(*ast.CallExpr)
			if !ok {
				return e
			}
			id, ok := ast.Unparen(call.Fun).(*ast.Ident)
			if !ok {
				return e
			}
			lf := leaves[r.info.Uses[id]]
			if lf == nil || lf.fn == fn || len(call.Args) != len(lf.params)+1 {
				return e
			}
			if curFnObj != nil && r.uses(lf.expr, curFnObj) {
				return e
			}
			// Preserve evaluation/trap order and exact Go types:
			//  - Regular leaves require every arg to be pure & simple (`isPureSimpleArg`).
			//  - Pure struct-update leaves (`State{F1: v, F2: st.F2, ...}`) allow at most one
			//    non-simple argument (e.g. `st.Values.Set(...)`) for a single-use parameter,
			//    while every multi-use struct parameter (`st`) MUST remain pure & simple so
			//    field selections `st.F2, st.F3, ...` never trap or duplicate evaluation.
			args := call.Args[1:]
			nonSimple := 0
			for i, a := range args {
				at := r.info.TypeOf(a)
				if at == nil || !types.Identical(at, lf.params[i].Type()) {
					return e
				}
				if !r.isPureSimpleArg(a) {
					if !lf.isStructUpdate || lf.multiUseParams[lf.params[i]] {
						return e
					}
					nonSimple++
					if nonSimple > 1 {
						return e
					}
				}
			}
			subst := map[types.Object]ast.Expr{}
			for i, p := range lf.params {
				subst[p] = args[i]
			}
			r.counts["inlined-leaves"]++
			return parens(r.cloneSubst(lf.expr, subst))
		}
		rewriteNodeExprs(fn.Body, rewrite)
	}
}

// isInlineableLeaf checks that expr is small, pure, non-recursive, does not reference ctx__,
// and uses each parameter at most 4 times (call sites verify `isPureSimpleArg` so reading
// a scalar/identifier/field up to 4 times is pure, trap-free, and enables inlining helpers
// like `word64be` and `bswap32` directly into `fastBytes` / `rt.Builder`).
func (r *refiner) isInlineableLeaf(fnObj, ctxObj types.Object, params []types.Object, expr ast.Expr) bool {
	paramSet := map[types.Object]int{}
	for _, p := range params {
		if p == nil {
			return false
		}
		paramSet[p] = 0
	}
	nodes := 0
	ok := true
	ast.Inspect(expr, func(n ast.Node) bool {
		if !ok || n == nil {
			return false
		}
		if _, isParen := n.(*ast.ParenExpr); !isParen {
			nodes++
			if nodes > 36 {
				ok = false
				return false
			}
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			ok = false
			return false
		case *ast.Ident:
			obj := r.info.Uses[x]
			if obj == fnObj || obj == ctxObj {
				ok = false
				return false
			}
			if cnt, isParam := paramSet[obj]; isParam {
				if cnt >= 4 {
					ok = false // cap duplication to prevent expression blowup
					return false
				}
				paramSet[obj] = cnt + 1
			}
		case *ast.CallExpr:
			if sel, isSel := ast.Unparen(x.Fun).(*ast.SelectorExpr); isSel {
				// Never inline functions that mutate lists/dicts (pure Bytes.Concat is fine).
				if isList(r.info.TypeOf(sel.X)) && (copies[sel.Sel.Name] || shares[sel.Sel.Name] || ownedForm[sel.Sel.Name] != "") {
					ok = false
					return false
				}
			}
		}
		return true
	})
	return ok
}

// isPureStructUpdateLeaf recognizes `return Record{F1: p1, F2: st.F2, F3: st.F3, ...}`
// where every field value is a pure simple expression (parameter used once, distinct field
// selection `st.Fk` used at most once, or literal/scalar conversion), with no whole+field
// mixing on the same parameter so zero aliasing or duplicate evaluation is introduced.
// Returns (true, multiUseParams) where multiUseParams lists every parameter accessed via
// field selection (and any parameter used more than once).
func (r *refiner) isPureStructUpdateLeaf(fnObj, ctxObj types.Object, params []types.Object, expr ast.Expr) (bool, map[types.Object]bool) {
	comp, ok := ast.Unparen(expr).(*ast.CompositeLit)
	if !ok || len(comp.Elts) == 0 || len(comp.Elts) > 24 {
		return false, nil
	}
	t := r.info.TypeOf(comp)
	if t == nil {
		return false, nil
	}
	if _, isStruct := t.Underlying().(*types.Struct); !isStruct {
		return false, nil
	}
	paramSet := map[types.Object]bool{}
	for _, p := range params {
		if p == nil {
			return false, nil
		}
		paramSet[p] = true
	}
	wholeUsed := map[types.Object]int{}
	fieldUsed := map[types.Object]map[string]int{}
	for _, el := range comp.Elts {
		kv, isKV := el.(*ast.KeyValueExpr)
		if !isKV {
			return false, nil
		}
		val := ast.Unparen(kv.Value)
		switch v := val.(type) {
		case *ast.Ident:
			obj := r.info.Uses[v]
			if obj == fnObj || obj == ctxObj {
				return false, nil
			}
			if paramSet[obj] {
				wholeUsed[obj]++
				if wholeUsed[obj] > 1 || len(fieldUsed[obj]) > 0 {
					return false, nil
				}
			} else if _, isConst := obj.(*types.Const); !isConst && v.Name != "true" && v.Name != "false" {
				return false, nil
			}
		case *ast.SelectorExpr:
			base, isId := ast.Unparen(v.X).(*ast.Ident)
			if !isId {
				return false, nil
			}
			obj := r.info.Uses[base]
			if !paramSet[obj] || wholeUsed[obj] > 0 {
				return false, nil
			}
			if fieldUsed[obj] == nil {
				fieldUsed[obj] = map[string]int{}
			}
			fieldUsed[obj][v.Sel.Name]++
			if fieldUsed[obj][v.Sel.Name] > 1 {
				return false, nil
			}
		case *ast.BasicLit:
		case *ast.CallExpr:
			// Allow scalar constant conversions like `rt.Int(0)` / `float64(0)`.
			if tv, isT := r.info.Types[ast.Unparen(v.Fun)]; !isT || !tv.IsType() || len(v.Args) != 1 || !r.isPureSimpleArg(v.Args[0]) {
				return false, nil
			}
			if id, isId := ast.Unparen(v.Args[0]).(*ast.Ident); isId && paramSet[r.info.Uses[id]] {
				return false, nil
			}
		default:
			return false, nil
		}
	}
	if len(fieldUsed) == 0 {
		return false, nil
	}
	multi := map[types.Object]bool{}
	for p := range fieldUsed {
		multi[p] = true
	}
	return true, multi
}

// isPureSimpleArg reports an expression that cannot trap or mutate (identifier, literal,
// constant conversion, or field selection on one).
func (r *refiner) isPureSimpleArg(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.UnaryExpr:
		return (x.Op == token.SUB || x.Op == token.XOR || x.Op == token.NOT) && r.isPureSimpleArg(x.X)
	case *ast.SelectorExpr:
		return r.isPureSimpleArg(x.X)
	case *ast.CallExpr:
		if tv, ok := r.info.Types[ast.Unparen(x.Fun)]; ok && tv.IsType() && len(x.Args) == 1 {
			return r.isPureSimpleArg(x.Args[0])
		}
	}
	return false
}

// cloneSubst deep-copies an expression AST while replacing parameter identifiers with their
// corresponding call-site argument expressions.
func (r *refiner) cloneSubst(e ast.Expr, subst map[types.Object]ast.Expr) ast.Expr {
	if e == nil {
		return nil
	}
	switch x := e.(type) {
	case *ast.Ident:
		if rep, ok := subst[r.info.Uses[x]]; ok {
			return r.cloneSubst(rep, nil)
		}
		return ident(x.Name)
	case *ast.BasicLit:
		cp := *x
		cp.ValuePos = token.NoPos
		return &cp
	case *ast.ParenExpr:
		return &ast.ParenExpr{X: r.cloneSubst(x.X, subst)}
	case *ast.UnaryExpr:
		return &ast.UnaryExpr{Op: x.Op, X: r.cloneSubst(x.X, subst)}
	case *ast.BinaryExpr:
		return &ast.BinaryExpr{X: r.cloneSubst(x.X, subst), Op: x.Op, Y: r.cloneSubst(x.Y, subst)}
	case *ast.SelectorExpr:
		return &ast.SelectorExpr{X: r.cloneSubst(x.X, subst), Sel: ident(x.Sel.Name)}
	case *ast.CallExpr:
		args := make([]ast.Expr, len(x.Args))
		for i, a := range x.Args {
			args[i] = r.cloneSubst(a, subst)
		}
		return &ast.CallExpr{Fun: r.cloneSubst(x.Fun, subst), Args: args, Ellipsis: x.Ellipsis}
	case *ast.IndexExpr:
		return &ast.IndexExpr{X: r.cloneSubst(x.X, subst), Index: r.cloneSubst(x.Index, subst)}
	case *ast.CompositeLit:
		elts := make([]ast.Expr, len(x.Elts))
		for i, el := range x.Elts {
			elts[i] = r.cloneSubst(el, subst)
		}
		return &ast.CompositeLit{Type: r.cloneSubst(x.Type, nil), Elts: elts}
	case *ast.KeyValueExpr:
		return &ast.KeyValueExpr{Key: r.cloneSubst(x.Key, nil), Value: r.cloneSubst(x.Value, subst)}
	}
	return e
}

// ---- 3. flattenClosures: hoist immediate conditional closures & inline synchronous monad lambdas ----

// flattenClosures eliminates:
//  1. Immediately-invoked conditional closures (`func() T { if c1 { return a }; ...; return b }()`)
//     inside assignment RHS lanes, composite literal fields (e.g. `m1__Run[S]{Set: func()...()}`),
//     call receivers/arguments (e.g. `(func() Dict { ... })().Set(...)`, unblocking `inPlace`),
//     binary expressions, and return statements whenever preceding sub-expressions are pure.
//  2. Synchronous single-shot `Result.AndThen`, `Result.Map`, and `Option.Map(...).OrElse(...)`
//     calls with inline function literals, removing per-element closure allocations and allowing
//     `inPlace` to prove ownership across monadic chains (such as `xmldoc`'s `content`).
func (r *refiner) flattenClosures(file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		var fnRetType types.Type
		unnamedResult := false
		if fnObj := r.info.Defs[fn.Name]; fnObj != nil {
			if sig, ok := fnObj.Type().(*types.Signature); ok && sig.Results().Len() == 1 {
				fnRetType = sig.Results().At(0).Type()
				unnamedResult = fn.Type.Results != nil && len(fn.Type.Results.List) == 1 && len(fn.Type.Results.List[0].Names) == 0
			}
		}
		// OPT-C9: run up to 24 sweeps (breaking immediately when a sweep finds nothing) so
		// multi-argument calls with 4+ conditional arguments (e.g., 8-arg `vec(...)` in
		// `hkt_monad_stack` or chained IIFEs exposed by `inlineReturnMonad`) flatten completely.
		for pass := 0; pass < 24; pass++ {
			beforePass := r.counts["flattened-closures"]
			eachListIn(fn.Body, func(list []ast.Stmt) []ast.Stmt {
				// Work on a cloned slice header/backing array so deleting statements never zeroes
				// tail slots of the live AST's b.List while subsequent iterations call walk(fn.Body).
				list = slices.Clone(list)
				revisits := 0
				for i := 0; i < len(list); i++ {
					switch s := list[i].(type) {
					case *ast.ReturnStmt:
						if len(s.Results) != 1 {
							continue
						}
						// First: inline synchronous `return r.AndThen(func(x) ...)` / `return r.Map(func(x) ...)`.
						if fnRetType != nil {
							if lowered := r.inlineReturnMonad(s.Results[0], fnRetType); lowered != nil {
								list[i] = lowered
								r.counts["flattened-closures"]++
								continue
							}
						}
						// Second: flatten a tail-position immediate zero-arg IIFE
						// `return (func() T { body }())` (e.g. Stage 1's Result/Option Do-block
						// returned from an `if` arm) directly into `{ body }` when T matches
						// fnRetType and body has no `defer`. Preserve `GetOr`/`ByteAt` fast-read
						// lowering (`matchInitCondLit` -> `tryInitCondFastRead`) first so
						// `linearContainers` still sees `xs.GetOr(i, def)` in recursive trees.
						if fnRetType != nil && unnamedResult {
							if callExpr, okC := ast.Unparen(s.Results[0]).(*ast.CallExpr); okC {
								if lit := immediate(callExpr); lit != nil && lit.Body != nil {
									if initAssign, cond, thenExpr, elseExpr, okInit := matchInitCondLit(lit); okInit {
										if fast := r.tryInitCondFastRead(initAssign, cond, thenExpr, elseExpr); fast != nil {
											s.Results[0] = fast
											r.counts["flattened-closures"]++
											continue
										}
									}
									if ct := r.info.TypeOf(callExpr); ct != nil && types.Identical(ct, fnRetType) && !containsDefer(lit.Body) {
										list[i] = &ast.BlockStmt{List: lit.Body.List}
										r.counts["flattened-closures"]++
										continue
									}
								}
							}
						}
						// Third: hoist `Option.Map(...).OrElse(...)` or conditional IIFE inside `return`.
						var pre []ast.Stmt
						if rep, ok := r.hoistExprClosure(s.Results[0], &pre); ok {
							s.Results[0] = rep
							list = slices.Insert(list, i, pre...)
							i += len(pre)
							if revisits < 32 {
								revisits++
								i--
							}
						}

					case *ast.AssignStmt:
						if (s.Tok != token.ASSIGN && s.Tok != token.DEFINE) || len(s.Lhs) != len(s.Rhs) {
							continue
						}
						var pre []ast.Stmt
						changed := false
						for k := range s.Rhs {
							if rep, ok := r.hoistExprClosure(s.Rhs[k], &pre); ok {
								s.Rhs[k] = rep
								changed = true
								// Conservative: stop scanning later RHS lanes in the same multi-assign
								// because the hoisted closure itself might trap or call functions.
								break
							}
							if !r.isPureSideEffectFree(s.Rhs[k]) {
								break
							}
						}
						if changed {
							if len(pre) > 0 {
								list = slices.Insert(list, i, pre...)
								i += len(pre)
							}
							if revisits < 32 {
								revisits++
								i--
							}
						}
					}
				}
				return list
			})
			if r.counts["flattened-closures"] == beforePass {
				break
			}
		}
	}
}

func containsDefer(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if found {
			return false
		}
		if _, ok := x.(*ast.DeferStmt); ok {
			found = true
			return false
		}
		return true
	})
	return found
}

// lowerStructSetterIIFE rewrites Stage 1's record-spread update pattern
// `func(w Rec, v1 F1, ...) Rec { w.F1 = v1; ...; return w }(base, e1, ...)`
// into an explicit composite literal `Rec{Other1: base.Other1, ..., F1: e1, ...}` when
// `base` is pure & simple. Because the overwritten field(s) `base.Fk` are no longer
// referenced in the literal, Stage 2's `inPlace` pass sees that `base.Fk` is dead after
// being passed to an updater (e.g. `decodePackedVarints(..., m.Samples)` in `protobuf_varint`).
func (r *refiner) lowerStructSetterIIFE(call *ast.CallExpr) ast.Expr {
	lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit)
	if !ok || lit.Body == nil || lit.Type.Params == nil || lit.Type.Results == nil || len(lit.Type.Results.List) != 1 {
		return nil
	}
	var params []types.Object
	for _, f := range lit.Type.Params.List {
		for _, nm := range f.Names {
			params = append(params, r.info.Defs[nm])
		}
	}
	if len(params) < 2 || len(call.Args) != len(params) {
		return nil
	}
	for _, p := range params {
		if p == nil {
			return nil
		}
	}
	base := call.Args[0]
	if !r.isPureSimpleArg(base) {
		return nil
	}
	wObj := params[0]
	recType := wObj.Type()
	named, ok := types.Unalias(recType).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Name() != "main" {
		return nil
	}
	st, ok := named.Underlying().(*types.Struct)
	if !ok || st.NumFields() == 0 || st.NumFields() > 24 {
		return nil
	}
	// Body must be exactly `w.F1 = v1; ...; w.Fk = vk; return w`.
	nSet := len(params) - 1
	if len(lit.Body.List) != nSet+1 {
		return nil
	}
	ret, ok := lit.Body.List[nSet].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || r.object(ret.Results[0]) != wObj {
		return nil
	}
	paramIdx := map[types.Object]int{}
	for i := 1; i < len(params); i++ {
		paramIdx[params[i]] = i
	}
	overwritten := map[string]int{} // field name -> arg index in call.Args
	for i := 0; i < nSet; i++ {
		as, ok := lit.Body.List[i].(*ast.AssignStmt)
		if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return nil
		}
		sel, ok := ast.Unparen(as.Lhs[0]).(*ast.SelectorExpr)
		if !ok || r.object(sel.X) != wObj {
			return nil
		}
		rhsObj := r.object(as.Rhs[0])
		ai, ok := paramIdx[rhsObj]
		if !ok {
			return nil
		}
		if _, dup := overwritten[sel.Sel.Name]; dup {
			return nil
		}
		overwritten[sel.Sel.Name] = ai
	}
	if len(overwritten) != nSet {
		return nil
	}
	// Preserve evaluation & trap order: at most one overwritten arg may be non-simple,
	// OR all non-simple overwritten args must appear in ascending struct field order.
	lastNonSimpleArg := -1
	elts := make([]ast.Expr, 0, st.NumFields())
	for fi := 0; fi < st.NumFields(); fi++ {
		fld := st.Field(fi)
		if !fld.Exported() {
			return nil
		}
		if ai, isOver := overwritten[fld.Name()]; isOver {
			arg := call.Args[ai]
			if !r.isPureSimpleArg(arg) {
				if ai < lastNonSimpleArg {
					return nil
				}
				lastNonSimpleArg = ai
			}
			elts = append(elts, &ast.KeyValueExpr{Key: ident(fld.Name()), Value: arg})
		} else {
			elts = append(elts, &ast.KeyValueExpr{
				Key:   ident(fld.Name()),
				Value: &ast.SelectorExpr{X: r.cloneSubst(base, nil), Sel: ident(fld.Name())},
			})
		}
	}
	return &ast.CompositeLit{
		Type: r.cloneSubst(lit.Type.Results.List[0].Type, nil),
		Elts: elts,
	}
}

// hoistExprClosure walks the leftmost-pure evaluation spine of expr and hoists the FIRST
// immediate conditional closure `func() T { ... }()` or `opt.Map(func(x) { return e }).OrElse(def)`
// into `pre`, returning the replacement `fc__N` identifier.
func (r *refiner) hoistExprClosure(expr ast.Expr, pre *[]ast.Stmt) (ast.Expr, bool) {
	e := ast.Unparen(expr)
	// Direct match 1: `opt.Map(func(x T) U { return bodyExpr }).OrElse(fallback)`.
	if tmp, ok := r.hoistOptionMapOrElse(e, pre); ok {
		return tmp, true
	}
	// Direct match 2: immediate IIFE `func() T { ... }()` or Stage-1 record-spread setter
	// `func(w T, v1 F1, ...) T { w.F1 = v1; ...; return w }(base, e1, ...)`.
	if callExpr, ok := e.(*ast.CallExpr); ok {
		if litExpr := r.lowerStructSetterIIFE(callExpr); litExpr != nil {
			r.counts["flattened-closures"]++
			return litExpr, true
		}
		// Direct match 2a0: single-return parameterized immediate IIFE (e.g. Idris `withVec`:
		// `(func(code rt.List[Instr]) R { return body })(arg)`). Beta-reducing it removes
		// spurious closure capture of outer variables like `initAbs` / `initVM` / `initConst`
		// so subsequent `inPlace` ownership analysis sees them directly!
		if betaExpr, ok := r.betaReduceParamIIFE(callExpr, pre); ok {
			r.counts["flattened-closures"]++
			return betaExpr, true
		}
		if lit := immediate(callExpr); lit != nil && lit.Type.Results != nil && len(lit.Type.Results.List) == 1 {
			// 2a. Trivial 1-return IIFE `func() T { return expr }()` -> `expr` directly!
			if retExpr, ok := matchTrivialReturnLit(lit); ok {
				r.counts["flattened-closures"]++
				return retExpr, true
			}
			// 2b. Straight-line object-spread IIFE `func() T { t1 := e1; ...; return expr }()`.
			if defs, retExpr, ok := r.matchStraightLineLit(lit); ok {
				*pre = append(*pre, defs...)
				r.counts["flattened-closures"]++
				return retExpr, true
			}
			// 2c. Single-if-with-init IIFE `func() T { if o__ := init; cond { return thenExpr }; return elseExpr }()`
			//     (Stage 1's lowering of `opt.orElse(lazy)` in roaringbitmap, docs_file, cdjs, rangemap, patriciatrie).
			if initAssign, cond, thenExpr, elseExpr, ok := matchInitCondLit(lit); ok {
				// Direct GetOr / ByteAt fast path when init is `xs.Get(i)` / `b.At(i)` with pure fallback!
				// (Dict.Get stays an `if` so `upsert` can still see `d.Get(k)` before `fastDictReads`.)
				if fast := r.tryInitCondFastRead(initAssign, cond, thenExpr, elseExpr); fast != nil {
					r.counts["flattened-closures"]++
					return fast, true
				}
				r.temps++
				tmpName := "fc__" + strconv.Itoa(r.temps)
				initName := "fi__" + strconv.Itoa(r.temps)
				oldId := initAssign.Lhs[0].(*ast.Ident)
				oldObj := r.info.Defs[oldId]
				if oldObj != nil {
					renameIdentObj(cond, oldObj, initName, r.info)
					renameIdentObj(thenExpr, oldObj, initName, r.info)
				}
				initAssign.Lhs[0] = ident(initName)
				resType := lit.Type.Results.List[0].Type
				decl := &ast.DeclStmt{Decl: &ast.GenDecl{
					Tok: token.VAR,
					Specs: []ast.Spec{&ast.ValueSpec{
						Names: []*ast.Ident{ident(tmpName)},
						Type:  resType,
					}},
				}}
				ifStmt := &ast.IfStmt{
					Init: initAssign,
					Cond: cond,
					Body: &ast.BlockStmt{List: []ast.Stmt{assign(tmpName, thenExpr)}},
					Else: &ast.BlockStmt{List: []ast.Stmt{assign(tmpName, elseExpr)}},
				}
				*pre = append(*pre, decl, ifStmt)
				r.counts["flattened-closures"]++
				return ident(tmpName), true
			}
			// 2d. Single-if-else IIFE with optional init and local bindings (Stage-1 `match(opt, { some: (f) => ..., none: () => ... })`):
			//     `func() T { if o := init; cond { ...; return e1 } else { ...; return e2 } }()`
			//     Lowers cleanly to `var fc__k T; if o := init; cond { ...; fc__k = e1 } else { ...; fc__k = e2 }`
			//     when neither branch contains nested returns, defer, or control transfers out of the IIFE.
			if ifStmt, ok := matchInitIfElseBlockLit(lit); ok {
				r.temps++
				tmpName := "fc__" + strconv.Itoa(r.temps)
				resType := lit.Type.Results.List[0].Type
				decl := &ast.DeclStmt{Decl: &ast.GenDecl{
					Tok: token.VAR,
					Specs: []ast.Spec{&ast.ValueSpec{
						Names: []*ast.Ident{ident(tmpName)},
						Type:  resType,
					}},
				}}
				thenList := ifStmt.Body.List
				thenRet := thenList[len(thenList)-1].(*ast.ReturnStmt)
				thenList[len(thenList)-1] = assign(tmpName, thenRet.Results[0])
				elseBlock := ifStmt.Else.(*ast.BlockStmt)
				elseList := elseBlock.List
				elseRet := elseList[len(elseList)-1].(*ast.ReturnStmt)
				elseList[len(elseList)-1] = assign(tmpName, elseRet.Results[0])
				*pre = append(*pre, decl, ifStmt)
				r.counts["flattened-closures"]++
				return ident(tmpName), true
			}
			// 2e. Multi-branch conditional IIFE `func() T { if c1 { return e1 }; ...; return en }()`.
			if branches, elseExpr, matched := matchCondChainLit(lit); matched {
				r.temps++
				tmpName := "fc__" + strconv.Itoa(r.temps)
				resType := lit.Type.Results.List[0].Type
				decl := &ast.DeclStmt{Decl: &ast.GenDecl{
					Tok: token.VAR,
					Specs: []ast.Spec{&ast.ValueSpec{
						Names: []*ast.Ident{ident(tmpName)},
						Type:  resType,
					}},
				}}
				*pre = append(*pre, decl, buildCondChainIf(tmpName, branches, elseExpr))
				r.counts["flattened-closures"]++
				return ident(tmpName), true
			}
		}
		// Recurse into receiver (e.g. `(func() Dict { ... })().Set(k, v)` or `x.Add(func()...())`),
		// unwrapping generic type arguments like `rt.Ok[MetricsStep](MetricsStep{M: func(...)(...)})`.
		fun := ast.Unparen(callExpr.Fun)
		if ix, okIx := fun.(*ast.IndexExpr); okIx {
			fun = ast.Unparen(ix.X)
		} else if ix, okIx := fun.(*ast.IndexListExpr); okIx {
			fun = ast.Unparen(ix.X)
		}
		if sel, ok := fun.(*ast.SelectorExpr); ok {
			if rep, hoisted := r.hoistExprClosure(sel.X, pre); hoisted {
				sel.X = rep
				return expr, true
			}
			// If receiver is pure (or a package name), recurse into arguments left-to-right.
			_, isPkg := r.object(sel.X).(*types.PkgName)
			if isPkg || r.isPureSideEffectFree(sel.X) {
				for ai := range callExpr.Args {
					if rep, hoisted := r.hoistExprClosure(callExpr.Args[ai], pre); hoisted {
						callExpr.Args[ai] = rep
						return expr, true
					}
					if !r.isPureSideEffectFree(callExpr.Args[ai]) {
						hasLater := false
						for aj := ai + 1; aj < len(callExpr.Args); aj++ {
							if exprHasImmediateIIFE(callExpr.Args[aj]) {
								hasLater = true
								break
							}
						}
						if !hasLater {
							break
						}
						r.temps++
						tmp := "fl__" + strconv.Itoa(r.temps)
						*pre = append(*pre, &ast.AssignStmt{
							Lhs: []ast.Expr{ident(tmp)},
							Tok: token.DEFINE,
							Rhs: []ast.Expr{callExpr.Args[ai]},
						})
						callExpr.Args[ai] = ident(tmp)
						r.counts["flattened-closures"]++
						return expr, true
					}
				}
			}
		} else if r.isPureSideEffectFree(callExpr.Fun) {
			for ai := range callExpr.Args {
				if rep, hoisted := r.hoistExprClosure(callExpr.Args[ai], pre); hoisted {
					callExpr.Args[ai] = rep
					return expr, true
				}
				if !r.isPureSideEffectFree(callExpr.Args[ai]) {
					hasLater := false
					for aj := ai + 1; aj < len(callExpr.Args); aj++ {
						if exprHasImmediateIIFE(callExpr.Args[aj]) {
							hasLater = true
							break
						}
					}
					if !hasLater {
						break
					}
					r.temps++
					tmp := "fl__" + strconv.Itoa(r.temps)
					*pre = append(*pre, &ast.AssignStmt{
						Lhs: []ast.Expr{ident(tmp)},
						Tok: token.DEFINE,
						Rhs: []ast.Expr{callExpr.Args[ai]},
					})
					callExpr.Args[ai] = ident(tmp)
					r.counts["flattened-closures"]++
					return expr, true
				}
			}
		}
		return expr, false
	}
	// Composite literal fields: `m1__Run[S]{Set: func() S { ... }(), Seed: seed}` or `Cache{Items: c.Items.SetOwned(...), Hits: func()...()}`.
	// When an earlier field is non-pure (e.g. `c.Items.SetOwned(...)` in `lru.touch`) and a
	// later field contains a hoistable IIFE, hoist the earlier non-pure field expressions into
	// temps in exact left-to-right order first so evaluation/trap order is 100% preserved!
	if comp, ok := e.(*ast.CompositeLit); ok {
		for ei := range comp.Elts {
			var val ast.Expr
			if kv, isKV := comp.Elts[ei].(*ast.KeyValueExpr); isKV {
				val = kv.Value
			} else {
				val = comp.Elts[ei]
			}
			if rep, hoisted := r.hoistExprClosure(val, pre); hoisted {
				if kv, isKV := comp.Elts[ei].(*ast.KeyValueExpr); isKV {
					kv.Value = rep
				} else {
					comp.Elts[ei] = rep
				}
				return expr, true
			}
			if !r.isPureSideEffectFree(val) {
				hasLater := false
				for lj := ei + 1; lj < len(comp.Elts); lj++ {
					lv := comp.Elts[lj]
					if kv, isKV := lv.(*ast.KeyValueExpr); isKV {
						lv = kv.Value
					}
					if exprHasImmediateIIFE(lv) {
						hasLater = true
						break
					}
				}
				if !hasLater {
					break
				}
				r.temps++
				tmp := "fl__" + strconv.Itoa(r.temps)
				*pre = append(*pre, &ast.AssignStmt{
					Lhs: []ast.Expr{ident(tmp)},
					Tok: token.DEFINE,
					Rhs: []ast.Expr{val},
				})
				if kv, isKV := comp.Elts[ei].(*ast.KeyValueExpr); isKV {
					kv.Value = ident(tmp)
				} else {
					comp.Elts[ei] = ident(tmp)
				}
				r.counts["flattened-closures"]++
				return expr, true
			}
		}
		return expr, false
	}
	// Binary expression (e.g. `a + func()...()`): never cross `&&` / `||` into the short-circuited RHS.
	if bin, ok := e.(*ast.BinaryExpr); ok {
		if rep, hoisted := r.hoistExprClosure(bin.X, pre); hoisted {
			bin.X = rep
			return expr, true
		}
		if bin.Op != token.LAND && bin.Op != token.LOR && r.isPureSideEffectFree(bin.X) {
			if rep, hoisted := r.hoistExprClosure(bin.Y, pre); hoisted {
				bin.Y = rep
				return expr, true
			}
		}
	}
	return expr, false
}

// exprHasImmediateIIFE reports whether e contains an immediate zero-arg `func() T { ... }()` call.
func exprHasImmediateIIFE(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if found {
			return false
		}
		if c, ok := n.(*ast.CallExpr); ok && immediate(c) != nil {
			found = true
			return false
		}
		return true
	})
	return found
}

// hoistLoopInvariants moves pure, trap-free, loop-invariant expressions out of `for` loops
// when their operands are outer variables never mutated inside the loop:
//   - `rt.Length(s)` and `rt.Slice(s, 0, 1)` (`patriciatrie.common`, `patriciatrie.startIndex`)
//   - native integer multiplications `a * b` where both operands are loop-invariant identifiers
//     or constants (`navier.solveRow`: `row * j__`).
func (r *refiner) hoistLoopInvariants(file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		eachListIn(fn.Body, func(list []ast.Stmt) []ast.Stmt {
			list = slices.Clone(list)
			for i := 0; i < len(list); i++ {
				fs, ok := list[i].(*ast.ForStmt)
				if !ok || fs.Body == nil || fs.Init != nil {
					continue
				}
				blocked := r.modifiedOrLocalIn(fs)
				type licmKey struct {
					kind string
					obj  types.Object
					obj2 types.Object
					lit  string
				}
				hoisted := map[licmKey]string{}
				var pre []ast.Stmt

				isInvOperand := func(e ast.Expr) (types.Object, string, bool) {
					e = ast.Unparen(e)
					if id, ok := e.(*ast.Ident); ok {
						if obj := r.info.Uses[id]; obj != nil && !blocked[obj] {
							if _, isVar := obj.(*types.Var); isVar {
								return obj, "", true
							}
							if _, isConst := obj.(*types.Const); isConst {
								return obj, "", true
							}
						}
					}
					if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.INT {
						return nil, lit.Value, true
					}
					return nil, "", false
				}

				tryMatch := func(c *ast.CallExpr) (licmKey, bool) {
					sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
					if !ok || !isRTPkg(r, sel.X) {
						return licmKey{}, false
					}
					if sel.Sel.Name == "Length" && len(c.Args) == 1 {
						if id, ok := ast.Unparen(c.Args[0]).(*ast.Ident); ok {
							if obj := r.info.Uses[id]; obj != nil && !blocked[obj] {
								return licmKey{kind: "len", obj: obj}, true
							}
						}
					}
					if sel.Sel.Name == "Slice" && len(c.Args) == 3 {
						if id, ok := ast.Unparen(c.Args[0]).(*ast.Ident); ok &&
							isIntConstExpr(c.Args[1], 0) && isIntConstExpr(c.Args[2], 1) {
							if obj := r.info.Uses[id]; obj != nil && !blocked[obj] {
								return licmKey{kind: "first", obj: obj}, true
							}
						}
					}
					return licmKey{}, false
				}

				tryMatchMul := func(b *ast.BinaryExpr) (licmKey, bool) {
					if b.Op != token.MUL {
						return licmKey{}, false
					}
					if _, isInt := intSpecOf(r.info.TypeOf(b)); !isInt {
						return licmKey{}, false
					}
					o1, l1, ok1 := isInvOperand(b.X)
					o2, l2, ok2 := isInvOperand(b.Y)
					if !ok1 || !ok2 {
						return licmKey{}, false
					}
					// Require at least one runtime variable so pure constant folding isn't hoisted.
					hasVar := false
					if o1 != nil {
						if _, isV := o1.(*types.Var); isV {
							hasVar = true
						}
					}
					if o2 != nil {
						if _, isV := o2.(*types.Var); isV {
							hasVar = true
						}
					}
					if !hasVar {
						return licmKey{}, false
					}
					return licmKey{kind: "mul", obj: o1, obj2: o2, lit: l1 + "*" + l2}, true
				}

				var rw func(e ast.Expr) ast.Expr
				rw = func(e ast.Expr) ast.Expr {
					if e == nil {
						return nil
					}
					if _, isLit := e.(*ast.FuncLit); isLit {
						return e
					}
					walkExprChildren(e, rw)
					if b, ok := e.(*ast.BinaryExpr); ok {
						if key, okM := tryMatchMul(b); okM {
							name, exists := hoisted[key]
							if !exists {
								r.temps++
								name = "licm__" + strconv.Itoa(r.temps)
								hoisted[key] = name
								pre = append(pre, &ast.AssignStmt{
									Lhs: []ast.Expr{ident(name)},
									Tok: token.DEFINE,
									Rhs: []ast.Expr{cloneExprPlain(b)},
								})
								r.counts["licm"]++
							}
							return ident(name)
						}
						return e
					}
					c, ok := e.(*ast.CallExpr)
					if !ok {
						return e
					}
					key, ok := tryMatch(c)
					if !ok {
						return e
					}
					name, exists := hoisted[key]
					if !exists {
						r.temps++
						name = "licm__" + strconv.Itoa(r.temps)
						hoisted[key] = name
						pre = append(pre, &ast.AssignStmt{
							Lhs: []ast.Expr{ident(name)},
							Tok: token.DEFINE,
							Rhs: []ast.Expr{cloneExprPlain(c)},
						})
						r.counts["licm"]++
					}
					return ident(name)
				}
				if fs.Cond != nil {
					fs.Cond = rw(fs.Cond)
				}
				rewriteNodeExprs(fs.Body, rw)
				if len(pre) > 0 {
					list = slices.Insert(list, i, pre...)
					i += len(pre)
				}
			}
			return list
		})
	}
}

func (r *refiner) modifiedOrLocalIn(n ast.Node) map[types.Object]bool {
	out := map[types.Object]bool{}
	ast.Inspect(n, func(m ast.Node) bool {
		switch x := m.(type) {
		case *ast.Ident:
			if def := r.info.Defs[x]; def != nil {
				out[def] = true
			}
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				o := r.object(l)
				if o == nil {
					continue
				}
				// Ignore pure TCO self-assignments `a__ = a__` (before tidy removes them).
				if x.Tok == token.ASSIGN && len(x.Lhs) == len(x.Rhs) && r.object(x.Rhs[i]) == o {
					continue
				}
				out[o] = true
			}
		case *ast.IncDecStmt:
			if o := r.object(x.X); o != nil {
				out[o] = true
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := r.object(x.X); o != nil {
					out[o] = true
				}
			}
		}
		return true
	})
	return out
}

// inlineReturnMonad lowers `return r.AndThen(func(x T) Result[U]/Option[U] { body })` and
// `return r.Map(func(x T) U { return expr })` into a scoped block without a closure.
func (r *refiner) inlineReturnMonad(retExpr ast.Expr, fnRetType types.Type) ast.Stmt {
	callExpr, ok := ast.Unparen(retExpr).(*ast.CallExpr)
	if !ok || len(callExpr.Args) != 1 {
		return nil
	}
	sel, ok := ast.Unparen(callExpr.Fun).(*ast.SelectorExpr)
	if !ok || (sel.Sel.Name != "AndThen" && sel.Sel.Name != "Map") {
		return nil
	}
	recvType := r.info.TypeOf(sel.X)
	callType := r.info.TypeOf(callExpr)
	isResult := library(recvType, "Result") && library(callType, "Result")
	isOption := library(recvType, "Option") && library(callType, "Option")
	if (!isResult && !isOption) || !types.Identical(callType, fnRetType) {
		return nil
	}
	lit, ok := ast.Unparen(callExpr.Args[0]).(*ast.FuncLit)
	if !ok || lit.Body == nil || lit.Type.Params == nil || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 1 {
		return nil
	}
	if lit.Type.Results == nil || len(lit.Type.Results.List) != 1 {
		return nil
	}
	paramName := lit.Type.Params.List[0].Names[0].Name

	r.temps++
	rName := "mr__" + strconv.Itoa(r.temps)

	// Extract U type AST from `rt.Result[U]`/`rt.Option[U]` (for AndThen) or lit result type (for Map).
	var uType ast.Expr
	if sel.Sel.Name == "Map" {
		uType = lit.Type.Results.List[0].Type
	} else {
		if idx, ok := ast.Unparen(lit.Type.Results.List[0].Type).(*ast.IndexExpr); ok {
			uType = idx.Index
		} else {
			return nil
		}
	}

	var failCheck *ast.IfStmt
	if isResult {
		failCheck = &ast.IfStmt{
			Cond: &ast.SelectorExpr{X: ident(rName), Sel: ident("IsErr")},
			Body: &ast.BlockStmt{List: []ast.Stmt{
				&ast.ReturnStmt{Results: []ast.Expr{
					&ast.CallExpr{
						Fun:  &ast.IndexExpr{X: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Err")}, Index: cloneExprPlain(uType)},
						Args: []ast.Expr{&ast.SelectorExpr{X: ident(rName), Sel: ident("Err")}},
					},
				}},
			}},
		}
	} else {
		failCheck = &ast.IfStmt{
			Cond: &ast.UnaryExpr{Op: token.NOT, X: &ast.SelectorExpr{X: ident(rName), Sel: ident("Some")}},
			Body: &ast.BlockStmt{List: []ast.Stmt{
				&ast.ReturnStmt{Results: []ast.Expr{
					&ast.CallExpr{
						Fun: &ast.IndexExpr{X: &ast.SelectorExpr{X: ident("rt"), Sel: ident("None")}, Index: cloneExprPlain(uType)},
					},
				}},
			}},
		}
	}

	stmts := []ast.Stmt{
		&ast.AssignStmt{Lhs: []ast.Expr{ident(rName)}, Tok: token.DEFINE, Rhs: []ast.Expr{sel.X}},
		failCheck,
	}
	if paramName != "_" {
		stmts = append(stmts, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(paramName)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{&ast.SelectorExpr{X: ident(rName), Sel: ident("Value")}},
		})
	}

	if sel.Sel.Name == "AndThen" {
		stmts = append(stmts, lit.Body.List...)
		return &ast.BlockStmt{List: stmts}
	}

	// `Result.Map` / `Option.Map`: only inline single-return bodies so nested returns inside `lit` are wrapped cleanly.
	if len(lit.Body.List) != 1 {
		return nil
	}
	innerRet, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(innerRet.Results) != 1 {
		return nil
	}
	ctor := "Ok"
	if isOption {
		ctor = "Some"
	}
	stmts = append(stmts, &ast.ReturnStmt{Results: []ast.Expr{
		&ast.CallExpr{
			Fun:  &ast.IndexExpr{X: &ast.SelectorExpr{X: ident("rt"), Sel: ident(ctor)}, Index: cloneExprPlain(uType)},
			Args: []ast.Expr{innerRet.Results[0]},
		},
	}})
	return &ast.BlockStmt{List: stmts}
}

// hoistOptionMapOrElse rewrites `opt.Map(func(x T) U { return body }).OrElse(fallback)` into
// a closure-free `if o := opt; o.Some { ... } else { ... }`. Preserves Go's eager evaluation
// of `fallback` whenever `fallback` is not provably side-effect-free.
func (r *refiner) hoistOptionMapOrElse(e ast.Expr, pre *[]ast.Stmt) (ast.Expr, bool) {
	outer, ok := e.(*ast.CallExpr)
	if !ok || len(outer.Args) != 1 {
		return nil, false
	}
	outerSel, ok := ast.Unparen(outer.Fun).(*ast.SelectorExpr)
	if !ok || outerSel.Sel.Name != "OrElse" {
		return nil, false
	}
	inner, ok := ast.Unparen(outerSel.X).(*ast.CallExpr)
	if !ok || len(inner.Args) != 1 {
		return nil, false
	}
	innerSel, ok := ast.Unparen(inner.Fun).(*ast.SelectorExpr)
	if !ok || innerSel.Sel.Name != "Map" || !library(r.info.TypeOf(innerSel.X), "Option") {
		return nil, false
	}
	lit, ok := ast.Unparen(inner.Args[0]).(*ast.FuncLit)
	if !ok || lit.Body == nil || len(lit.Body.List) != 1 || lit.Type.Params == nil || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 1 {
		return nil, false
	}
	if lit.Type.Results == nil || len(lit.Type.Results.List) != 1 {
		return nil, false
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, false
	}
	paramName := lit.Type.Params.List[0].Names[0].Name
	resType := lit.Type.Results.List[0].Type
	fallback := outer.Args[0]

	r.temps++
	tmpName := "fc__" + strconv.Itoa(r.temps)
	oName := "mo__" + strconv.Itoa(r.temps)

	decl := &ast.DeclStmt{Decl: &ast.GenDecl{
		Tok: token.VAR,
		Specs: []ast.Spec{&ast.ValueSpec{
			Names: []*ast.Ident{ident(tmpName)},
			Type:  resType,
		}},
	}}
	*pre = append(*pre, decl)

	// Evaluate option first, then fallback eagerly if it could trap or call functions.
	*pre = append(*pre, &ast.AssignStmt{Lhs: []ast.Expr{ident(oName)}, Tok: token.DEFINE, Rhs: []ast.Expr{innerSel.X}})
	fbExpr := fallback
	if !r.isPureSideEffectFree(fallback) {
		fbName := "fb__" + strconv.Itoa(r.temps)
		*pre = append(*pre, &ast.AssignStmt{Lhs: []ast.Expr{ident(fbName)}, Tok: token.DEFINE, Rhs: []ast.Expr{fallback}})
		fbExpr = ident(fbName)
	}

	thenStmts := []ast.Stmt{}
	if paramName != "_" {
		thenStmts = append(thenStmts, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(paramName)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{&ast.SelectorExpr{X: ident(oName), Sel: ident("Value")}},
		})
	}
	thenStmts = append(thenStmts, assign(tmpName, ret.Results[0]))

	*pre = append(*pre, &ast.IfStmt{
		Cond: &ast.SelectorExpr{X: ident(oName), Sel: ident("Some")},
		Body: &ast.BlockStmt{List: thenStmts},
		Else: &ast.BlockStmt{List: []ast.Stmt{assign(tmpName, fbExpr)}},
	})
	r.counts["flattened-closures"]++
	return ident(tmpName), true
}

type condBranch struct {
	cond ast.Expr
	expr ast.Expr
}

// matchCondChainLit matches:
//   - `func() T { if c1 { return e1 }; if c2 { return e2 }; ...; return en }`
//   - `func() T { if c1 { return e1 } else { return e2 } }`
func matchCondChainLit(lit *ast.FuncLit) ([]condBranch, ast.Expr, bool) {
	if lit.Body == nil || len(lit.Body.List) == 0 {
		return nil, nil, false
	}
	singleReturn := func(stmts []ast.Stmt) (ast.Expr, bool) {
		if len(stmts) != 1 {
			return nil, false
		}
		ret, is := stmts[0].(*ast.ReturnStmt)
		if !is || len(ret.Results) != 1 {
			return nil, false
		}
		return ret.Results[0], true
	}
	// Case 1: single `if c { return a } else { return b }`
	if len(lit.Body.List) == 1 {
		ifStmt, isIf := lit.Body.List[0].(*ast.IfStmt)
		if !isIf || ifStmt.Init != nil {
			return nil, nil, false
		}
		eb, isBlock := ifStmt.Else.(*ast.BlockStmt)
		if !isBlock {
			return nil, nil, false
		}
		tExpr, okT := singleReturn(ifStmt.Body.List)
		eExpr, okE := singleReturn(eb.List)
		if okT && okE {
			return []condBranch{{ifStmt.Cond, tExpr}}, eExpr, true
		}
		return nil, nil, false
	}
	// Case 2: 1+ `if ci { return ei }` statements followed by final `return elseExpr`.
	n := len(lit.Body.List)
	elseExpr, okE := singleReturn(lit.Body.List[n-1 : n])
	if !okE {
		return nil, nil, false
	}
	branches := make([]condBranch, 0, n-1)
	for _, s := range lit.Body.List[:n-1] {
		ifStmt, isIf := s.(*ast.IfStmt)
		if !isIf || ifStmt.Init != nil || ifStmt.Else != nil {
			return nil, nil, false
		}
		tExpr, okT := singleReturn(ifStmt.Body.List)
		if !okT {
			return nil, nil, false
		}
		branches = append(branches, condBranch{ifStmt.Cond, tExpr})
	}
	return branches, elseExpr, len(branches) > 0
}

func buildCondChainIf(tmpName string, branches []condBranch, elseExpr ast.Expr) *ast.IfStmt {
	var cur ast.Stmt = &ast.BlockStmt{List: []ast.Stmt{assign(tmpName, elseExpr)}}
	for i := len(branches) - 1; i >= 0; i-- {
		cur = &ast.IfStmt{
			Cond: branches[i].cond,
			Body: &ast.BlockStmt{List: []ast.Stmt{assign(tmpName, branches[i].expr)}},
			Else: cur,
		}
	}
	return cur.(*ast.IfStmt)
}

// matchTrivialReturnLit matches `func() T { return expr }()` with no statements before return.
func matchTrivialReturnLit(lit *ast.FuncLit) (ast.Expr, bool) {
	if lit.Body == nil || len(lit.Body.List) != 1 {
		return nil, false
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, false
	}
	return ret.Results[0], true
}

// matchStraightLineLit matches `func() T { d1 := e1; ...; return expr }()` (emitted by
// Stage 1 for record updates `{ ...s, field: v }`), renaming every local definition to a
// fresh `fl__N` so hoisting into the enclosing block can never shadow or collide.
func (r *refiner) matchStraightLineLit(lit *ast.FuncLit) ([]ast.Stmt, ast.Expr, bool) {
	if lit.Body == nil || len(lit.Body.List) < 2 {
		return nil, nil, false
	}
	n := len(lit.Body.List)
	ret, ok := lit.Body.List[n-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, nil, false
	}
	// Every preceding statement must be a simple `x := expr` (or `_ = x`) with no nested FuncLit.
	renames := map[types.Object]string{}
	var stmts []ast.Stmt
	for _, s := range lit.Body.List[:n-1] {
		a, ok := s.(*ast.AssignStmt)
		if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return nil, nil, false
		}
		if a.Tok == token.ASSIGN {
			if id, ok := a.Lhs[0].(*ast.Ident); ok && id.Name == "_" {
				continue // drop `_ = x`
			}
			return nil, nil, false
		}
		if a.Tok != token.DEFINE {
			return nil, nil, false
		}
		id, ok := a.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
			return nil, nil, false
		}
		obj := r.info.Defs[id]
		if obj == nil {
			return nil, nil, false
		}
		// Reject nested closures inside RHS so renames remain straightforward.
		hasLit := false
		ast.Inspect(a.Rhs[0], func(m ast.Node) bool {
			if _, isLit := m.(*ast.FuncLit); isLit {
				hasLit = true
				return false
			}
			return !hasLit
		})
		if hasLit {
			return nil, nil, false
		}
		r.temps++
		freshName := "fl__" + strconv.Itoa(r.temps)
		renames[obj] = freshName
		stmts = append(stmts, a)
	}
	if len(stmts) == 0 {
		return nil, nil, false
	}
	for obj, newName := range renames {
		for _, s := range stmts {
			a := s.(*ast.AssignStmt)
			if r.info.Defs[a.Lhs[0].(*ast.Ident)] == obj {
				a.Lhs[0] = ident(newName)
			}
			renameIdentObj(a.Rhs[0], obj, newName, r.info)
		}
		renameIdentObj(ret.Results[0], obj, newName, r.info)
	}
	return stmts, ret.Results[0], true
}

// matchInitCondLit matches `func() T { if o__ := initExpr; cond { return thenExpr }; return elseExpr }()`.
// betaReduceParamIIFE lowers `(func(p1 T1, ...) R { stmts...; return expr })(a1, ...)` into
// typed local bindings `var pb__1 T1 = a1; ...`, spliced prelude `stmts...` (with top-level
// locals freshly renamed), and `expr` with every reference to `pi` renamed to `pb__i` via
// `renameIdentObj` (including references inside nested FuncLits).
// Always using fresh typed `var pb__N Ti = ai` bindings avoids variable capture,
// shadowing, untyped-nil/constant type drift, and stale `r.info.Uses` across nested IIFEs;
// subsequent `propagateCopies` folds trivial copies back away cleanly after re-typechecking.
func (r *refiner) betaReduceParamIIFE(call *ast.CallExpr, pre *[]ast.Stmt) (ast.Expr, bool) {
	lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit)
	if !ok || lit.Body == nil || len(lit.Body.List) == 0 || lit.Type.Params == nil || len(call.Args) == 0 || call.Ellipsis.IsValid() {
		return nil, false
	}
	if lit.Type.Results == nil || len(lit.Type.Results.List) != 1 || len(lit.Type.Results.List[0].Names) != 0 {
		return nil, false
	}
	ret, ok := lit.Body.List[len(lit.Body.List)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil, false
	}
	// Require the return expression's Go type to match the call's result type so removing
	// the FuncLit never alters expression typing (e.g. untyped nil/const widening to any).
	retTV, hasRet := r.info.Types[ret.Results[0]]
	callTV, hasCall := r.info.Types[call]
	if !hasRet || !hasCall || retTV.Type == nil || callTV.Type == nil || !types.Identical(retTV.Type, callTV.Type) {
		return nil, false
	}
	// If the body has statements before the final return, ensure none can early-exit
	// (return/defer/break/continue/goto/label) outside nested FuncLits, and collect all
	// top-level local declarations so we can rename them to fresh `pb__N` names before splicing.
	prelude := lit.Body.List[:len(lit.Body.List)-1]
	type localDef struct {
		id  *ast.Ident
		obj types.Object
	}
	var topLocals []localDef
	for _, st := range prelude {
		bad := false
		ast.Inspect(st, func(n ast.Node) bool {
			if bad {
				return false
			}
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}
			switch n.(type) {
			case *ast.ReturnStmt, *ast.DeferStmt, *ast.BranchStmt, *ast.LabeledStmt:
				bad = true
				return false
			}
			return true
		})
		if bad {
			return nil, false
		}
		switch s := st.(type) {
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE {
				for _, lhs := range s.Lhs {
					id, isId := lhs.(*ast.Ident)
					if !isId {
						return nil, false
					}
					if id.Name == "_" {
						continue
					}
					obj := r.info.Defs[id]
					if obj == nil {
						// Redeclaration of an existing name in a multi-var `:=`: skip beta-reduction.
						return nil, false
					}
					topLocals = append(topLocals, localDef{id: id, obj: obj})
				}
			}
		case *ast.DeclStmt:
			gen, isGen := s.Decl.(*ast.GenDecl)
			if !isGen || gen.Tok != token.VAR {
				return nil, false
			}
			for _, spec := range gen.Specs {
				vs, isVS := spec.(*ast.ValueSpec)
				if !isVS {
					return nil, false
				}
				for _, id := range vs.Names {
					if id.Name == "_" {
						continue
					}
					obj := r.info.Defs[id]
					if obj == nil {
						return nil, false
					}
					topLocals = append(topLocals, localDef{id: id, obj: obj})
				}
			}
		}
	}
	type paramSpec struct {
		id  *ast.Ident
		typ ast.Expr
	}
	var params []paramSpec
	for _, field := range lit.Type.Params.List {
		if len(field.Names) == 0 {
			return nil, false
		}
		if _, isVar := field.Type.(*ast.Ellipsis); isVar {
			return nil, false
		}
		for _, name := range field.Names {
			params = append(params, paramSpec{id: name, typ: field.Type})
		}
	}
	if len(params) != len(call.Args) {
		return nil, false
	}
	// Count uses of each parameter across the entire body (including nested FuncLits)
	// so unused parameters do not emit dead `var pb__N` declarations.
	paramObjs := make([]types.Object, len(params))
	uses := make([]int, len(params))
	objIdx := map[types.Object]int{}
	for i, p := range params {
		if p.id.Name == "_" {
			continue
		}
		obj := r.info.Defs[p.id]
		if obj == nil {
			return nil, false
		}
		paramObjs[i] = obj
		objIdx[obj] = i
	}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if idx, found := objIdx[r.info.Uses[id]]; found {
				uses[idx]++
			}
		}
		return true
	})
	for i, p := range params {
		arg := call.Args[i]
		if p.id.Name == "_" || uses[i] == 0 {
			if !r.isPureSideEffectFree(arg) {
				*pre = append(*pre, &ast.AssignStmt{
					Lhs: []ast.Expr{ident("_")},
					Tok: token.ASSIGN,
					Rhs: []ast.Expr{arg},
				})
			}
			continue
		}
		r.temps++
		tmp := "pb__" + strconv.Itoa(r.temps)
		*pre = append(*pre, &ast.DeclStmt{
			Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{
					&ast.ValueSpec{
						Names:  []*ast.Ident{ident(tmp)},
						Type:   p.typ,
						Values: []ast.Expr{arg},
					},
				},
			},
		})
		renameIdentObj(lit.Body, paramObjs[i], tmp, r.info)
	}
	for _, loc := range topLocals {
		r.temps++
		tmp := "pb__" + strconv.Itoa(r.temps)
		loc.id.Name = tmp
		renameIdentObj(lit.Body, loc.obj, tmp, r.info)
	}
	*pre = append(*pre, prelude...)
	return ret.Results[0], true
}

// matchInitIfElseBlockLit matches `func() T { if [init;] cond { stmts...; return e1 } else { stmts...; return e2 } }()`
// where neither branch has any inner `return`, `defer`, `break`, `continue`, or `goto` outside nested FuncLits.
func matchInitIfElseBlockLit(lit *ast.FuncLit) (*ast.IfStmt, bool) {
	if lit.Body == nil || len(lit.Body.List) != 1 {
		return nil, false
	}
	ifStmt, ok := lit.Body.List[0].(*ast.IfStmt)
	if !ok || ifStmt.Body == nil || len(ifStmt.Body.List) == 0 {
		return nil, false
	}
	elseBlock, ok := ifStmt.Else.(*ast.BlockStmt)
	if !ok || len(elseBlock.List) == 0 {
		return nil, false
	}
	checkBranch := func(list []ast.Stmt) bool {
		ret, ok := list[len(list)-1].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return false
		}
		bad := false
		for _, s := range list[:len(list)-1] {
			ast.Inspect(s, func(n ast.Node) bool {
				if bad {
					return false
				}
				if _, isLit := n.(*ast.FuncLit); isLit {
					return false
				}
				switch n.(type) {
				case *ast.ReturnStmt, *ast.DeferStmt, *ast.BranchStmt:
					bad = true
					return false
				}
				return true
			})
		}
		return !bad
	}
	if !checkBranch(ifStmt.Body.List) || !checkBranch(elseBlock.List) {
		return nil, false
	}
	return ifStmt, true
}

func matchInitCondLit(lit *ast.FuncLit) (initAssign *ast.AssignStmt, cond, thenExpr, elseExpr ast.Expr, ok bool) {
	if lit.Body == nil || (len(lit.Body.List) != 1 && len(lit.Body.List) != 2) {
		return nil, nil, nil, nil, false
	}
	ifStmt, isIf := lit.Body.List[0].(*ast.IfStmt)
	if !isIf || ifStmt.Init == nil || len(ifStmt.Body.List) != 1 {
		return nil, nil, nil, nil, false
	}
	initA, isAssign := ifStmt.Init.(*ast.AssignStmt)
	if !isAssign || initA.Tok != token.DEFINE || len(initA.Lhs) != 1 || len(initA.Rhs) != 1 {
		return nil, nil, nil, nil, false
	}
	if _, isId := initA.Lhs[0].(*ast.Ident); !isId {
		return nil, nil, nil, nil, false
	}
	thenRet, okT := ifStmt.Body.List[0].(*ast.ReturnStmt)
	if !okT || len(thenRet.Results) != 1 {
		return nil, nil, nil, nil, false
	}
	var elseRet *ast.ReturnStmt
	if len(lit.Body.List) == 2 {
		if ifStmt.Else != nil {
			return nil, nil, nil, nil, false
		}
		var okE bool
		elseRet, okE = lit.Body.List[1].(*ast.ReturnStmt)
		if !okE || len(elseRet.Results) != 1 {
			return nil, nil, nil, nil, false
		}
	} else {
		elseBlock, okB := ifStmt.Else.(*ast.BlockStmt)
		if !okB || len(elseBlock.List) != 1 {
			return nil, nil, nil, nil, false
		}
		var okE bool
		elseRet, okE = elseBlock.List[0].(*ast.ReturnStmt)
		if !okE || len(elseRet.Results) != 1 {
			return nil, nil, nil, nil, false
		}
	}
	return initA, ifStmt.Cond, thenRet.Results[0], elseRet.Results[0], true
}

// tryInitCondFastRead lowers `if o__ := xs.Get(i); o__.Some { return o__.Value }; return pureDef`
// directly to `xs.GetOr(i, pureDef)` (or `b.ByteAt(i, pureDef)` for Bytes.At) when pureDef is
// side-effect-free, avoiding both the closure and an Option struct.
func (r *refiner) tryInitCondFastRead(initAssign *ast.AssignStmt, cond, thenExpr, elseExpr ast.Expr) ast.Expr {
	if !r.isPureSideEffectFree(elseExpr) {
		// Also allow pure composite literals whose fields are pure (e.g. `Edge{Label: "", Child: empty}`).
		comp, ok := ast.Unparen(elseExpr).(*ast.CompositeLit)
		if !ok || !r.isNonTrappingPureExpr(comp) {
			return nil
		}
	}
	oId := initAssign.Lhs[0].(*ast.Ident)
	oObj := r.info.Defs[oId]
	if oObj == nil {
		return nil
	}
	condSel, okC := ast.Unparen(cond).(*ast.SelectorExpr)
	thenSel, okT := ast.Unparen(thenExpr).(*ast.SelectorExpr)
	if !okC || !okT || condSel.Sel.Name != "Some" || thenSel.Sel.Name != "Value" {
		return nil
	}
	if r.object(condSel.X) != oObj || r.object(thenSel.X) != oObj {
		return nil
	}
	callExpr, ok := ast.Unparen(initAssign.Rhs[0]).(*ast.CallExpr)
	if !ok || len(callExpr.Args) != 1 {
		return nil
	}
	sel, ok := ast.Unparen(callExpr.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	recvType := r.info.TypeOf(sel.X)
	switch {
	case sel.Sel.Name == "Get" && library(recvType, "List"):
		return &ast.CallExpr{Fun: &ast.SelectorExpr{X: sel.X, Sel: ident("GetOr")}, Args: []ast.Expr{callExpr.Args[0], elseExpr}}
	case sel.Sel.Name == "At" && library(recvType, "Bytes"):
		return &ast.CallExpr{Fun: &ast.SelectorExpr{X: sel.X, Sel: ident("ByteAt")}, Args: []ast.Expr{callExpr.Args[0], elseExpr}}
	}
	return nil
}

func renameIdentObj(node ast.Node, target types.Object, newName string, info *types.Info) {
	ast.Inspect(node, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && info.Uses[id] == target {
			id.Name = newName
		}
		return true
	})
}

// isPureSideEffectFree reports an expression containing only identifiers, literals,
// native Go operators (excluding `/` and `%` which can divide by zero), field selectors,
// and type conversions — never calling functions or trapping.
func (r *refiner) isPureSideEffectFree(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.UnaryExpr:
		return (x.Op == token.SUB || x.Op == token.ADD || x.Op == token.XOR || x.Op == token.NOT) && r.isPureSideEffectFree(x.X)
	case *ast.BinaryExpr:
		if x.Op == token.QUO || x.Op == token.REM {
			return false
		}
		return r.isPureSideEffectFree(x.X) && r.isPureSideEffectFree(x.Y)
	case *ast.SelectorExpr:
		return r.isPureSideEffectFree(x.X)
	case *ast.CallExpr:
		if tv, ok := r.info.Types[ast.Unparen(x.Fun)]; ok && tv.IsType() && len(x.Args) == 1 {
			return r.isPureSideEffectFree(x.Args[0])
		}
	}
	return false
}

// ---- 4. fastDictReads: Dict.Get(k).OrElse(def) -> Dict.GetOr(k, def) after upsert ----

// fastDictReads rewrites remaining standalone `d.Get(k).OrElse(fallback)` calls into
// `d.GetOr(k, fallback)` AFTER `accumulators` and `upsert` have already matched `Get`.
func (r *refiner) fastDictReads(file *ast.File) {
	var rewrite func(e ast.Expr) ast.Expr
	rewrite = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		walkExprChildren(e, rewrite)
		outer, ok := e.(*ast.CallExpr)
		if !ok || len(outer.Args) != 1 {
			return e
		}
		outerSel, ok := ast.Unparen(outer.Fun).(*ast.SelectorExpr)
		if !ok || outerSel.Sel.Name != "OrElse" {
			return e
		}
		inner, ok := ast.Unparen(outerSel.X).(*ast.CallExpr)
		if !ok || len(inner.Args) != 1 {
			return e
		}
		innerSel, ok := ast.Unparen(inner.Fun).(*ast.SelectorExpr)
		if !ok || innerSel.Sel.Name != "Get" || !library(r.info.TypeOf(innerSel.X), "Dict") {
			return e
		}
		r.counts["fast-reads"]++
		return &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: innerSel.X, Sel: ident("GetOr")},
			Args: []ast.Expr{inner.Args[0], outer.Args[0]},
		}
	}
	for _, decl := range file.Decls {
		rewriteNodeExprs(decl, rewrite)
	}
}

// ---- 5. directWrites: lower `x = x.SetOwned(i, v)` / `x.SwapOwned(i, j)` to direct slice writes ----

// directWrites turns self-assignments `x = x.SetOwned(i, v)` (including chained
// `.SetOwned(...).SetOwned(...)`), `x = x.SwapOwned(i, j)` (including conditional
// `if cond { t = x.SwapOwned(i, j) } else { t = x }; x = t`), and `x.UpdateOwned(i, func(w) { return e })`
// across ANY lane of a multi-assignment into direct bounds-checked writes on `x.Items`
// so slice headers stay loop-invariant in registers and avoid method-call/closure overhead.
func (r *refiner) directWrites(file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		// 1. Standalone `return s.UpdateOwned(idx, func(w T) T { return expr })` -> in-place update!
		r.inlineStandaloneUpdateOwned(fn.Body)

		aliasOf := map[types.Object]types.Object{}
		reassigned := map[types.Object]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok && a.Tok != token.DEFINE {
				for _, l := range a.Lhs {
					if o := r.object(l); o != nil {
						reassigned[o] = true
					}
				}
			}
			return true
		})
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				dst, src := r.object(a.Lhs[0]), r.object(a.Rhs[0])
				if dst != nil && src != nil && !reassigned[dst] && library(src.Type(), "List") {
					aliasOf[dst] = src
				}
			}
			return true
		})
		eachListIn(fn.Body, func(list []ast.Stmt) []ast.Stmt {
			// Work on a cloned slice header/backing array so deleting statements never zeroes
			// tail slots of the live AST's b.List while subsequent iterations call walk(fn.Body).
			list = slices.Clone(list)
			for i := 0; i < len(list); i++ {
				// Pattern B: conditional swap before loop update (`quicksort.partition`):
				//   var t1 rt.List[T]
				//   if cond { t1 = a.SwapOwned(idx1, idx2) } else { t1 = a }
				//   ...
				//   a__, ... = t1, ...
				if i+2 < len(list) {
					if advanced := r.lowerConditionalSwap(list, i, aliasOf); advanced != nil {
						list = advanced
						continue
					}
				}
				a, ok := list[i].(*ast.AssignStmt)
				if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != len(a.Rhs) {
					continue
				}
				// Check EVERY lane k in `lhs0, lhs1, ... = rhs0, rhs1, ...`!
				var pre []ast.Stmt
				changed := false
				for k := range a.Lhs {
					lhs, ok := a.Lhs[k].(*ast.Ident)
					if !ok {
						continue
					}
					obj := r.object(lhs)
					if obj == nil || !library(obj.Type(), "List") {
						continue
					}
					ops, recvObj := r.extractOwnedWriteChain(a.Rhs[k])
					if len(ops) == 0 || recvObj == nil {
						continue
					}
					isDirect := recvObj == obj
					isAlias := !isDirect && aliasOf[recvObj] == obj
					if !isDirect && !isAlias {
						continue
					}
					conflict := false
					for j := range a.Rhs {
						if j == k {
							continue
						}
						if r.uses(a.Rhs[j], obj) || (isAlias && r.uses(a.Rhs[j], recvObj)) {
							conflict = true
							break
						}
					}
					for j := range a.Lhs {
						if j == k {
							continue
						}
						if r.object(a.Lhs[j]) == obj {
							conflict = true
							break
						}
					}
					if conflict {
						continue
					}
					targetName := lhs.Name
					for _, op := range ops {
						pre = append(pre, r.emitDirectWriteOp(targetName, op)...)
					}
					a.Rhs[k] = ident(lhs.Name) // becomes self-assign `x = x`, removed by tidy
					changed = true
					r.counts["direct-writes"] += len(ops)
				}
				if changed && len(pre) > 0 {
					list = slices.Insert(list, i, pre...)
					i += len(pre)
				}
			}
			return list
		})
	}
}

type ownedWriteOp struct {
	kind   string // "SetOwned", "SwapOwned", "UpdateOwned"
	arg0   ast.Expr
	arg1   ast.Expr
	uParam *ast.Ident
	uExpr  ast.Expr
}

func (r *refiner) extractOwnedWriteChain(e ast.Expr) ([]ownedWriteOp, types.Object) {
	var rev []ownedWriteOp
	cur := ast.Unparen(e)
	for {
		c, ok := cur.(*ast.CallExpr)
		if !ok || len(c.Args) != 2 {
			break
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok {
			break
		}
		switch sel.Sel.Name {
		case "SetOwned", "SwapOwned":
			rev = append(rev, ownedWriteOp{kind: sel.Sel.Name, arg0: c.Args[0], arg1: c.Args[1]})
			cur = ast.Unparen(sel.X)
		case "UpdateOwned":
			if len(rev) > 0 {
				return nil, nil
			}
			lit, ok := ast.Unparen(c.Args[1]).(*ast.FuncLit)
			if !ok || lit.Body == nil || len(lit.Body.List) != 1 || lit.Type.Params == nil || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 1 {
				return nil, nil
			}
			ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				return nil, nil
			}
			rev = append(rev, ownedWriteOp{kind: "UpdateOwned", arg0: c.Args[0], uParam: lit.Type.Params.List[0].Names[0], uExpr: ret.Results[0]})
			cur = ast.Unparen(sel.X)
		default:
			return nil, nil
		}
	}
	if len(rev) == 0 {
		return nil, nil
	}
	recvObj := r.object(cur)
	if recvObj == nil || !library(recvObj.Type(), "List") {
		return nil, nil
	}
	slices.Reverse(rev)
	return rev, recvObj
}

func (r *refiner) emitDirectWriteOp(targetName string, op ownedWriteOp) []ast.Stmt {
	var pre []ast.Stmt
	itemsExpr := func() ast.Expr { return &ast.SelectorExpr{X: ident(targetName), Sel: ident("Items")} }
	lenItems := func() ast.Expr { return &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{itemsExpr()}} }
	switch op.kind {
	case "SetOwned":
		r.temps++
		idxName := "i__dw" + strconv.Itoa(r.temps)
		valName := "v__dw" + strconv.Itoa(r.temps)
		pre = append(pre, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(idxName), ident(valName)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{op.arg0, op.arg1},
		})
		cond := &ast.BinaryExpr{
			X:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{ident(idxName)}},
			Op: token.LSS,
			Y:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{lenItems()}},
		}
		write := &ast.AssignStmt{
			Lhs: []ast.Expr{&ast.IndexExpr{X: itemsExpr(), Index: ident(idxName)}},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{ident(valName)},
		}
		pre = append(pre, &ast.IfStmt{Cond: cond, Body: &ast.BlockStmt{List: []ast.Stmt{write}}})
	case "SwapOwned":
		r.temps++
		iName := "i__dw" + strconv.Itoa(r.temps)
		jName := "j__dw" + strconv.Itoa(r.temps)
		pre = append(pre, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(iName), ident(jName)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{op.arg0, op.arg1},
		})
		condI := &ast.BinaryExpr{
			X:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{ident(iName)}},
			Op: token.LSS,
			Y:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{lenItems()}},
		}
		condJ := &ast.BinaryExpr{
			X:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{ident(jName)}},
			Op: token.LSS,
			Y:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{lenItems()}},
		}
		swap := &ast.AssignStmt{
			Lhs: []ast.Expr{
				&ast.IndexExpr{X: itemsExpr(), Index: ident(iName)},
				&ast.IndexExpr{X: itemsExpr(), Index: ident(jName)},
			},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{
				&ast.IndexExpr{X: itemsExpr(), Index: ident(jName)},
				&ast.IndexExpr{X: itemsExpr(), Index: ident(iName)},
			},
		}
		pre = append(pre, &ast.IfStmt{
			Cond: &ast.BinaryExpr{X: condI, Op: token.LAND, Y: condJ},
			Body: &ast.BlockStmt{List: []ast.Stmt{swap}},
		})
	case "UpdateOwned":
		r.temps++
		idxName := "i__dw" + strconv.Itoa(r.temps)
		pre = append(pre, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(idxName)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{op.arg0},
		})
		cond := &ast.BinaryExpr{
			X:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{ident(idxName)}},
			Op: token.LSS,
			Y:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{lenItems()}},
		}
		bind := &ast.AssignStmt{
			Lhs: []ast.Expr{ident(op.uParam.Name)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{&ast.IndexExpr{X: itemsExpr(), Index: ident(idxName)}},
		}
		write := &ast.AssignStmt{
			Lhs: []ast.Expr{&ast.IndexExpr{X: itemsExpr(), Index: ident(idxName)}},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{op.uExpr},
		}
		pre = append(pre, &ast.IfStmt{Cond: cond, Body: &ast.BlockStmt{List: []ast.Stmt{bind, write}}})
	}
	return pre
}

func (r *refiner) inlineStandaloneUpdateOwned(body *ast.BlockStmt) {
	eachListIn(body, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i < len(list); i++ {
			ret, ok := list[i].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				continue
			}
			ops, recvObj := r.extractOwnedWriteChain(ret.Results[0])
			if len(ops) != 1 || ops[0].kind != "UpdateOwned" || recvObj == nil {
				continue
			}
			pre := r.emitDirectWriteOp(recvObj.Name(), ops[0])
			ret.Results[0] = ident(recvObj.Name())
			list = slices.Insert(list, i, pre...)
			i += len(pre)
			r.counts["direct-writes"]++
		}
		return list
	})
}

func (r *refiner) lowerConditionalSwap(list []ast.Stmt, i int, aliasOf map[types.Object]types.Object) []ast.Stmt {
	decl, ok := list[i].(*ast.DeclStmt)
	if !ok {
		return nil
	}
	gen, ok := decl.Decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return nil
	}
	vs, ok := gen.Specs[0].(*ast.ValueSpec)
	if !ok || len(vs.Names) != 1 || len(vs.Values) != 0 {
		return nil
	}
	tObj := r.info.Defs[vs.Names[0]]
	if tObj == nil || !library(tObj.Type(), "List") {
		return nil
	}
	ifs, ok := list[i+1].(*ast.IfStmt)
	if !ok || ifs.Init != nil || ifs.Else == nil || len(ifs.Body.List) != 1 {
		return nil
	}
	elseBlk, ok := ifs.Else.(*ast.BlockStmt)
	if !ok || len(elseBlk.List) != 1 {
		return nil
	}
	thenA, ok1 := ifs.Body.List[0].(*ast.AssignStmt)
	elseA, ok2 := elseBlk.List[0].(*ast.AssignStmt)
	if !ok1 || !ok2 || thenA.Tok != token.ASSIGN || elseA.Tok != token.ASSIGN ||
		len(thenA.Lhs) != 1 || len(thenA.Rhs) != 1 || len(elseA.Lhs) != 1 || len(elseA.Rhs) != 1 ||
		r.object(thenA.Lhs[0]) != tObj || r.object(elseA.Lhs[0]) != tObj {
		return nil
	}
	ops, recvObj := r.extractOwnedWriteChain(thenA.Rhs[0])
	if len(ops) != 1 || ops[0].kind != "SwapOwned" || recvObj == nil || r.object(elseA.Rhs[0]) != recvObj {
		return nil
	}
	targetIdx := -1
	laneIdx := -1
	var targetName string
	for j := i + 2; j < len(list); j++ {
		if a, isA := list[j].(*ast.AssignStmt); isA && a.Tok == token.ASSIGN && len(a.Lhs) == len(a.Rhs) {
			for k := range a.Rhs {
				if r.object(a.Rhs[k]) == tObj {
					lhsObj := r.object(a.Lhs[k])
					if lhsObj != nil && (lhsObj == recvObj || aliasOf[recvObj] == lhsObj) {
						targetIdx, laneIdx, targetName = j, k, lhsObj.Name()
					}
					break
				}
			}
			if targetIdx >= 0 {
				for k := range a.Rhs {
					if k != laneIdx && (r.uses(a.Rhs[k], tObj) || r.uses(a.Rhs[k], recvObj)) {
						return nil
					}
				}
				for m := j + 1; m < len(list); m++ {
					if r.uses(list[m], tObj) {
						return nil
					}
				}
				break
			}
		}
		if r.uses(list[j], tObj) || r.uses(list[j], recvObj) {
			return nil
		}
	}
	if targetIdx < 0 {
		return nil
	}
	ifs.Body.List = r.emitDirectWriteOp(targetName, ops[0])
	ifs.Else = nil
	list[targetIdx].(*ast.AssignStmt).Rhs[laneIdx] = ident(targetName)
	list = slices.Delete(list, i, i+1)
	r.counts["direct-writes"]++
	return list
}

// eachListIn visits every statement list under root.
func eachListIn(root ast.Node, f func([]ast.Stmt) []ast.Stmt) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch b := n.(type) {
		case *ast.BlockStmt:
			b.List = f(b.List)
		case *ast.CaseClause:
			b.Body = f(b.Body)
		}
		return true
	})
}

// ---- 4. elideChecks: remove dead rt.Check(ctx__) in non-cancellable programs ----

// cancellableRT is the exact set of lang/rt entrypoints that can construct a cancellable
// rt.Env (verified exhaustively by lang/rt/cancel_test.go).
var cancellableRT = map[string]bool{
	"Both":         true,
	"Fork":         true,
	"Listening":    true,
	"Parallel":     true,
	"Scope":        true,
	"Scoped":       true,
	"Serve":        true,
	"Timeout_":     true,
	"Together":     true,
	"WithListener": true,
	"WithServer":   true,
}

// elideChecks removes `rt.Check(ctx__)` from loops when the whole program never calls
// any cancellable `lang/rt` entrypoint, proving `ctx__.stop` is always `nil`.
func (r *refiner) elideChecks(file *ast.File) {
	cancellable := false
	ast.Inspect(file, func(n ast.Node) bool {
		if cancellable {
			return false
		}
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || !cancellableRT[sel.Sel.Name] {
			return true
		}
		if pkg, ok := r.object(sel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
			cancellable = true
			return false
		}
		// Method call `scope.Fork(...)`
		if sel.Sel.Name == "Fork" && library(r.info.TypeOf(sel.X), "Scope") {
			cancellable = true
			return false
		}
		return true
	})
	if cancellable {
		return
	}
	eachList(file, func(list []ast.Stmt) []ast.Stmt {
		out := list[:0:0]
		for _, s := range list {
			if isRTCheck(r, s) {
				r.counts["check-elided"]++
				continue
			}
			out = append(out, s)
		}
		return out
	})
}

func isRTCheck(r *refiner, s ast.Stmt) bool {
	es, ok := s.(*ast.ExprStmt)
	if !ok {
		return false
	}
	c, ok := es.X.(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Check" {
		return false
	}
	pkg, ok := r.object(sel.X).(*types.PkgName)
	return ok && pkg.Imported().Path() == "lang/rt"
}
