// Fast option-free reads (`Bytes.ByteAt`, `List.GetOr`) and proof-based safe integer
// arithmetic (`safeArith`).
//
// Stage 1 keeps every checked integer operation (`Add`, `Sub`, `Mul`, `ShiftLeft`,
// `ShiftRight`) and wrapping op as an `rt` method call so TypeStrict's trap-on-overflow
// and trap-on-negative-shift guarantees hold unconditionally.
//
// This file runs two sound Stage-2 passes over the type-checked Go AST:
//  1. `fastReads`: rewrites `b.At(i).OrElse(def)` -> `b.ByteAt(i, def)` and
//     `xs.Get(i).OrElse(def)` -> `xs.GetOr(i, def)` to eliminate Option[T] construction
//     in hot parser/scanner/indexing loops. Evaluation order is identical because
//     Stage 1 only emits `.OrElse(def)` for eager, cheap fallback arguments.
//  2. `safeArith`: tracks exact per-type integer intervals `[lo, hi]` across
//     single-assignment locals, widening casts, bitmasks (`x & const`), `ByteAt`,
//     lengths, and path-sensitive branch/early-exit guards (`if i >= limit { return }`).
//     Whenever an operation is mathematically proven unable to overflow (or a shift
//     count is proven within `[0, 64]`), it lowers the `rt` method call to a native
//     Go operator (`+`, `-`, `*`, `<<`, `>>`, `rt.<Size>(x)`).
//
// Soundness invariant: we never rewrite a method call whose operands are ALL Go
// compile-time constants (`tv.Value != nil`), preventing Stage 2 from ever turning a
// runtime trap expression (such as `1 - 1` inside `%` or `U32(0).SubWrapping(1)`)
// into a Go compile-time constant error.
package refine

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"math"
	"math/bits"
	"slices"
	"strconv"
)

// maxLenBound is a sound upper bound for any Go slice, string, or Dict length on 64-bit
// platforms (140 TiB << Go runtime's maxAlloc < 1<<48). Using 1<<47 instead of MaxInt64
// lets safeArith prove `i + k` (k = 1, 2, 3, 4, 64) and `2*i + 1` overflow-free whenever
// `i < xs.Len()` or `i < b.Length()`.
const maxLenBound int64 = 1 << 47

// ---- fastReads: eliminate Option boxing & unnecessary UTF-8 rune scans ----

// fastReads performs local, semantics-preserving expression lowerings:
//   - `opt.Map(func(v T) T { return v })` -> `opt` (identity map elimination)
//   - `b.At(i).OrElse(def)` -> `b.ByteAt(i, def)`
//   - `b.Text().OrElse(def)` -> `b.TextOr(def)`
//   - `xs.Get(i).OrElse(def)` -> `xs.GetOr(i, def)`
//   - `rt.ToInt(x).OrElse(def)` -> `rt.ToIntOr(x, def)`
//   - `rt.ParseInt(s).OrElse(def)` -> `rt.ParseIntOr(s, def)`
//   - `rt.ParseFloat(s).OrElse(def)` -> `rt.ParseFloatOr(s, def)`
//   - `rt.Length(s) == 0` / `!= 0` / `> 0` / `<= 0` -> `len(s) == 0` / ... (0 runes iff 0 bytes)
//   - `rt.Text(x)` with concrete float64/bool -> `rt.FloatText(x)` / `rt.BoolText(x)` (no boxing)
func (r *refiner) fastReads(file *ast.File) {
	var rewrite func(e ast.Expr) ast.Expr
	rewrite = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		walkExprChildren(e, rewrite)

		// `rt.Length(s) == rt.Int(0)` (and `!=`, `>`, `<=`, plus reversed `0 == rt.Length(s)`).
		// A string has 0 Unicode code points if and only if it has 0 UTF-8 bytes, so checking
		// `len(s)` skips `utf8.RuneCountInString` completely.
		if bin, ok := e.(*ast.BinaryExpr); ok {
			if rep := r.emptyLengthCheck(bin); rep != nil {
				r.counts["fast-reads"]++
				return rep
			}
			return e
		}

		outer, ok := e.(*ast.CallExpr)
		if !ok {
			return e
		}
		outerSel, ok := ast.Unparen(outer.Fun).(*ast.SelectorExpr)
		if !ok {
			return e
		}

		// Concrete `rt.Text(float64)` -> `rt.FloatText(...)`, `rt.Text(bool)` -> `rt.BoolText(...)`.
		if outerSel.Sel.Name == "Text" && len(outer.Args) == 1 {
			if pkg, ok := r.object(outerSel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
				if b, ok := r.info.TypeOf(outer.Args[0]).(*types.Basic); ok {
					switch b.Kind() {
					case types.Float64:
						r.counts["fast-reads"]++
						return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("rt"), Sel: ident("FloatText")}, Args: outer.Args}
					case types.Bool:
						r.counts["fast-reads"]++
						return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("rt"), Sel: ident("BoolText")}, Args: outer.Args}
					}
				}
			}
			return e
		}

		// Identity `opt.Map(func(v T) T { return v })` -> `opt`.
		if outerSel.Sel.Name == "Map" && len(outer.Args) == 1 && library(r.info.TypeOf(outerSel.X), "Option") {
			if lit, ok := ast.Unparen(outer.Args[0]).(*ast.FuncLit); ok && r.isIdentityFuncLit(lit) {
				r.counts["fast-reads"]++
				return outerSel.X
			}
			return e
		}

		if outerSel.Sel.Name != "OrElse" || len(outer.Args) != 1 {
			return e
		}
		inner, ok := ast.Unparen(outerSel.X).(*ast.CallExpr)
		if !ok {
			return e
		}
		innerSel, ok := ast.Unparen(inner.Fun).(*ast.SelectorExpr)
		if !ok {
			return e
		}
		recvType := r.info.TypeOf(innerSel.X)
		switch {
		case innerSel.Sel.Name == "At" && len(inner.Args) == 1 && library(recvType, "Bytes"):
			r.counts["fast-reads"]++
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: innerSel.X, Sel: ident("ByteAt")},
				Args: []ast.Expr{inner.Args[0], outer.Args[0]},
			}
		case innerSel.Sel.Name == "Int16At" && len(inner.Args) == 1 && library(recvType, "Bytes"):
			r.counts["fast-reads"]++
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: innerSel.X, Sel: ident("Int16AtOr")},
				Args: []ast.Expr{inner.Args[0], outer.Args[0]},
			}
		case innerSel.Sel.Name == "Int32At" && len(inner.Args) == 1 && library(recvType, "Bytes"):
			r.counts["fast-reads"]++
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: innerSel.X, Sel: ident("Int32AtOr")},
				Args: []ast.Expr{inner.Args[0], outer.Args[0]},
			}
		case innerSel.Sel.Name == "Text" && len(inner.Args) == 0 && library(recvType, "Bytes"):
			r.counts["fast-reads"]++
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: innerSel.X, Sel: ident("TextOr")},
				Args: []ast.Expr{outer.Args[0]},
			}
		case innerSel.Sel.Name == "Get" && len(inner.Args) == 1 && library(recvType, "List"):
			r.counts["fast-reads"]++
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: innerSel.X, Sel: ident("GetOr")},
				Args: []ast.Expr{inner.Args[0], outer.Args[0]},
			}
		case len(inner.Args) == 1:
			if pkg, ok := r.object(innerSel.X).(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
				switch innerSel.Sel.Name {
				case "ToInt":
					r.counts["fast-reads"]++
					return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("rt"), Sel: ident("ToIntOr")}, Args: []ast.Expr{inner.Args[0], outer.Args[0]}}
				case "ParseInt":
					r.counts["fast-reads"]++
					return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("rt"), Sel: ident("ParseIntOr")}, Args: []ast.Expr{inner.Args[0], outer.Args[0]}}
				case "ParseFloat":
					r.counts["fast-reads"]++
					return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("rt"), Sel: ident("ParseFloatOr")}, Args: []ast.Expr{inner.Args[0], outer.Args[0]}}
				}
			}
		}
		return e
	}
	for _, decl := range file.Decls {
		rewriteNodeExprs(decl, rewrite)
	}
}

// fastGetChecks runs after `propagateCopies` so Stage-1 pattern aliases (`e := t1; e.Value`)
// have already collapsed into direct `t1.Value` reads, then lowers `if t := xs.Get(i); t.Some`
// into direct `if uint64(i) < uint64(len(xs.Items))` indexing without copying `Option[T]`.
func (r *refiner) fastGetChecks(file *ast.File) {
	for _, decl := range file.Decls {
		r.fastGetIf(decl)
	}
}

// fastGetIf lowers `if t := xs.Get(i); t.Some { ... t.Value ... } else { ... }` into
// `if uint64(i) < uint64(len(xs.Items)) { ... xs.Items[i] ... } else { ... }` when
// `xs` and `i` are pure identifiers not mutated before the last read of `t`, avoiding
// copying large `Option[T]` structs (e.g. 64B `Edge` in `patriciatrie.startIndex`) and
// letting Go's SSA eliminate bounds checks on `xs.Items[i]`.
func (r *refiner) fastGetIf(root ast.Node) {
	ast.Inspect(root, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok || ifStmt.Init == nil || ifStmt.Body == nil {
			return true
		}
		initA, ok := ifStmt.Init.(*ast.AssignStmt)
		if !ok || initA.Tok != token.DEFINE || len(initA.Lhs) != 1 || len(initA.Rhs) != 1 {
			return true
		}
		tId, ok := initA.Lhs[0].(*ast.Ident)
		if !ok || tId.Name == "_" {
			return true
		}
		tObj := r.info.Defs[tId]
		if tObj == nil {
			return true
		}
		// Match `if t.Some`
		condSel, ok := ast.Unparen(ifStmt.Cond).(*ast.SelectorExpr)
		if !ok || condSel.Sel.Name != "Some" || r.object(condSel.X) != tObj {
			return true
		}
		// Match `xs.Get(idx)` where `xs` is `rt.List[T]` and both `xs`, `idx` are simple idents.
		call, ok := ast.Unparen(initA.Rhs[0]).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		getSel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || getSel.Sel.Name != "Get" || !library(r.info.TypeOf(getSel.X), "List") {
			return true
		}
		xsId, okX := ast.Unparen(getSel.X).(*ast.Ident)
		idxId, okI := ast.Unparen(call.Args[0]).(*ast.Ident)
		if !okX || !okI {
			return true
		}
		xsObj, idxObj := r.object(xsId), r.object(idxId)
		if xsObj == nil || idxObj == nil || xsObj == idxObj {
			return true
		}
		// Collect `_ = t` discards in `Else` (Stage 1 emits `_ = t1` in unused branches until `tidy`).
		var elseDiscards []*ast.AssignStmt
		if ifStmt.Else != nil {
			inElse := false
			walk(ifStmt.Else, func(m ast.Node, parents []ast.Node) {
				if inElse {
					return
				}
				if id, ok := m.(*ast.Ident); ok && r.info.Uses[id] == tObj {
					if len(parents) > 0 {
						if a, okA := parents[len(parents)-1].(*ast.AssignStmt); okA && len(a.Lhs) == 1 && len(a.Rhs) == 1 && blank(a.Lhs[0]) && a.Rhs[0] == id {
							elseDiscards = append(elseDiscards, a)
							return
						}
					}
					inElse = true
				}
			})
			if inElse {
				return true
			}
		}
		// Inspect every statement in `ifStmt.Body`:
		//  - `xs` must not be modified or shadowed anywhere in `ifStmt.Body`.
		//  - Every use of `tObj` must be `t.Value`, a dead `_ = t` discard, or a dead alias
		//    `e := t` (whose only use is `_ = e` after `propagateCopies` replaced `e.Value`).
		//  - `idx` must not be modified/shadowed in or before the last statement referencing `tObj`.
		deadAliasStmts := map[ast.Stmt]bool{}
		deadAliasObjs := map[types.Object]bool{}
		for _, st := range ifStmt.Body.List {
			if a, ok := st.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				if lhs, okL := a.Lhs[0].(*ast.Ident); okL && lhs.Name != "_" && r.object(a.Rhs[0]) == tObj {
					if aObj := r.info.Defs[lhs]; aObj != nil {
						onlyDiscard := true
						var discStmts []ast.Stmt
						walk(ifStmt.Body, func(m ast.Node, parents []ast.Node) {
							if !onlyDiscard {
								return
							}
							if id, ok := m.(*ast.Ident); ok && r.info.Uses[id] == aObj {
								if len(parents) > 0 {
									if da, okDA := parents[len(parents)-1].(*ast.AssignStmt); okDA && len(da.Lhs) == 1 && len(da.Rhs) == 1 && blank(da.Lhs[0]) && da.Rhs[0] == id {
										discStmts = append(discStmts, da)
										return
									}
								}
								onlyDiscard = false
							}
						})
						if onlyDiscard {
							deadAliasStmts[a] = true
							deadAliasObjs[aObj] = true
							for _, ds := range discStmts {
								deadAliasStmts[ds] = true
							}
						}
					}
				}
			}
		}
		lastUseStmt := -1
		unsafe := false
		for si, st := range ifStmt.Body.List {
			if deadAliasStmts[st] {
				continue
			}
			usesT := false
			walk(st, func(m ast.Node, parents []ast.Node) {
				if unsafe {
					return
				}
				switch x := m.(type) {
				case *ast.Ident:
					if r.info.Uses[x] == tObj {
						if len(parents) > 0 {
							if da, okDA := parents[len(parents)-1].(*ast.AssignStmt); okDA && len(da.Lhs) == 1 && len(da.Rhs) == 1 && blank(da.Lhs[0]) && da.Rhs[0] == x {
								deadAliasStmts[da] = true
								return
							}
						}
						usesT = true
						if inside[*ast.FuncLit](parents) || inside[*ast.ForStmt](parents) || inside[*ast.RangeStmt](parents) {
							unsafe = true
							return
						}
						if len(parents) == 0 {
							unsafe = true
							return
						}
						sel, isSel := parents[len(parents)-1].(*ast.SelectorExpr)
						if !isSel || sel.X != x || sel.Sel.Name != "Value" {
							unsafe = true
							return
						}
						// Do not allow taking address of `t.Value` (`&t.Value`) or assigning to `t.Value`.
						if len(parents) >= 2 {
							if u, isU := parents[len(parents)-2].(*ast.UnaryExpr); isU && u.Op == token.AND {
								unsafe = true
								return
							}
							if a, isA := parents[len(parents)-2].(*ast.AssignStmt); isA {
								for _, l := range a.Lhs {
									if l == sel {
										unsafe = true
										return
									}
								}
							}
						}
					} else if def := r.info.Defs[x]; def != nil && !deadAliasObjs[def] && (x.Name == xsId.Name || x.Name == idxId.Name) {
						unsafe = true
					}
				case *ast.AssignStmt:
					for i, l := range x.Lhs {
						o := r.object(l)
						if o == nil {
							continue
						}
						if x.Tok == token.ASSIGN && len(x.Lhs) == len(x.Rhs) && r.object(x.Rhs[i]) == o {
							continue
						}
						if o == xsObj {
							unsafe = true
						}
					}
				case *ast.UnaryExpr:
					if x.Op == token.AND {
						if o := r.object(x.X); o == xsObj || o == idxObj {
							unsafe = true
						}
					}
				}
			})
			if unsafe {
				return true
			}
			if usesT {
				lastUseStmt = si
			}
		}
		if lastUseStmt >= 0 {
			checkNoIdxWrite := func(node ast.Node) {
				if node == nil || unsafe {
					return
				}
				ast.Inspect(node, func(m ast.Node) bool {
					if unsafe {
						return false
					}
					switch x := m.(type) {
					case *ast.AssignStmt:
						for i, l := range x.Lhs {
							o := r.object(l)
							if o == idxObj && !(x.Tok == token.ASSIGN && len(x.Lhs) == len(x.Rhs) && r.object(x.Rhs[i]) == o) {
								unsafe = true
							}
						}
					case *ast.IncDecStmt:
						if r.object(x.X) == idxObj {
							unsafe = true
						}
					}
					return !unsafe
				})
			}
			for si := 0; si <= lastUseStmt; si++ {
				st := ifStmt.Body.List[si]
				if deadAliasStmts[st] {
					continue
				}
				if si == lastUseStmt {
					// If `t` is read only inside `subIf.Cond` (not its Body/Else), mutating `idx`
					// in Body/Else (e.g. TCO `i__ = i__.Add(1)` in `patriciatrie.startIndex`) runs
					// strictly after `xs.Items[idx]` is evaluated.
					if subIf, okIf := st.(*ast.IfStmt); okIf && !r.uses(subIf.Body, tObj) && !r.uses(subIf.Else, tObj) {
						checkNoIdxWrite(subIf.Init)
						checkNoIdxWrite(subIf.Cond)
						continue
					}
				}
				checkNoIdxWrite(st)
			}
		}
		if unsafe {
			return true
		}
		// Remove dead `_ = t` / `e := t` / `_ = e` statements before dropping `t` from Init.
		if len(deadAliasStmts) > 0 {
			out := make([]ast.Stmt, 0, len(ifStmt.Body.List))
			for _, st := range ifStmt.Body.List {
				if !deadAliasStmts[st] {
					out = append(out, st)
				}
			}
			ifStmt.Body.List = out
		}
		if len(elseDiscards) > 0 {
			discSet := map[ast.Stmt]bool{}
			for _, da := range elseDiscards {
				discSet[da] = true
			}
			eachListIn(ifStmt.Else, func(list []ast.Stmt) []ast.Stmt {
				out := make([]ast.Stmt, 0, len(list))
				for _, st := range list {
					if !discSet[st] {
						out = append(out, st)
					}
				}
				return out
			})
		}
		// Rewrite `if t := xs.Get(idx); t.Some` -> `if uint64(idx) < uint64(len(xs.Items))`
		// and replace every `t.Value` in `ifStmt.Body` with `xs.Items[idx]`.
		ifStmt.Init = nil
		ifStmt.Cond = &ast.BinaryExpr{
			X:  &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{ident(idxId.Name)}},
			Op: token.LSS,
			Y: &ast.CallExpr{
				Fun: ident("uint64"),
				Args: []ast.Expr{&ast.CallExpr{
					Fun:  ident("len"),
					Args: []ast.Expr{&ast.SelectorExpr{X: ident(xsId.Name), Sel: ident("Items")}},
				}},
			},
		}
		var repT func(e ast.Expr) ast.Expr
		repT = func(e ast.Expr) ast.Expr {
			if e == nil {
				return nil
			}
			if sel, ok := e.(*ast.SelectorExpr); ok && sel.Sel.Name == "Value" && r.object(sel.X) == tObj {
				return &ast.IndexExpr{
					X:     &ast.SelectorExpr{X: ident(xsId.Name), Sel: ident("Items")},
					Index: ident(idxId.Name),
				}
			}
			walkExprChildren(e, repT)
			return e
		}
		rewriteNodeExprs(ifStmt.Body, repT)
		r.counts["fast-reads"]++
		return true
	})
}

func (r *refiner) isIdentityFuncLit(lit *ast.FuncLit) bool {
	if lit.Body == nil || len(lit.Body.List) != 1 || lit.Type.Params == nil || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 1 {
		return false
	}
	paramObj := r.info.Defs[lit.Type.Params.List[0].Names[0]]
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || paramObj == nil {
		return false
	}
	if r.object(ret.Results[0]) != paramObj {
		return false
	}
	// Ensure return type matches param type (no interface widening).
	if lit.Type.Results == nil || len(lit.Type.Results.List) != 1 {
		return false
	}
	return types.Identical(paramObj.Type(), r.info.TypeOf(lit.Type.Results.List[0].Type))
}

func (r *refiner) emptyLengthCheck(bin *ast.BinaryExpr) ast.Expr {
	isZero := func(e ast.Expr) bool {
		tv, ok := r.info.Types[ast.Unparen(e)]
		if ok && tv.Value != nil && tv.Value.Kind() == constant.Int {
			v, ok := constant.Int64Val(tv.Value)
			return ok && v == 0
		}
		return false
	}
	rtLengthArg := func(e ast.Expr) ast.Expr {
		c, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok || len(c.Args) != 1 {
			return nil
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Length" {
			return nil
		}
		pkg, ok := r.object(sel.X).(*types.PkgName)
		if !ok || pkg.Imported().Path() != "lang/rt" {
			return nil
		}
		return c.Args[0]
	}
	zeroLit := &ast.BasicLit{Kind: token.INT, Value: "0"}
	if s := rtLengthArg(bin.X); s != nil && isZero(bin.Y) {
		switch bin.Op {
		case token.EQL, token.NEQ, token.GTR, token.LEQ:
			return &ast.BinaryExpr{X: &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{s}}, Op: bin.Op, Y: zeroLit}
		}
	}
	if s := rtLengthArg(bin.Y); s != nil && isZero(bin.X) {
		switch bin.Op {
		case token.EQL, token.NEQ, token.LSS, token.GEQ:
			return &ast.BinaryExpr{X: zeroLit, Op: bin.Op, Y: &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{s}}}
		}
	}
	return nil
}

// ---- safeArith: interval + path-guard arithmetic lowering ----

// intSpec describes one of the 8 lang/rt fixed-width integer types.
type intSpec struct {
	name     string
	unsigned bool
	sMin     int64
	sMax     int64
	uMax     uint64
}

var intSpecs = map[string]intSpec{
	"Int": {name: "Int", sMin: math.MinInt64, sMax: math.MaxInt64},
	"I8":  {name: "I8", sMin: math.MinInt8, sMax: math.MaxInt8},
	"I16": {name: "I16", sMin: math.MinInt16, sMax: math.MaxInt16},
	"I32": {name: "I32", sMin: math.MinInt32, sMax: math.MaxInt32},
	"U8":  {name: "U8", unsigned: true, uMax: math.MaxUint8},
	"U16": {name: "U16", unsigned: true, uMax: math.MaxUint16},
	"U32": {name: "U32", unsigned: true, uMax: math.MaxUint32},
	"U64": {name: "U64", unsigned: true, uMax: math.MaxUint64},
}

// convTarget maps a runtime integer conversion method name to its Go type name.
var convTarget = map[string]string{
	"ToByte": "U8", "ToU16": "U16", "ToU32": "U32", "ToU64": "U64",
	"ToI8": "I8", "ToI16": "I16", "ToI32": "I32", "ToInt": "Int", "Widen": "Int",
}

// intSpecOf returns the intSpec if t is one of lang/rt's 8 integer types.
func intSpecOf(t types.Type) (intSpec, bool) {
	if t == nil {
		return intSpec{}, false
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "lang/rt" {
		return intSpec{}, false
	}
	spec, ok := intSpecs[named.Obj().Name()]
	return spec, ok
}

// intInterval holds proven inclusive value bounds for an expression of a known intSpec.
// For signed specs, [sLo, sHi] is valid within [spec.sMin, spec.sMax].
// For unsigned specs, [uLo, uHi] is valid within [0, spec.uMax].
type intInterval struct {
	spec intSpec
	sLo  int64
	sHi  int64
	uLo  uint64
	uHi  uint64
}

// fullInterval returns the widest possible interval for spec.
func fullInterval(spec intSpec) intInterval {
	if spec.unsigned {
		return intInterval{spec: spec, uLo: 0, uHi: spec.uMax}
	}
	return intInterval{spec: spec, sLo: spec.sMin, sHi: spec.sMax}
}

// intersect tightens a with b; returns (result, nonempty).
func (a intInterval) intersect(b intInterval) (intInterval, bool) {
	if a.spec.name != b.spec.name {
		return a, true
	}
	if a.spec.unsigned {
		lo := max(a.uLo, b.uLo)
		hi := min(a.uHi, b.uHi)
		if lo > hi {
			return a, false
		}
		return intInterval{spec: a.spec, uLo: lo, uHi: hi}, true
	}
	lo := max(a.sLo, b.sLo)
	hi := min(a.sHi, b.sHi)
	if lo > hi {
		return a, false
	}
	return intInterval{spec: a.spec, sLo: lo, sHi: hi}, true
}

// exact signed arithmetic range checks (never wrap).
func sAddFits(a, b, minT, maxT int64) (int64, bool) {
	s := a + b
	if (a^s)&(b^s) < 0 || s < minT || s > maxT {
		return 0, false
	}
	return s, true
}

func sSubFits(a, b, minT, maxT int64) (int64, bool) {
	d := a - b
	if (a^b)&(a^d) < 0 || d < minT || d > maxT {
		return 0, false
	}
	return d, true
}

func sMulFits(a, b, minT, maxT int64) (int64, bool) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	hi -= uint64(a>>63)&uint64(b) + uint64(b>>63)&uint64(a)
	if int64(hi) != int64(lo)>>63 {
		return 0, false
	}
	v := int64(lo)
	if v < minT || v > maxT {
		return 0, false
	}
	return v, true
}

// addRange returns the exact interval of a + b if guaranteed not to overflow spec.
func addRange(a, b intInterval) (intInterval, bool) {
	s := a.spec
	if s.unsigned {
		if a.uHi > s.uMax-b.uHi {
			return intInterval{}, false
		}
		return intInterval{spec: s, uLo: a.uLo + b.uLo, uHi: a.uHi + b.uHi}, true
	}
	lo, ok1 := sAddFits(a.sLo, b.sLo, s.sMin, s.sMax)
	hi, ok2 := sAddFits(a.sHi, b.sHi, s.sMin, s.sMax)
	if !ok1 || !ok2 {
		return intInterval{}, false
	}
	return intInterval{spec: s, sLo: lo, sHi: hi}, true
}

// subRange returns the exact interval of a - b if guaranteed not to overflow spec.
func subRange(a, b intInterval) (intInterval, bool) {
	s := a.spec
	if s.unsigned {
		if a.uLo < b.uHi {
			return intInterval{}, false
		}
		return intInterval{spec: s, uLo: a.uLo - b.uHi, uHi: a.uHi - b.uLo}, true
	}
	lo, ok1 := sSubFits(a.sLo, b.sHi, s.sMin, s.sMax)
	hi, ok2 := sSubFits(a.sHi, b.sLo, s.sMin, s.sMax)
	if !ok1 || !ok2 {
		return intInterval{}, false
	}
	return intInterval{spec: s, sLo: lo, sHi: hi}, true
}

// mulRange returns the exact interval of a * b if guaranteed not to overflow spec.
func mulRange(a, b intInterval) (intInterval, bool) {
	s := a.spec
	if s.unsigned {
		hi, lo := bits.Mul64(a.uHi, b.uHi)
		if hi != 0 || lo > s.uMax {
			return intInterval{}, false
		}
		_, minP := bits.Mul64(a.uLo, b.uLo)
		return intInterval{spec: s, uLo: minP, uHi: lo}, true
	}
	corners := [4][2]int64{
		{a.sLo, b.sLo}, {a.sLo, b.sHi},
		{a.sHi, b.sLo}, {a.sHi, b.sHi},
	}
	var lo, hi int64
	for i, c := range corners {
		v, ok := sMulFits(c[0], c[1], s.sMin, s.sMax)
		if !ok {
			return intInterval{}, false
		}
		if i == 0 || v < lo {
			lo = v
		}
		if i == 0 || v > hi {
			hi = v
		}
	}
	return intInterval{spec: s, sLo: lo, sHi: hi}, true
}

// accDelta records that a pure top-level function `fn(..., acc, ...)` returns `acc + d`
// where `minD <= d <= maxD` (unless an inner checked Add traps on overflow).
// Used by `inferBoundedLoopCounters` to bound nested 2D loop accumulators (`bitops`).
type accDelta struct {
	paramIdx int
	minD     int64
	maxD     int64
}

// arithState holds per-function mutable-address/environment state for safeArith.
type arithState struct {
	r            *refiner
	addressed    map[types.Object]bool                    // variables whose address is taken (`&x`): never tracked
	computed     map[ast.Expr]intInterval                 // intervals & types for freshly synthesized AST nodes
	loopSticky   map[types.Object]intInterval             // monotonic param bounds proven to hold on every loop turn
	retBounds    map[types.Object]intInterval             // proven return-value intervals for pure top-level int helpers
	retDelta     map[types.Object]accDelta                // proven additive accumulator deltas `fn(..., p) == p + [minD, maxD]`
	fieldBounds  map[*types.Struct]map[string]intInterval // proven immutable struct field bounds (e.g. `Cut.At >= 0`)
	nonNegParams map[types.Object]bool                    // GFP-proven always-non-negative `rt.Int` params (even across modAny TCO loops)
}

type rangeEnv map[types.Object]intInterval

// cloneEnv copies an interval environment for a branch.
func cloneEnv(env rangeEnv) rangeEnv {
	return maps.Clone(env)
}

// prepareWholeProgramBounds runs the shared interprocedural range analyses used by both
// `safeArith` and `fastIndex`:
//  1. Optimistic GFP non-negative struct-field inference (`Cut.At >= 0` in `quicksort`).
//  2. Parameter bound inference -> return interval & additive accumulator delta inference ->
//     second parameter bound round so nested 2D loop accumulators (`bitops`) converge.
func (st *arithState) prepareWholeProgramBounds(file *ast.File) (map[*ast.FuncDecl]rangeEnv, map[*ast.FuncDecl]map[types.Object]intInterval) {
	st.inferNonNegStructFields(file)
	paramBounds, sticky := st.inferParamBounds(file)
	st.inferReturnBounds(file, paramBounds, sticky)
	if len(st.retBounds) > 0 || len(st.retDelta) > 0 {
		paramBounds, sticky = st.inferParamBounds(file)
		st.inferReturnBounds(file, paramBounds, sticky)
	}
	return paramBounds, sticky
}

// safeArith runs whole-program parameter bound inference followed by path-sensitive
// integer range analysis, lowering proven-safe rt integer calls to native Go operators.
func (r *refiner) safeArith(file *ast.File) {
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
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			env := rangeEnv{}
			if initEnv, ok := paramBounds[fn]; ok {
				maps.Copy(env, initEnv)
			}
			st.loopSticky = sticky[fn]
			st.walkStmts(fn.Body.List, env)
		}
	}
}

// paramMod classifies how a function mutates one of its own integer parameters.
type paramMod int

const (
	modNone paramMod = iota // never assigned inside fn (loop-invariant parameter)
	modInc                  // only self-assigned or incremented via checked Add(k >= 0)
	modDec                  // only self-assigned or decremented via checked Sub(k >= 0)
	modAny                  // arbitrary mutation: no interprocedural bound
)

// unionInterval returns the smallest interval enclosing both a and b.
func unionInterval(a, b intInterval) intInterval {
	if a.spec.unsigned {
		return intInterval{spec: a.spec, uLo: min(a.uLo, b.uLo), uHi: max(a.uHi, b.uHi)}
	}
	return intInterval{spec: a.spec, sLo: min(a.sLo, b.sLo), sHi: max(a.sHi, b.sHi)}
}

// inferParamBounds computes sound entry intervals for integer parameters of top-level
// functions that are never taken as function values:
//   - Loop-invariant params (`modNone`) receive the union of all call-site argument intervals.
//   - Monotonic-increasing params (`modInc`, only updated by checked `Add(k >= 0)`) can
//     never drop below the minimum call-site lower bound because checked Add traps on wrap.
//   - Monotonic-decreasing params (`modDec`, only updated by checked `Sub(k >= 0)`) can
//     never rise above the maximum call-site upper bound because checked Sub traps on wrap.
func (st *arithState) inferParamBounds(file *ast.File) (map[*ast.FuncDecl]rangeEnv, map[*ast.FuncDecl]map[types.Object]intInterval) {
	byObj := map[types.Object]*ast.FuncDecl{}
	paramsOf := map[*ast.FuncDecl][]types.Object{}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Name.Name == "main" || fn.Name.Name == "init" {
			continue
		}
		fnObj := st.r.info.Defs[fn.Name]
		if fnObj == nil {
			continue
		}
		byObj[fnObj] = fn
		for _, field := range fn.Type.Params.List {
			if len(field.Names) == 0 {
				paramsOf[fn] = append(paramsOf[fn], nil)
			}
			for _, name := range field.Names {
				paramsOf[fn] = append(paramsOf[fn], st.r.info.Defs[name])
			}
		}
	}
	// Functions referenced as values (not as direct call targets) have unknown callers.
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
	opaque := map[*ast.FuncDecl]bool{}
	for id, obj := range st.r.info.Uses {
		if fn := byObj[obj]; fn != nil && !calledIdent[id] {
			opaque[fn] = true
		}
	}

	// Track which top-level functions directly call themselves (non-TCO recursion).
	selfRec := map[*ast.FuncDecl]bool{}
	for fnObj, fn := range byObj {
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && st.r.object(c.Fun) == fnObj {
				selfRec[fn] = true
				return false
			}
			return true
		})
	}

	// Classify each integer parameter's mutation behavior inside its own function.
	mods := map[types.Object]paramMod{}
	shiftInc := map[types.Object]bool{} // `p = p << k` (k >= 1): monotonic iff entry >= 1
	for _, fn := range byObj {
		if opaque[fn] {
			continue
		}
		// Track single-step copies `pLocal := p` (e.g. `i := i__`) so `i__ = i.Add(1)` counts as modInc.
		aliasOf := map[types.Object]types.Object{}
		paramSet := map[types.Object]bool{}
		for _, p := range paramsOf[fn] {
			if p != nil {
				if _, ok := st.trackable(p); ok {
					paramSet[p] = true
					mods[p] = modNone
				}
			}
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				if src := st.r.object(a.Rhs[0]); paramSet[src] {
					if dst := st.r.object(a.Lhs[0]); dst != nil {
						aliasOf[dst] = src
					}
				}
			}
			return true
		})
		isSelf := func(e ast.Expr, p types.Object) bool {
			o := st.r.object(e)
			return o == p || aliasOf[o] == p
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.IncDecStmt:
				if o := st.r.object(x.X); paramSet[o] {
					mods[o] = modAny
				}
			case *ast.AssignStmt:
				if x.Tok == token.DEFINE {
					return true
				}
				for i, l := range x.Lhs {
					o := st.r.object(l)
					if !paramSet[o] {
						continue
					}
					if len(x.Lhs) != len(x.Rhs) {
						mods[o] = modAny
						continue
					}
					rhs := ast.Unparen(x.Rhs[i])
					if isSelf(rhs, o) {
						continue // self-assignment `p = p` does not change p
					}
					nextMod := modAny
					if c, ok := rhs.(*ast.CallExpr); ok && len(c.Args) == 1 {
						if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && isSelf(sel.X, o) {
							s, _, neg, okK := st.constInt(c.Args[0])
							if okK && !neg {
								if sel.Sel.Name == "Add" && s >= 0 {
									nextMod = modInc
								} else if sel.Sel.Name == "Sub" && s >= 0 {
									nextMod = modDec
								} else if sel.Sel.Name == "ShiftLeft" && s >= 1 && s <= 62 {
									nextMod = modInc
									shiftInc[o] = true
								}
							}
						}
					} else if bin, ok := rhs.(*ast.BinaryExpr); ok && isSelf(bin.X, o) {
						s, _, neg, okK := st.constInt(bin.Y)
						if okK && !neg {
							if bin.Op == token.ADD && s >= 0 {
								nextMod = modInc
							} else if bin.Op == token.SUB && s >= 0 {
								nextMod = modDec
							} else if bin.Op == token.SHL && s >= 1 && s <= 62 {
								nextMod = modInc
								shiftInc[o] = true
							}
						}
					}
					if mods[o] == modNone {
						mods[o] = nextMod
					} else if mods[o] != nextMod {
						mods[o] = modAny
					}
				}
			}
			return true
		})
	}

	result := map[*ast.FuncDecl]rangeEnv{}
	sticky := map[*ast.FuncDecl]map[types.Object]intInterval{}
	for _, fn := range byObj {
		result[fn] = rangeEnv{}
		sticky[fn] = map[types.Object]intInterval{}
	}

	// Exclude unreachable dead functions (such as unused mutual-TCO entry wrappers like
	// `quicksort.sortAround`) so their unconstrained parameters never poison live callers.
	reachable := st.reachableFuncs(file, byObj, opaque)

	for round := 0; round < 3; round++ {
		joined := map[*ast.FuncDecl]map[types.Object]intInterval{}
		seenCall := map[*ast.FuncDecl]bool{}
		for _, d := range file.Decls {
			caller, ok := d.(*ast.FuncDecl)
			if !ok || caller.Body == nil {
				continue
			}
			if callerObj := st.r.info.Defs[caller.Name]; callerObj != nil && byObj[callerObj] != nil && !reachable[caller] {
				continue
			}
			env := rangeEnv{}
			if cur, ok := result[caller]; ok {
				maps.Copy(env, cur)
			}
			st.collectCallIntervals(caller, caller.Body.List, env, sticky[caller], byObj, opaque, paramsOf, joined, seenCall)
		}
		changed := false
		for fn, fnParams := range paramsOf {
			if opaque[fn] || !seenCall[fn] {
				continue
			}
			nextEnv := rangeEnv{}
			nextSticky := map[types.Object]intInterval{}
			for _, p := range fnParams {
				if p == nil {
					continue
				}
				spec, ok := st.trackable(p)
				if !ok {
					continue
				}
				m := mods[p]
				iv, has := joined[fn][p]
				if !has {
					continue
				}
				if m == modAny {
					// Entry interval is still valid BEFORE any loop in non-self-recursive functions,
					// allowing `inferBoundedLoopCounters` to prove trip-count & inductive loop bounds.
					if !selfRec[fn] {
						nextEnv[p] = iv
					}
					continue
				}
				switch m {
				case modNone:
					nextEnv[p] = iv
					nextSticky[p] = iv
				case modInc:
					if shiftInc[p] && (spec.unsigned || iv.sLo < 1) {
						if !selfRec[fn] {
							nextEnv[p] = iv
						}
						continue
					}
					var bound intInterval
					if spec.unsigned {
						bound = intInterval{spec: spec, uLo: iv.uLo, uHi: spec.uMax}
					} else {
						bound = intInterval{spec: spec, sLo: iv.sLo, sHi: spec.sMax}
					}
					nextEnv[p] = iv
					nextSticky[p] = bound
				case modDec:
					var bound intInterval
					if spec.unsigned {
						bound = intInterval{spec: spec, uLo: 0, uHi: iv.uHi}
					} else {
						bound = intInterval{spec: spec, sLo: spec.sMin, sHi: iv.sHi}
					}
					nextEnv[p] = iv
					nextSticky[p] = bound
				}
			}
			if !maps.Equal(result[fn], nextEnv) {
				result[fn] = nextEnv
				sticky[fn] = nextSticky
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	// Merge GFP-proven always-non-negative params (`nonNegParams`, e.g. `quicksort.partition`
	// `i__`, `store__` across mutual-TCO `modAny` loops) into both `result` and `sticky`!
	if len(st.nonNegParams) > 0 {
		int64Spec := intSpecs["Int"]
		nn := intInterval{spec: int64Spec, sLo: 0, sHi: int64Spec.sMax}
		for fn, fnParams := range paramsOf {
			for _, p := range fnParams {
				if p == nil || !st.nonNegParams[p] {
					continue
				}
				if cur, has := result[fn][p]; has {
					if inter, okI := cur.intersect(nn); okI {
						result[fn][p] = inter
					}
				} else {
					result[fn][p] = nn
				}
				if cur, has := sticky[fn][p]; has {
					if inter, okI := cur.intersect(nn); okI {
						sticky[fn][p] = inter
					}
				} else {
					sticky[fn][p] = nn
				}
			}
		}
	}
	return result, sticky
}

// collectCallIntervals walks a caller's statements forward (read-only, no AST mutation)
// to record argument intervals at every direct call site under active branch guards.
func (st *arithState) collectCallIntervals(
	caller *ast.FuncDecl,
	list []ast.Stmt,
	env rangeEnv,
	sticky map[types.Object]intInterval,
	byObj map[types.Object]*ast.FuncDecl,
	opaque map[*ast.FuncDecl]bool,
	paramsOf map[*ast.FuncDecl][]types.Object,
	joined map[*ast.FuncDecl]map[types.Object]intInterval,
	seenCall map[*ast.FuncDecl]bool,
) {
	scanExpr := func(e ast.Expr, curEnv rangeEnv) {
		if e == nil {
			return
		}
		ast.Inspect(e, func(n ast.Node) bool {
			if lit, ok := n.(*ast.FuncLit); ok {
				st.collectCallIntervals(caller, lit.Body.List, rangeEnv{}, nil, byObj, opaque, paramsOf, joined, seenCall)
				return false
			}
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fun := ast.Unparen(c.Fun)
			if ix, ok := fun.(*ast.IndexExpr); ok {
				fun = ix.X
			} else if ix, ok := fun.(*ast.IndexListExpr); ok {
				fun = ix.X
			}
			id, ok := fun.(*ast.Ident)
			if !ok {
				return true
			}
			callee := byObj[st.r.info.Uses[id]]
			if callee == nil || opaque[callee] {
				return true
			}
			seenCall[callee] = true
			if joined[callee] == nil {
				joined[callee] = map[types.Object]intInterval{}
			}
			fnParams := paramsOf[callee]
			for i, arg := range c.Args {
				if i >= len(fnParams) || fnParams[i] == nil {
					continue
				}
				p := fnParams[i]
				spec, ok := st.trackable(p)
				if !ok {
					continue
				}
				// Ignore direct self-pass `callee(..., p, ...)` inside callee itself.
				if callee == caller && st.r.object(arg) == p {
					continue
				}
				iv, okIv := st.intervalOf(arg, curEnv)
				if !okIv || iv.spec.name != spec.name {
					iv = fullInterval(spec)
				}
				if prev, exists := joined[callee][p]; exists {
					joined[callee][p] = unionInterval(prev, iv)
				} else {
					joined[callee][p] = iv
				}
			}
			return true
		})
	}
	for _, s := range list {
		switch x := s.(type) {
		case *ast.BlockStmt:
			st.collectCallIntervals(caller, x.List, env, sticky, byObj, opaque, paramsOf, joined, seenCall)
		case *ast.LabeledStmt:
			st.collectCallIntervals(caller, []ast.Stmt{x.Stmt}, env, sticky, byObj, opaque, paramsOf, joined, seenCall)
		case *ast.ExprStmt:
			scanExpr(x.X, env)
		case *ast.ReturnStmt:
			for _, r := range x.Results {
				scanExpr(r, env)
			}
		case *ast.AssignStmt:
			for _, r := range x.Rhs {
				scanExpr(r, env)
			}
			if len(x.Lhs) == len(x.Rhs) {
				for i, l := range x.Lhs {
					if o := st.r.object(l); o != nil {
						if _, ok := st.trackable(o); ok {
							if iv, ok := st.intervalOf(x.Rhs[i], env); ok {
								env[o] = iv
							} else {
								delete(env, o)
							}
						}
					}
				}
			} else {
				for _, l := range x.Lhs {
					if o := st.r.object(l); o != nil {
						delete(env, o)
					}
				}
			}
		case *ast.IfStmt:
			if x.Init != nil {
				st.collectCallIntervals(caller, []ast.Stmt{x.Init}, env, sticky, byObj, opaque, paramsOf, joined, seenCall)
			}
			scanExpr(x.Cond, env)
			thenEnv := cloneEnv(env)
			st.applyCond(x.Cond, true, thenEnv)
			st.collectCallIntervals(caller, x.Body.List, thenEnv, sticky, byObj, opaque, paramsOf, joined, seenCall)
			elseEnv := cloneEnv(env)
			st.applyCond(x.Cond, false, elseEnv)
			elseLeaves := false
			if x.Else != nil {
				st.collectCallIntervals(caller, []ast.Stmt{x.Else}, elseEnv, sticky, byObj, opaque, paramsOf, joined, seenCall)
				if eb, ok := x.Else.(*ast.BlockStmt); ok {
					elseLeaves = leaves(eb)
				}
			}
			thenLeaves := leaves(x.Body)
			switch {
			case thenLeaves && !elseLeaves:
				clear(env)
				maps.Copy(env, elseEnv)
			case !thenLeaves && elseLeaves:
				clear(env)
				maps.Copy(env, thenEnv)
			default:
				for v := range st.modifiedVars(x.Body) {
					delete(env, v)
				}
				if x.Else != nil {
					for v := range st.modifiedVars(x.Else) {
						delete(env, v)
					}
				}
			}
		case *ast.ForStmt:
			if x.Init != nil {
				st.collectCallIntervals(caller, []ast.Stmt{x.Init}, env, sticky, byObj, opaque, paramsOf, joined, seenCall)
			}
			entryEnv := cloneEnv(env)
			mod := st.modifiedVars(x.Body)
			if x.Post != nil {
				for v := range st.modifiedVars(x.Post) {
					mod[v] = true
				}
			}
			for v := range mod {
				if bound, ok := sticky[v]; ok {
					env[v] = bound
				} else {
					delete(env, v)
				}
			}
			st.inferBoundedLoopCounters(x, entryEnv, env)
			if x.Cond != nil {
				scanExpr(x.Cond, env)
			}
			bodyEnv := cloneEnv(env)
			if x.Cond != nil {
				st.applyCond(x.Cond, true, bodyEnv)
			}
			st.collectCallIntervals(caller, x.Body.List, bodyEnv, sticky, byObj, opaque, paramsOf, joined, seenCall)
		case *ast.RangeStmt:
			scanExpr(x.X, env)
			for v := range st.modifiedVars(x.Body) {
				delete(env, v)
			}
			st.collectCallIntervals(caller, x.Body.List, cloneEnv(env), sticky, byObj, opaque, paramsOf, joined, seenCall)
		case *ast.SwitchStmt:
			if x.Tag != nil {
				scanExpr(x.Tag, env)
			}
			for _, c := range x.Body.List {
				st.collectCallIntervals(caller, c.(*ast.CaseClause).Body, cloneEnv(env), sticky, byObj, opaque, paramsOf, joined, seenCall)
			}
			for v := range st.modifiedVars(x.Body) {
				delete(env, v)
			}
		case *ast.TypeSwitchStmt:
			for _, c := range x.Body.List {
				st.collectCallIntervals(caller, c.(*ast.CaseClause).Body, cloneEnv(env), sticky, byObj, opaque, paramsOf, joined, seenCall)
			}
			for v := range st.modifiedVars(x.Body) {
				delete(env, v)
			}
		}
	}
}

// isConst reports whether e is a Go compile-time constant according to go/types.
func (st *arithState) isConst(e ast.Expr) bool {
	if tv, ok := st.r.info.Types[ast.Unparen(e)]; ok && tv.Value != nil {
		return true
	}
	return false
}

// constInt extracts an integer constant value from e using go/types constant info.
func (st *arithState) constInt(e ast.Expr) (int64, uint64, bool, bool) {
	tv, ok := st.r.info.Types[ast.Unparen(e)]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, 0, false, false
	}
	if s, ok := constant.Int64Val(tv.Value); ok {
		return s, uint64(s), s < 0, true
	}
	if u, ok := constant.Uint64Val(tv.Value); ok {
		return 0, u, false, true
	}
	return 0, 0, false, false
}

// trackable reports whether o is a local integer variable safe to track in rangeEnv.
func (st *arithState) trackable(o types.Object) (intSpec, bool) {
	v, ok := o.(*types.Var)
	if !ok || v.IsField() || v.Parent() == nil || st.addressed[v] {
		return intSpec{}, false
	}
	if v.Pkg() != nil && v.Parent() == v.Pkg().Scope() {
		return intSpec{}, false // package global: could be mutated across calls
	}
	return intSpecOf(v.Type())
}

// modifiedVars collects all variables assigned or incremented inside root.
func (st *arithState) modifiedVars(root ast.Node) map[types.Object]bool {
	mod := map[types.Object]bool{}
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE {
				for _, l := range x.Lhs {
					if o := st.r.object(l); o != nil {
						mod[o] = true
					}
				}
			}
		case *ast.IncDecStmt:
			if o := st.r.object(x.X); o != nil {
				mod[o] = true
			}
		}
		return true
	})
	return mod
}

// specOf returns the intSpec of e, falling back to st.computed for AST nodes synthesized
// earlier in the same bottom-up pass (which are not present in go/types' Info.Types).
func (st *arithState) specOf(e ast.Expr) (intSpec, bool) {
	u := ast.Unparen(e)
	if iv, ok := st.computed[u]; ok {
		return iv.spec, true
	}
	return intSpecOf(st.r.info.TypeOf(u))
}

// intervalOf computes a sound interval for expression e under env (after children are rewritten).
func (st *arithState) intervalOf(e ast.Expr, env rangeEnv) (intInterval, bool) {
	e = ast.Unparen(e)
	if iv, ok := st.computed[e]; ok {
		return iv, true
	}
	t := st.r.info.TypeOf(e)
	spec, ok := intSpecOf(t)
	if !ok {
		return intInterval{}, false
	}
	// Exact compile-time constant
	if s, u, neg, ok := st.constInt(e); ok {
		if spec.unsigned {
			if !neg && u <= spec.uMax {
				return intInterval{spec: spec, uLo: u, uHi: u}, true
			}
		} else if !neg || s >= spec.sMin {
			if s >= spec.sMin && s <= spec.sMax {
				return intInterval{spec: spec, sLo: s, sHi: s}, true
			}
		}
	}
	switch x := e.(type) {
	case *ast.StarExpr:
		// `*new(T)` (emitted by mutual-TCO wrappers for inactive branch params) is exact 0.
		if nc, okC := ast.Unparen(x.X).(*ast.CallExpr); okC && len(nc.Args) == 1 {
			if nid, okId := ast.Unparen(nc.Fun).(*ast.Ident); okId && nid.Name == "new" {
				if _, isB := st.r.info.Uses[nid].(*types.Builtin); isB {
					if spec.unsigned {
						return intInterval{spec: spec, uLo: 0, uHi: 0}, true
					}
					return intInterval{spec: spec, sLo: 0, sHi: 0}, true
				}
			}
		}
		return fullInterval(spec), true

	case *ast.Ident:
		if o := st.r.info.Uses[x]; o != nil {
			if iv, found := env[o]; found && iv.spec.name == spec.name {
				return iv, true
			}
		}
		return fullInterval(spec), true

	case *ast.SelectorExpr:
		if st.fieldBounds != nil {
			if recvT := st.r.info.TypeOf(x.X); recvT != nil {
				u := recvT.Underlying()
				if ptr, isPtr := u.(*types.Pointer); isPtr {
					u = ptr.Elem().Underlying()
				}
				if sTyp, isStruct := u.(*types.Struct); isStruct {
					if fm := st.fieldBounds[sTyp]; fm != nil {
						if fb, found := fm[x.Sel.Name]; found && fb.spec.name == spec.name {
							return fb, true
						}
					}
				}
			}
		}
		return fullInterval(spec), true

	case *ast.BinaryExpr:
		a, okA := st.intervalOf(x.X, env)
		b, okB := st.intervalOf(x.Y, env)
		switch x.Op {
		case token.AND:
			// x & k where k >= 0 yields [0, k] (bitwise AND cannot set bits above k or sign bit).
			if spec.unsigned && okA && okB {
				return intInterval{spec: spec, uLo: 0, uHi: min(a.uHi, b.uHi)}, true
			}
			if !spec.unsigned {
				var hi int64 = spec.sMax
				foundNonNeg := false
				if okA && a.sLo >= 0 {
					hi = min(hi, a.sHi)
					foundNonNeg = true
				}
				if okB && b.sLo >= 0 {
					hi = min(hi, b.sHi)
					foundNonNeg = true
				}
				if foundNonNeg {
					return intInterval{spec: spec, sLo: 0, sHi: hi}, true
				}
			}
		case token.SHR:
			// Right-shift of a non-negative value by a known shift count narrows its upper bound.
			if okA {
				if ks, _, neg, okK := st.constInt(x.Y); okK && !neg {
					shift := uint(min(ks, 64))
					if spec.unsigned {
						return intInterval{spec: spec, uLo: a.uLo >> shift, uHi: a.uHi >> shift}, true
					}
					if a.sLo >= 0 {
						return intInterval{spec: spec, sLo: a.sLo >> shift, sHi: a.sHi >> shift}, true
					}
				}
			}
		case token.ADD:
			if okA && okB {
				if out, fits := addRange(a, b); fits {
					return out, true
				}
			}
		case token.SUB:
			if okA && okB {
				if out, fits := subRange(a, b); fits {
					return out, true
				}
			}
		case token.MUL:
			if okA && okB {
				if out, fits := mulRange(a, b); fits {
					return out, true
				}
			}
		case token.REM:
			if spec.unsigned && okB && b.uLo > 0 {
				return intInterval{spec: spec, uLo: 0, uHi: b.uHi - 1}, true
			}
			if !spec.unsigned && okB && b.sLo > 0 {
				hi := b.sHi - 1
				if okA && a.sLo >= 0 {
					return intInterval{spec: spec, sLo: 0, sHi: hi}, true
				}
				return intInterval{spec: spec, sLo: -hi, sHi: hi}, true
			}
		case token.QUO:
			if !spec.unsigned && okA && a.sLo >= 0 && okB && b.sLo >= 1 {
				return intInterval{spec: spec, sLo: a.sLo / b.sHi, sHi: a.sHi / b.sLo}, true
			}
		case token.SHL:
			if !spec.unsigned && okA && a.sLo >= 0 && okB && b.sLo >= 0 && b.sHi <= 62 {
				if a.sHi <= (spec.sMax >> uint(b.sHi)) {
					return intInterval{spec: spec, sLo: a.sLo << uint(b.sLo), sHi: a.sHi << uint(b.sHi)}, true
				}
			}
		}

	case *ast.CallExpr:
		// Go builtin `len(x)` is bounded by [0, maxLenBound].
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && id.Name == "len" && len(x.Args) == 1 {
			if _, isBuiltin := st.r.info.Uses[id].(*types.Builtin); isBuiltin {
				return intInterval{spec: spec, sLo: 0, sHi: maxLenBound}, true
			}
		}
		// Widening conversion `rt.<Spec>(arg)` preserves the source value's tighter range.
		if len(x.Args) == 1 {
			if srcIv, okSrc := st.intervalOf(x.Args[0], env); okSrc {
				if isTypeConv(st.r.info, x.Fun, spec.name) {
					if narrowed, okW := widenInterval(srcIv, spec); okW {
						return narrowed, true
					}
				}
			}
		}
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && st.retBounds != nil {
			if callee := st.r.info.Uses[id]; callee != nil {
				if rb, okR := st.retBounds[callee]; okR && rb.spec.name == spec.name {
					return rb, true
				}
			}
		}
		if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
			recvType := st.r.info.TypeOf(sel.X)
			if pkg, okPkg := st.r.object(sel.X).(*types.PkgName); okPkg && pkg.Imported().Path() == "lang/rt" && sel.Sel.Name == "Length" && spec.name == "Int" {
				return intInterval{spec: spec, sLo: 0, sHi: maxLenBound}, true
			}
			switch sel.Sel.Name {
			case "Add", "Sub", "Mul":
				// Checked integer methods return the exact arithmetic result whenever overflow is ruled out
				// (and trap otherwise), so pre-rewrite analyses (inferParamBounds, inferBoundedLoopCounters,
				// fastIndex) can reason over `x.Mul(2).Add(1)` identically to `(x * 2) + 1`.
				if len(x.Args) == 1 {
					if a, okA := st.intervalOf(sel.X, env); okA && a.spec.name == spec.name {
						if b, okB := st.intervalOf(x.Args[0], env); okB && b.spec.name == spec.name {
							switch sel.Sel.Name {
							case "Add":
								if out, fits := addRange(a, b); fits {
									return out, true
								}
							case "Sub":
								if out, fits := subRange(a, b); fits {
									return out, true
								}
							case "Mul":
								if out, fits := mulRange(a, b); fits {
									return out, true
								}
							}
						}
					}
				}
			case "ShiftRight":
				if len(x.Args) == 1 {
					if a, okA := st.intervalOf(sel.X, env); okA && a.spec.name == spec.name {
						if ks, _, neg, okK := st.constInt(x.Args[0]); okK && !neg {
							shift := uint(min(ks, 64))
							if spec.unsigned {
								return intInterval{spec: spec, uLo: a.uLo >> shift, uHi: a.uHi >> shift}, true
							}
							if a.sLo >= 0 {
								return intInterval{spec: spec, sLo: a.sLo >> shift, sHi: a.sHi >> shift}, true
							}
						}
					}
				}
			case "ByteAt":
				// Bytes.ByteAt(i, def) yields a byte in [0, 255] or def.
				if library(recvType, "Bytes") && len(x.Args) == 2 && spec.name == "Int" {
					if defIv, okD := st.intervalOf(x.Args[1], env); okD {
						return intInterval{spec: spec, sLo: min(int64(0), defIv.sLo), sHi: max(int64(255), defIv.sHi)}, true
					}
				}
			case "Len", "Length", "Size", "OnesCount":
				if spec.name == "Int" {
					if sel.Sel.Name == "OnesCount" {
						return intInterval{spec: spec, sLo: 0, sHi: 64}, true
					}
					return intInterval{spec: spec, sLo: 0, sHi: maxLenBound}, true
				}
			}
		}
	}
	return fullInterval(spec), true
}

// isTypeConv reports whether fun is a Go type conversion to `rt.<targetName>`.
func isTypeConv(info *types.Info, fun ast.Expr, targetName string) bool {
	tv, ok := info.Types[ast.Unparen(fun)]
	if !ok || !tv.IsType() {
		return false
	}
	spec, ok := intSpecOf(tv.Type)
	return ok && spec.name == targetName
}

// widenInterval maps src into dst when every value in src fits inside dst without wrapping.
func widenInterval(src intInterval, dst intSpec) (intInterval, bool) {
	if src.spec.name == dst.name {
		return src, true
	}
	if !src.spec.unsigned && !dst.unsigned {
		if src.sLo >= dst.sMin && src.sHi <= dst.sMax {
			return intInterval{spec: dst, sLo: src.sLo, sHi: src.sHi}, true
		}
	} else if src.spec.unsigned && dst.unsigned {
		if src.uHi <= dst.uMax {
			return intInterval{spec: dst, uLo: src.uLo, uHi: src.uHi}, true
		}
	} else if src.spec.unsigned && !dst.unsigned {
		if src.uHi <= uint64(dst.sMax) {
			return intInterval{spec: dst, sLo: int64(src.uLo), sHi: int64(src.uHi)}, true
		}
	} else if !src.spec.unsigned && dst.unsigned {
		if src.sLo >= 0 && uint64(src.sHi) <= dst.uMax {
			return intInterval{spec: dst, uLo: uint64(src.sLo), uHi: uint64(src.sHi)}, true
		}
	}
	return intInterval{}, false
}

// applyCond tightens env according to `cond` being true (truth=true) or false (truth=false).
func (st *arithState) applyCond(cond ast.Expr, truth bool, env rangeEnv) {
	if cond == nil {
		return
	}
	cond = ast.Unparen(cond)
	switch x := cond.(type) {
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			st.applyCond(x.X, !truth, env)
		}
	case *ast.BinaryExpr:
		switch x.Op {
		case token.LAND:
			if truth {
				st.applyCond(x.X, true, env)
				st.applyCond(x.Y, true, env)
			}
		case token.LOR:
			if !truth {
				st.applyCond(x.X, false, env)
				st.applyCond(x.Y, false, env)
			}
		case token.LSS, token.LEQ, token.GTR, token.GEQ, token.EQL, token.NEQ:
			op := x.Op
			if !truth {
				op = negateCmp(op)
			}
			st.applyCmp(x.X, op, x.Y, env)
			st.applyCmp(x.Y, flipCmp(op), x.X, env)
		}
	}
}

func negateCmp(op token.Token) token.Token {
	switch op {
	case token.LSS:
		return token.GEQ
	case token.LEQ:
		return token.GTR
	case token.GTR:
		return token.LEQ
	case token.GEQ:
		return token.LSS
	case token.EQL:
		return token.NEQ
	case token.NEQ:
		return token.EQL
	}
	return op
}

func flipCmp(op token.Token) token.Token {
	switch op {
	case token.LSS:
		return token.GTR
	case token.LEQ:
		return token.GEQ
	case token.GTR:
		return token.LSS
	case token.GEQ:
		return token.LEQ
	}
	return op
}

// applyCmp refines LHS variable `lhs op rhs` inside env.
// Also handles quadratic guards `p.Mul(p) < C` / `p * p < C` for non-negative `p`
// (e.g. `bitset.sieve`), tightening `p <= isqrt(C)`.
func (st *arithState) applyCmp(lhs ast.Expr, op token.Token, rhs ast.Expr, env rangeEnv) {
	if sqObj := st.squareVar(lhs); sqObj != nil && (op == token.LSS || op == token.LEQ) {
		if spec, ok := st.trackable(sqObj); ok && !spec.unsigned {
			if rhsIv, okR := st.intervalOf(rhs, env); okR && rhsIv.spec.name == spec.name && rhsIv.sHi >= 0 {
				if cur, has := env[sqObj]; has && cur.sLo >= 0 {
					bound := rhsIv.sHi
					if op == token.LSS {
						if bound == 0 {
							return
						}
						bound--
					}
					root := isqrt64(bound)
					if next, okI := cur.intersect(intInterval{spec: spec, sLo: 0, sHi: root}); okI {
						env[sqObj] = next
					}
				}
			}
		}
		return
	}
	o := st.r.object(lhs)
	if o == nil {
		return
	}
	spec, ok := st.trackable(o)
	if !ok {
		return
	}
	rhsIv, ok := st.intervalOf(rhs, env)
	if !ok || rhsIv.spec.name != spec.name {
		return
	}
	cur, has := env[o]
	if !has {
		cur = fullInterval(spec)
	}
	var constraint intInterval
	if spec.unsigned {
		switch op {
		case token.LSS:
			if rhsIv.uHi == 0 {
				return
			}
			constraint = intInterval{spec: spec, uLo: 0, uHi: rhsIv.uHi - 1}
		case token.LEQ:
			constraint = intInterval{spec: spec, uLo: 0, uHi: rhsIv.uHi}
		case token.GTR:
			if rhsIv.uLo == spec.uMax {
				return
			}
			constraint = intInterval{spec: spec, uLo: rhsIv.uLo + 1, uHi: spec.uMax}
		case token.GEQ:
			constraint = intInterval{spec: spec, uLo: rhsIv.uLo, uHi: spec.uMax}
		case token.EQL:
			constraint = rhsIv
		default:
			return
		}
	} else {
		switch op {
		case token.LSS:
			if rhsIv.sHi == spec.sMin {
				return
			}
			constraint = intInterval{spec: spec, sLo: spec.sMin, sHi: rhsIv.sHi - 1}
		case token.LEQ:
			constraint = intInterval{spec: spec, sLo: spec.sMin, sHi: rhsIv.sHi}
		case token.GTR:
			if rhsIv.sLo == spec.sMax {
				return
			}
			constraint = intInterval{spec: spec, sLo: rhsIv.sLo + 1, sHi: spec.sMax}
		case token.GEQ:
			constraint = intInterval{spec: spec, sLo: rhsIv.sLo, sHi: spec.sMax}
		case token.EQL:
			constraint = rhsIv
		default:
			return
		}
	}
	if next, ok := cur.intersect(constraint); ok {
		env[o] = next
	}
}

// walkStmts walks a statement list forward, rewriting safe arithmetic under the active env.
func (st *arithState) walkStmts(list []ast.Stmt, env rangeEnv) {
	for _, s := range list {
		st.walkStmt(s, env)
	}
}

func (st *arithState) walkStmt(s ast.Stmt, env rangeEnv) {
	switch x := s.(type) {
	case *ast.BlockStmt:
		st.walkStmts(x.List, env)

	case *ast.LabeledStmt:
		st.walkStmt(x.Stmt, env)

	case *ast.ExprStmt:
		x.X = st.rewriteExpr(x.X, env)

	case *ast.ReturnStmt:
		for i := range x.Results {
			x.Results[i] = st.rewriteExpr(x.Results[i], env)
		}

	case *ast.AssignStmt:
		// Go evaluates all RHS expressions before any LHS assignment takes effect.
		for i := range x.Rhs {
			x.Rhs[i] = st.rewriteExpr(x.Rhs[i], env)
		}
		if len(x.Lhs) == len(x.Rhs) {
			// Record intervals for LHS variables; for multi-assign evaluate all first.
			next := make([]intInterval, len(x.Lhs))
			valid := make([]bool, len(x.Lhs))
			for i := range x.Lhs {
				if o := st.r.object(x.Lhs[i]); o != nil {
					if _, ok := st.trackable(o); ok {
						next[i], valid[i] = st.intervalOf(x.Rhs[i], env)
					}
				}
			}
			for i := range x.Lhs {
				if o := st.r.object(x.Lhs[i]); o != nil {
					if valid[i] {
						env[o] = next[i]
					} else {
						delete(env, o)
					}
				}
			}
		} else {
			for _, l := range x.Lhs {
				if o := st.r.object(l); o != nil {
					delete(env, o)
				}
			}
		}

	case *ast.DeclStmt:
		if gen, ok := x.Decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
			for _, spec := range gen.Specs {
				vs := spec.(*ast.ValueSpec)
				for i := range vs.Values {
					vs.Values[i] = st.rewriteExpr(vs.Values[i], env)
				}
				for i, name := range vs.Names {
					o := st.r.object(name)
					if o == nil {
						continue
					}
					if sp, ok := st.trackable(o); ok {
						if i < len(vs.Values) {
							if iv, ok := st.intervalOf(vs.Values[i], env); ok {
								env[o] = iv
							}
						} else {
							// Zero-initialized variable starts at 0.
							env[o] = intInterval{spec: sp}
						}
					}
				}
			}
		}

	case *ast.IncDecStmt:
		if o := st.r.object(x.X); o != nil {
			delete(env, o)
		}

	case *ast.IfStmt:
		if x.Init != nil {
			st.walkStmt(x.Init, env)
		}
		x.Cond = st.rewriteExpr(x.Cond, env)
		thenEnv := cloneEnv(env)
		st.applyCond(x.Cond, true, thenEnv)
		st.walkStmts(x.Body.List, thenEnv)

		elseEnv := cloneEnv(env)
		st.applyCond(x.Cond, false, elseEnv)
		elseLeaves := false
		if x.Else != nil {
			st.walkStmt(x.Else, elseEnv)
			if eb, ok := x.Else.(*ast.BlockStmt); ok {
				elseLeaves = leaves(eb)
			}
		}

		thenLeaves := leaves(x.Body)
		switch {
		case thenLeaves && !elseLeaves:
			// Only the else path (or fallthrough when x.Else == nil) reaches code after `if`.
			clear(env)
			maps.Copy(env, elseEnv)
		case !thenLeaves && elseLeaves:
			clear(env)
			maps.Copy(env, thenEnv)
		default:
			// Both branches may join: drop facts for any variable modified in either branch.
			for v := range st.modifiedVars(x.Body) {
				delete(env, v)
			}
			if x.Else != nil {
				for v := range st.modifiedVars(x.Else) {
					delete(env, v)
				}
			}
		}

	case *ast.ForStmt:
		if x.Init != nil {
			st.walkStmt(x.Init, env)
		}
		entryEnv := cloneEnv(env)
		// Any variable mutated in the loop body or post cannot keep its pre-loop bound across turns,
		// EXCEPT monotonic loop parameters whose inductive lower/upper bound is proven in loopSticky,
		// and counters proven bounded by `inferBoundedLoopCounters` (inductive guarded increments or
		// bounded trip-count drivers).
		for v := range st.modifiedVars(x.Body) {
			if sticky, ok := st.loopSticky[v]; ok {
				env[v] = sticky
			} else {
				delete(env, v)
			}
		}
		if x.Post != nil {
			for v := range st.modifiedVars(x.Post) {
				if sticky, ok := st.loopSticky[v]; ok {
					env[v] = sticky
				} else {
					delete(env, v)
				}
			}
		}
		st.inferBoundedLoopCounters(x, entryEnv, env)
		if x.Cond != nil {
			x.Cond = st.rewriteExpr(x.Cond, env)
		}
		bodyEnv := cloneEnv(env)
		if x.Cond != nil {
			st.applyCond(x.Cond, true, bodyEnv)
		}
		st.walkStmts(x.Body.List, bodyEnv)
		if x.Post != nil {
			st.walkStmt(x.Post, cloneEnv(env))
		}

	case *ast.RangeStmt:
		x.X = st.rewriteExpr(x.X, env)
		for v := range st.modifiedVars(x.Body) {
			delete(env, v)
		}
		bodyEnv := cloneEnv(env)
		if x.Key != nil {
			if o := st.r.object(x.Key); o != nil {
				delete(bodyEnv, o)
			}
		}
		if x.Value != nil {
			if o := st.r.object(x.Value); o != nil {
				delete(bodyEnv, o)
			}
		}
		st.walkStmts(x.Body.List, bodyEnv)

	case *ast.SwitchStmt:
		if x.Init != nil {
			st.walkStmt(x.Init, env)
		}
		if x.Tag != nil {
			x.Tag = st.rewriteExpr(x.Tag, env)
		}
		for _, c := range x.Body.List {
			clause := c.(*ast.CaseClause)
			for i := range clause.List {
				clause.List[i] = st.rewriteExpr(clause.List[i], env)
			}
			st.walkStmts(clause.Body, cloneEnv(env))
		}
		for v := range st.modifiedVars(x.Body) {
			delete(env, v)
		}

	case *ast.TypeSwitchStmt:
		if x.Init != nil {
			st.walkStmt(x.Init, env)
		}
		for _, c := range x.Body.List {
			clause := c.(*ast.CaseClause)
			st.walkStmts(clause.Body, cloneEnv(env))
		}
		for v := range st.modifiedVars(x.Body) {
			delete(env, v)
		}

	case *ast.GoStmt:
		x.Call = st.rewriteExpr(x.Call, env).(*ast.CallExpr)
	case *ast.DeferStmt:
		x.Call = st.rewriteExpr(x.Call, env).(*ast.CallExpr)
	case *ast.SendStmt:
		x.Chan = st.rewriteExpr(x.Chan, env)
		x.Value = st.rewriteExpr(x.Value, env)
	}
}

// rewriteExpr lowers safe integer methods bottom-up under env.
func (st *arithState) rewriteExpr(e ast.Expr, env rangeEnv) ast.Expr {
	if e == nil {
		return nil
	}
	// Handle immediately-invoked function literals `(func() T { ... })()` with the
	// current env (minus any variables mutated inside the literal), and non-immediate
	// closures with a fresh empty env.
	if call, ok := e.(*ast.CallExpr); ok {
		if lit := immediate(call); lit != nil {
			innerEnv := cloneEnv(env)
			for v := range st.modifiedVars(lit.Body) {
				delete(innerEnv, v)
			}
			st.walkStmts(lit.Body.List, innerEnv)
			return e
		}
	}
	if lit, ok := e.(*ast.FuncLit); ok {
		st.walkStmts(lit.Body.List, rangeEnv{})
		return e
	}
	// Short-circuit boolean operators carry the left condition into the right operand.
	if bin, ok := e.(*ast.BinaryExpr); ok && (bin.Op == token.LAND || bin.Op == token.LOR) {
		bin.X = st.rewriteExpr(bin.X, env)
		rightEnv := cloneEnv(env)
		st.applyCond(bin.X, bin.Op == token.LAND, rightEnv)
		bin.Y = st.rewriteExpr(bin.Y, rightEnv)
		return e
	}
	walkExprChildren(e, func(child ast.Expr) ast.Expr { return st.rewriteExpr(child, env) })

	call, ok := e.(*ast.CallExpr)
	if !ok {
		return e
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return e
	}
	recv := sel.X
	recvSpec, ok := st.specOf(recv)
	if !ok {
		return e
	}
	name := sel.Sel.Name

	// Non-constant wrapping/narrowing conversions `x.ToU32()` -> `rt.U32(x)`.
	if target, isConv := convTarget[name]; isConv && len(call.Args) == 0 && !st.isConst(recv) {
		st.r.counts["safe-arith"]++
		if recvSpec.name == target {
			return recv
		}
		out := &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident(target)},
			Args: []ast.Expr{recv},
		}
		if dstSpec, okD := intSpecs[target]; okD {
			if srcIv, okS := st.intervalOf(recv, env); okS {
				if widened, okW := widenInterval(srcIv, dstSpec); okW {
					st.computed[out] = widened
				} else {
					st.computed[out] = fullInterval(dstSpec)
				}
			} else {
				st.computed[out] = fullInterval(dstSpec)
			}
		}
		return out
	}
	if len(call.Args) != 1 {
		return e
	}
	arg := call.Args[0]
	// Never turn an all-constant method call into a Go compile-time constant expression.
	if st.isConst(recv) && st.isConst(arg) {
		return e
	}

	switch name {
	case "AddWrapping":
		st.r.counts["safe-arith"]++
		bin := &ast.BinaryExpr{X: recv, Op: token.ADD, Y: arg}
		st.computed[bin] = fullInterval(recvSpec)
		return parens(bin)
	case "SubWrapping":
		st.r.counts["safe-arith"]++
		bin := &ast.BinaryExpr{X: recv, Op: token.SUB, Y: arg}
		st.computed[bin] = fullInterval(recvSpec)
		return parens(bin)
	case "MulWrapping":
		st.r.counts["safe-arith"]++
		bin := &ast.BinaryExpr{X: recv, Op: token.MUL, Y: arg}
		st.computed[bin] = fullInterval(recvSpec)
		return parens(bin)

	case "ShiftLeft", "ShiftRight":
		op := token.SHL
		if name == "ShiftRight" {
			op = token.SHR
		}
		// Constant non-negative shift amount on non-constant receiver: `(x << k)`.
		if ks, _, neg, okK := st.constInt(arg); okK && !neg && !st.isConst(recv) {
			st.r.counts["safe-arith"]++
			shift := uint(min(ks, 64))
			bin := &ast.BinaryExpr{
				X:  recv,
				Op: op,
				Y:  &ast.BasicLit{Kind: token.INT, Value: strconv.FormatUint(uint64(shift), 10)},
			}
			outIv := fullInterval(recvSpec)
			if op == token.SHR {
				if aIv, okA := st.intervalOf(recv, env); okA {
					if recvSpec.unsigned {
						outIv = intInterval{spec: recvSpec, uLo: aIv.uLo >> shift, uHi: aIv.uHi >> shift}
					} else if aIv.sLo >= 0 {
						outIv = intInterval{spec: recvSpec, sLo: aIv.sLo >> shift, sHi: aIv.sHi >> shift}
					}
				}
			}
			st.computed[bin] = outIv
			return parens(bin)
		}
		// Dynamic shift amount proven within [0, 64] (e.g., `(b << 1) & 14` or `k & 31`).
		if iv, okIv := st.intervalOf(arg, env); okIv && !iv.spec.unsigned && iv.sLo >= 0 && iv.sHi <= 64 {
			st.r.counts["safe-arith"]++
			bin := &ast.BinaryExpr{
				X:  recv,
				Op: op,
				Y:  &ast.CallExpr{Fun: ident("uint"), Args: []ast.Expr{arg}},
			}
			st.computed[bin] = fullInterval(recvSpec)
			return parens(bin)
		}

	case "Max", "Min":
		a, okA := st.intervalOf(recv, env)
		b, okB := st.intervalOf(arg, env)
		if !okA || !okB || a.spec.name != b.spec.name {
			return e
		}
		if name == "Max" {
			if st.r.isPureSimpleArg(arg) && ((a.spec.unsigned && a.uLo >= b.uHi) || (!a.spec.unsigned && a.sLo >= b.sHi)) {
				st.r.counts["safe-arith"]++
				return recv
			}
			if st.r.isPureSimpleArg(recv) && ((a.spec.unsigned && b.uLo >= a.uHi) || (!a.spec.unsigned && b.sLo >= a.sHi)) {
				st.r.counts["safe-arith"]++
				return arg
			}
		} else {
			if st.r.isPureSimpleArg(arg) && ((a.spec.unsigned && a.uHi <= b.uLo) || (!a.spec.unsigned && a.sHi <= b.sLo)) {
				st.r.counts["safe-arith"]++
				return recv
			}
			if st.r.isPureSimpleArg(recv) && ((a.spec.unsigned && b.uHi <= a.uLo) || (!a.spec.unsigned && b.sHi <= a.sLo)) {
				st.r.counts["safe-arith"]++
				return arg
			}
		}

	case "Add", "Sub", "Mul":
		a, okA := st.intervalOf(recv, env)
		b, okB := st.intervalOf(arg, env)
		if !okA || !okB || a.spec.name != b.spec.name {
			return e
		}
		var op token.Token
		var outIv intInterval
		var fits bool
		switch name {
		case "Add":
			outIv, fits = addRange(a, b)
			op = token.ADD
		case "Sub":
			outIv, fits = subRange(a, b)
			op = token.SUB
		case "Mul":
			outIv, fits = mulRange(a, b)
			op = token.MUL
		}
		if fits {
			st.r.counts["safe-arith"]++
			bin := &ast.BinaryExpr{X: recv, Op: op, Y: arg}
			st.computed[bin] = outIv
			return parens(bin)
		}
	}
	return e
}

// parens wraps an emitted binary expression so operator precedence is never altered.
func parens(e ast.Expr) *ast.ParenExpr { return &ast.ParenExpr{X: e} }

// walkExprChildren applies f to every immediate sub-expression of e.
func walkExprChildren(e ast.Expr, f func(ast.Expr) ast.Expr) {
	switch x := e.(type) {
	case *ast.ParenExpr:
		x.X = f(x.X)
	case *ast.SelectorExpr:
		x.X = f(x.X)
	case *ast.CallExpr:
		x.Fun = f(x.Fun)
		for i := range x.Args {
			x.Args[i] = f(x.Args[i])
		}
	case *ast.BinaryExpr:
		x.X = f(x.X)
		x.Y = f(x.Y)
	case *ast.UnaryExpr:
		x.X = f(x.X)
	case *ast.StarExpr:
		x.X = f(x.X)
	case *ast.IndexExpr:
		x.X = f(x.X)
		x.Index = f(x.Index)
	case *ast.IndexListExpr:
		x.X = f(x.X)
	case *ast.SliceExpr:
		x.X = f(x.X)
		x.Low = f(x.Low)
		x.High = f(x.High)
		x.Max = f(x.Max)
	case *ast.TypeAssertExpr:
		x.X = f(x.X)
	case *ast.KeyValueExpr:
		x.Value = f(x.Value)
	case *ast.CompositeLit:
		for i := range x.Elts {
			x.Elts[i] = f(x.Elts[i])
		}
	}
}

// rewriteNodeExprs rewrites all top-level expressions inside statements/decls using f.
func rewriteNodeExprs(root ast.Node, f func(ast.Expr) ast.Expr) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ExprStmt:
			x.X = f(x.X)
			return false
		case *ast.AssignStmt:
			for i := range x.Rhs {
				x.Rhs[i] = f(x.Rhs[i])
			}
			return false
		case *ast.ReturnStmt:
			for i := range x.Results {
				x.Results[i] = f(x.Results[i])
			}
			return false
		case *ast.ValueSpec:
			for i := range x.Values {
				x.Values[i] = f(x.Values[i])
			}
			return false
		case *ast.IfStmt:
			x.Cond = f(x.Cond)
		case *ast.ForStmt:
			x.Cond = f(x.Cond)
		case *ast.RangeStmt:
			x.X = f(x.X)
		case *ast.SwitchStmt:
			x.Tag = f(x.Tag)
		case *ast.CaseClause:
			for i := range x.List {
				x.List[i] = f(x.List[i])
			}
		case *ast.GoStmt:
			x.Call = f(x.Call).(*ast.CallExpr)
			return false
		case *ast.DeferStmt:
			x.Call = f(x.Call).(*ast.CallExpr)
			return false
		case *ast.SendStmt:
			x.Chan = f(x.Chan)
			x.Value = f(x.Value)
			return false
		}
		return true
	})
}

// squareVar returns the variable object `p` if e is `p.Mul(p)` or `p * p` (same variable).
func (st *arithState) squareVar(e ast.Expr) types.Object {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.MUL {
			a, b := st.r.object(x.X), st.r.object(x.Y)
			if a != nil && a == b {
				return a
			}
		}
	case *ast.CallExpr:
		if len(x.Args) == 1 {
			if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Mul" {
				a, b := st.r.object(sel.X), st.r.object(x.Args[0])
				if a != nil && a == b {
					return a
				}
			}
		}
	}
	return nil
}

// isqrt64 returns floor(sqrt(n)) for n >= 0 without floating-point rounding drift.
func isqrt64(n int64) int64 {
	if n <= 0 {
		return 0
	}
	r := int64(math.Sqrt(float64(n)))
	for r > 0 && r > n/r {
		r--
	}
	for (r + 1) <= n/(r+1) {
		r++
	}
	return r
}

// inferBoundedLoopCounters proves inductive loop-head intervals for variables mutated inside
// a `for` loop (`loop`) using their pre-loop intervals (`entryEnv`) and active loop guards:
//  1. Inductive guarded increment (`bitset.sieve`): `p` starts at `[pLo, pHi]`, only increments
//     by `<= k` under a guard bounding `p <= guardHi` -> at loop head `p ∈ [pLo, max(pHi, guardHi+k)]`.
//  2. Bounded-trip-count counter (`bitops.bitsInByteLoop`, `quicksort.partition`): when a loop
//     driver `d` advances via `d << s` (T <= 64) or `d + s` (`s >= 1`, `d < Hi <= maxLenBound`),
//     any counter `c` starting at `[cLo, cHi]` that increases by at most `k` per turn stays in
//     `[cLo, cHi + T*k]`.
//  3. Inductive LCG / modulo state (`string_fasta.randomLine`): `v` starting in `[0, M-1]` whose
//     only update is `(v * A + B) % M` (`A, B >= 0`, `(M-1)*A + B <= MaxInt64`) stays in `[0, M-1]`.
func (st *arithState) inferBoundedLoopCounters(loop *ast.ForStmt, entryEnv, loopEnv rangeEnv) {
	if loop.Body == nil || len(loop.Body.List) == 0 {
		return
	}
	// Reject loops with nested loops (simple single-loop TCO / while bodies only).
	hasNestedLoop := false
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		if n == loop.Body {
			return true
		}
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			hasNestedLoop = true
			return false
		}
		return true
	})
	if hasNestedLoop {
		return
	}

	// Collect top-of-loop turn aliases (`m := m__`, `c := c__`, `i := i__`, `store := store__`),
	// skipping `rt.Check(ctx__)` poll statements and `_ = x` discards emitted by Stage 1.
	aliasOf := map[types.Object]types.Object{}
	guardStmtIdx := 0
	for idx, s := range loop.Body.List {
		if es, isES := s.(*ast.ExprStmt); isES {
			if c, isC := ast.Unparen(es.X).(*ast.CallExpr); isC {
				if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "Check" {
					guardStmtIdx = idx + 1
					continue
				}
			}
		}
		a, ok := s.(*ast.AssignStmt)
		if !ok {
			guardStmtIdx = idx
			break
		}
		if len(a.Lhs) == 1 && len(a.Rhs) == 1 && blank(a.Lhs[0]) {
			guardStmtIdx = idx + 1
			continue
		}
		if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			guardStmtIdx = idx
			break
		}
		dst, src := st.r.object(a.Lhs[0]), st.r.object(a.Rhs[0])
		if dst != nil && src != nil {
			aliasOf[dst] = src
		}
		guardStmtIdx = idx + 1
	}
	resolve := func(e ast.Expr) types.Object {
		o := st.r.object(e)
		if orig := aliasOf[o]; orig != nil {
			return orig
		}
		return o
	}

	// Extract dominating loop-continuation guard environment `guardEnv` (holds on every `continue`!).
	// Handles:
	//  (a) `for cond { ... }` (`loop.Cond != nil`)
	//  (b) `for { aliases...; if cond { ... continue } return ... }` (continue only inside then-branch)
	//  (c) `for { aliases...; if exitCond { return ... } ... }` (else/fallthrough is the continuing path)
	guardEnv := cloneEnv(loopEnv)
	// Seed guardEnv with non-negative lower bounds from entryEnv where loopEnv already knows >= 0.
	if loop.Cond != nil {
		st.applyCond(loop.Cond, true, guardEnv)
	} else if guardStmtIdx < len(loop.Body.List) {
		if ifs, ok := loop.Body.List[guardStmtIdx].(*ast.IfStmt); ok && ifs.Init == nil {
			// Check if `then` returns/breaks (so continuing path is `!ifs.Cond`), OR if `then`
			// contains ALL `continue` statements and fallthrough/else returns (so continuing path is `ifs.Cond`).
			if leaves(ifs.Body) && !hasContinue(ifs.Body) {
				st.applyCond(ifs.Cond, false, guardEnv)
			} else if ifs.Else == nil && !hasContinueStmts(loop.Body.List[guardStmtIdx+1:]) && leavesStmts(loop.Body.List[guardStmtIdx+1:]) {
				st.applyCond(ifs.Cond, true, guardEnv)
			} else if eb, isBlk := ifs.Else.(*ast.BlockStmt); isBlk && leaves(eb) && !hasContinue(eb) {
				st.applyCond(ifs.Cond, true, guardEnv)
			}
		}
	}
	// Propagate any alias bounds in guardEnv back to their underlying loop variables (`m -> m__`).
	for alias, orig := range aliasOf {
		if aIv, ok := guardEnv[alias]; ok {
			if cur, has := guardEnv[orig]; has {
				if next, okI := cur.intersect(aIv); okI {
					guardEnv[orig] = next
				}
			} else {
				guardEnv[orig] = aIv
			}
		}
	}

	// Collect all RHS expressions assigned to every local variable inside `loop.Body`.
	// For temp vars like `fc__1` assigned in both arms of an `if`, this records all candidate RHSs.
	assignedRhs := map[types.Object][]ast.Expr{}
	hasIncDec := map[types.Object]bool{}
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IncDecStmt:
			if o := st.r.object(x.X); o != nil {
				hasIncDec[o] = true
			}
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				if len(x.Lhs) == len(x.Rhs) {
					for i, l := range x.Lhs {
						if o := st.r.object(l); o != nil {
							assignedRhs[o] = append(assignedRhs[o], x.Rhs[i])
						}
					}
				}
				return true
			}
			if len(x.Lhs) == len(x.Rhs) {
				for i, l := range x.Lhs {
					if o := st.r.object(l); o != nil {
						assignedRhs[o] = append(assignedRhs[o], x.Rhs[i])
					}
				}
			} else {
				for _, l := range x.Lhs {
					if o := st.r.object(l); o != nil {
						hasIncDec[o] = true
					}
				}
			}
		}
		return true
	})

	// Helper: inspect whether every update to loop var `v` is one of:
	//   - unchanged `v`
	//   - `v + k` / `v.Add(k)` with constant `k >= 0` -> returns (maxK, minK, isAddOnly)
	//   - `v << s` / `v.ShiftLeft(s)` with constant `s >= 1` -> returns (minShift, isShiftOnly)
	classifyAdd := func(v types.Object) (minStep, maxStep int64, ok bool) {
		if hasIncDec[v] || len(assignedRhs[v]) == 0 {
			return 0, 0, false
		}
		first := true
		var expand func(e ast.Expr, depth int) bool
		expand = func(e ast.Expr, depth int) bool {
			if depth > 2 {
				return false
			}
			e = ast.Unparen(e)
			if resolve(e) == v {
				if first {
					minStep, maxStep, first = 0, 0, false
				} else {
					minStep = min(minStep, 0)
				}
				return true
			}
			// Follow a single-turn temp variable (`fc__1` assigned in `if`/`else`).
			if tmp := st.r.object(e); tmp != nil && tmp != v && aliasOf[tmp] == nil && len(assignedRhs[tmp]) > 0 && !hasIncDec[tmp] {
				for _, cand := range assignedRhs[tmp] {
					if !expand(cand, depth+1) {
						return false
					}
				}
				return true
			}
			// Match `v + k` or `v.Add(k)` with constant k >= 0 OR `v + helper(...)` / `v.Add(helper(...))`
			// where the added expression has a proven non-negative bounded interval `[0, K]` in `loopEnv`!
			var kLo, kHi int64
			var matched bool
			if bin, isBin := e.(*ast.BinaryExpr); isBin && bin.Op == token.ADD && resolve(bin.X) == v {
				if ivK, okK := st.intervalOf(bin.Y, loopEnv); okK && !ivK.spec.unsigned && ivK.sLo >= 0 && ivK.sHi < maxLenBound {
					kLo, kHi, matched = ivK.sLo, ivK.sHi, true
				}
			} else if c, isC := e.(*ast.CallExpr); isC && len(c.Args) == 1 {
				if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "Add" && resolve(sel.X) == v {
					if ivK, okK := st.intervalOf(c.Args[0], loopEnv); okK && !ivK.spec.unsigned && ivK.sLo >= 0 && ivK.sHi < maxLenBound {
						kLo, kHi, matched = ivK.sLo, ivK.sHi, true
					}
				}
			} else if c, isC := e.(*ast.CallExpr); isC && st.retDelta != nil {
				if id, isId := ast.Unparen(c.Fun).(*ast.Ident); isId {
					if d, okD := st.retDelta[st.r.info.Uses[id]]; okD && d.paramIdx < len(c.Args) && resolve(c.Args[d.paramIdx]) == v {
						kLo, kHi, matched = d.minD, d.maxD, true
					}
				}
			}
			if !matched {
				return false
			}
			if first {
				minStep, maxStep, first = kLo, kHi, false
			} else {
				minStep = min(minStep, kLo)
				maxStep = max(maxStep, kHi)
			}
			return true
		}
		for _, rhs := range assignedRhs[v] {
			if !expand(rhs, 0) {
				return 0, 0, false
			}
		}
		return minStep, maxStep, !first
	}

	classifyShift := func(v types.Object) (minShift int64, ok bool) {
		if hasIncDec[v] || len(assignedRhs[v]) == 0 {
			return 0, false
		}
		first := true
		for _, rhs := range assignedRhs[v] {
			rhs = ast.Unparen(rhs)
			var kVal int64
			var matched bool
			if bin, isBin := rhs.(*ast.BinaryExpr); isBin && bin.Op == token.SHL && resolve(bin.X) == v {
				if s, _, neg, okK := st.constInt(bin.Y); okK && !neg && s >= 1 && s <= 62 {
					kVal, matched = s, true
				}
			} else if c, isC := rhs.(*ast.CallExpr); isC && len(c.Args) == 1 {
				if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "ShiftLeft" && resolve(sel.X) == v {
					if s, _, neg, okK := st.constInt(c.Args[0]); okK && !neg && s >= 1 && s <= 62 {
						kVal, matched = s, true
					}
				}
			}
			if !matched {
				return 0, false
			}
			if first {
				minShift, first = kVal, false
			} else {
				minShift = min(minShift, kVal)
			}
		}
		return minShift, !first
	}

	// Rule 1: Inductive Guarded Increment (`bitset.sieve` `p__`: starts at [2,2], guarded <= 1999, +1 -> [2, 2000]).
	// Also compute tightest trip count `maxTrips` from any strictly-advancing driver variable.
	var maxTrips int64 = -1
	for v, eIv := range entryEnv {
		spec, ok := st.trackable(v)
		if !ok || spec.unsigned || len(assignedRhs[v]) == 0 {
			continue
		}
		// Check Rule 1 on `v` if `guardEnv[v]` has a finite upper bound.
		if gIv, hasG := guardEnv[v]; hasG && gIv.sHi < spec.sMax {
			if minS, maxS, isAdd := classifyAdd(v); isAdd {
				if hiNext, fits := sAddFits(gIv.sHi, maxS, spec.sMin, spec.sMax); fits {
					headHi := max(eIv.sHi, hiNext)
					headIv := intInterval{spec: spec, sLo: eIv.sLo, sHi: headHi}
					if cur, has := loopEnv[v]; has {
						if inter, okI := cur.intersect(headIv); okI {
							loopEnv[v] = inter
						}
					} else {
						loopEnv[v] = headIv
					}
				}
				if minS >= 1 && gIv.sHi <= maxLenBound && eIv.sLo >= -maxLenBound {
					span := gIv.sHi - eIv.sLo
					var trips int64 = 1
					if span >= 0 {
						trips = span/minS + 1
					}
					if maxTrips < 0 || trips < maxTrips {
						maxTrips = trips
					}
				}
			} else if minSh, isSh := classifyShift(v); isSh && eIv.sLo >= 1 && gIv.sHi >= 0 {
				var trips int64 = 1
				if gIv.sHi >= eIv.sLo {
					trips = int64(bits.Len64(uint64(gIv.sHi))-bits.Len64(uint64(eIv.sLo)))/minSh + 1
				}
				if maxTrips < 0 || trips < maxTrips {
					maxTrips = trips
				}
			}
		}

		// Rule 3: Inductive LCG / modulo state (`v` starts in [0, M-1], only update is `(v*A + B) % M`).
		if eIv.sLo >= 0 && len(assignedRhs[v]) == 1 && !hasIncDec[v] {
			if modM, okLCG := st.matchPositiveLCG(assignedRhs[v][0], v, resolve, assignedRhs, spec); okLCG && eIv.sHi < modM {
				loopEnv[v] = intInterval{spec: spec, sLo: 0, sHi: modM - 1}
			}
		}

		// Rule 4: Inductive non-negative bounded reassignment (e.g. `quicksort.sift`'s `i__ = t3`,
		// where `i__` starts in `[0, maxLenBound]` and every path through `loop.Body` only assigns
		// `i__` a value proven within `[0, maxLenBound]` under the inductive hypothesis `i__ ∈ [0, maxLenBound]`).
		if eIv.sLo >= 0 && eIv.sHi <= maxLenBound && !hasIncDec[v] {
			cur, hasCur := loopEnv[v]
			if !hasCur || cur.sLo < 0 || cur.sHi > maxLenBound {
				simEnv := cloneEnv(loopEnv)
				simEnv[v] = intInterval{spec: spec, sLo: 0, sHi: maxLenBound}
				if loop.Cond != nil {
					st.applyCond(loop.Cond, true, simEnv)
				}
				if st.checkInductiveBound(loop.Body.List, simEnv, v, maxLenBound) {
					cand := intInterval{spec: spec, sLo: 0, sHi: maxLenBound}
					if hasCur {
						if inter, okI := cur.intersect(cand); okI {
							loopEnv[v] = inter
						}
					} else {
						loopEnv[v] = cand
					}
				}
			}
		}
	}

	// Rule 2: Bounded-trip-count accumulators (`bitops.bitsInByteLoop` `c__`, `quicksort.partition` `store__`).
	if maxTrips > 0 {
		for c, eIv := range entryEnv {
			spec, ok := st.trackable(c)
			if !ok || spec.unsigned || len(assignedRhs[c]) == 0 {
				continue
			}
			_, maxS, isAdd := classifyAdd(c)
			if !isAdd || maxS <= 0 {
				continue
			}
			delta, okMul := sMulFits(maxTrips, maxS, spec.sMin, spec.sMax)
			if !okMul {
				continue
			}
			hiBound, okAdd := sAddFits(eIv.sHi, delta, spec.sMin, spec.sMax)
			if !okAdd {
				continue
			}
			// Keep headroom for the final turn's `+ maxS` without overflow!
			if _, okHead := sAddFits(hiBound, maxS, spec.sMin, spec.sMax); !okHead {
				continue
			}
			cIv := intInterval{spec: spec, sLo: eIv.sLo, sHi: hiBound}
			if cur, has := loopEnv[c]; has {
				if inter, okI := cur.intersect(cIv); okI {
					loopEnv[c] = inter
				}
			} else {
				loopEnv[c] = cIv
			}
		}
	}
}

// matchPositiveLCG matches `expr % M` (with constant M > 0) where `expr` is `v.Mul(A).Add(B)`
// or `(v * A) + B` (A, B >= 0 constants, `(M-1)*A + B` fits in spec), optionally through a
// single-turn local variable like `nextLast := ((last__.Mul(3877).Add(29573)) % 139968)`.
func (st *arithState) matchPositiveLCG(e ast.Expr, v types.Object, resolve func(ast.Expr) types.Object, assignedRhs map[types.Object][]ast.Expr, spec intSpec) (int64, bool) {
	e = ast.Unparen(e)
	if tmp := st.r.object(e); tmp != nil && tmp != v && len(assignedRhs[tmp]) == 1 {
		e = ast.Unparen(assignedRhs[tmp][0])
	}
	rem, ok := e.(*ast.BinaryExpr)
	if !ok || rem.Op != token.REM {
		return 0, false
	}
	m, _, negM, okM := st.constInt(rem.Y)
	if !okM || negM || m <= 1 {
		return 0, false
	}
	// Check rem.X is `(v * A) + B` or `v.Mul(A).Add(B)` with A >= 0, B >= 0.
	num := ast.Unparen(rem.X)
	var mulPart ast.Expr
	var bVal int64
	if bin, isBin := num.(*ast.BinaryExpr); isBin && bin.Op == token.ADD {
		if b, _, negB, okB := st.constInt(bin.Y); okB && !negB && b >= 0 {
			mulPart, bVal = bin.X, b
		}
	} else if c, isC := num.(*ast.CallExpr); isC && len(c.Args) == 1 {
		if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "Add" {
			if b, _, negB, okB := st.constInt(c.Args[0]); okB && !negB && b >= 0 {
				mulPart, bVal = sel.X, b
			}
		}
	}
	if mulPart == nil {
		return 0, false
	}
	mulPart = ast.Unparen(mulPart)
	var aVal int64
	var okA bool
	if bin, isBin := mulPart.(*ast.BinaryExpr); isBin && bin.Op == token.MUL && resolve(bin.X) == v {
		if a, _, negA, okK := st.constInt(bin.Y); okK && !negA && a >= 0 {
			aVal, okA = a, true
		}
	} else if c, isC := mulPart.(*ast.CallExpr); isC && len(c.Args) == 1 {
		if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "Mul" && resolve(sel.X) == v {
			if a, _, negA, okK := st.constInt(c.Args[0]); okK && !negA && a >= 0 {
				aVal, okA = a, true
			}
		}
	}
	if !okA {
		return 0, false
	}
	prod, fits1 := sMulFits(m-1, aVal, spec.sMin, spec.sMax)
	if !fits1 {
		return 0, false
	}
	if _, fits2 := sAddFits(prod, bVal, spec.sMin, spec.sMax); !fits2 {
		return 0, false
	}
	return m, true
}

// checkInductiveBound abstractly interprets a single-loop body assuming `target ∈ [0, maxHi]`
// at loop entry and returns true iff every assignment to `target` in `list` is proven to yield
// a value inside `[0, maxHi]` (with path-sensitive `if` condition narrowing and interval joins).
func (st *arithState) checkInductiveBound(list []ast.Stmt, env rangeEnv, target types.Object, maxHi int64) bool {
	// Reject any closure that captures and reassigns `target`.
	assignsInLit := false
	for _, s := range list {
		ast.Inspect(s, func(n ast.Node) bool {
			if lit, ok := n.(*ast.FuncLit); ok {
				if st.modifiedVars(lit.Body)[target] {
					assignsInLit = true
					return false
				}
				return false
			}
			return !assignsInLit
		})
	}
	if assignsInLit {
		return false
	}
	for _, s := range list {
		switch x := s.(type) {
		case *ast.BlockStmt:
			if !st.checkInductiveBound(x.List, env, target, maxHi) {
				return false
			}
		case *ast.LabeledStmt:
			if !st.checkInductiveBound([]ast.Stmt{x.Stmt}, env, target, maxHi) {
				return false
			}
		case *ast.DeclStmt:
			if gen, ok := x.Decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
				for _, sp := range gen.Specs {
					vs := sp.(*ast.ValueSpec)
					for i, nm := range vs.Names {
						o := st.r.object(nm)
						if o == nil {
							continue
						}
						if spec, ok := st.trackable(o); ok {
							if i < len(vs.Values) {
								if iv, okIv := st.intervalOf(vs.Values[i], env); okIv {
									env[o] = iv
								} else {
									delete(env, o)
								}
							} else {
								env[o] = intInterval{spec: spec}
							}
						}
					}
				}
			}
		case *ast.IncDecStmt:
			if o := st.r.object(x.X); o != nil {
				if o == target {
					return false
				}
				delete(env, o)
			}
		case *ast.AssignStmt:
			if len(x.Lhs) != len(x.Rhs) {
				for _, l := range x.Lhs {
					if o := st.r.object(l); o != nil {
						if o == target {
							return false
						}
						delete(env, o)
					}
				}
				continue
			}
			// Evaluate all RHSs in the pre-assignment environment (simultaneous Go assignment).
			next := make([]intInterval, len(x.Lhs))
			valid := make([]bool, len(x.Lhs))
			for i, l := range x.Lhs {
				o := st.r.object(l)
				if o == nil {
					continue
				}
				if _, ok := st.trackable(o); ok {
					next[i], valid[i] = st.intervalOf(x.Rhs[i], env)
				}
				if o == target {
					if !valid[i] || next[i].spec.unsigned || next[i].sLo < 0 || next[i].sHi > maxHi {
						return false
					}
				}
			}
			for i, l := range x.Lhs {
				o := st.r.object(l)
				if o == nil {
					continue
				}
				if valid[i] {
					env[o] = next[i]
				} else if _, ok := st.trackable(o); ok {
					delete(env, o)
				}
			}
		case *ast.IfStmt:
			if x.Init != nil && !st.checkInductiveBound([]ast.Stmt{x.Init}, env, target, maxHi) {
				return false
			}
			thenEnv := cloneEnv(env)
			st.applyCond(x.Cond, true, thenEnv)
			if !st.checkInductiveBound(x.Body.List, thenEnv, target, maxHi) {
				return false
			}
			elseEnv := cloneEnv(env)
			st.applyCond(x.Cond, false, elseEnv)
			elseLeaves := false
			if x.Else != nil {
				if eb, ok := x.Else.(*ast.BlockStmt); ok {
					if !st.checkInductiveBound(eb.List, elseEnv, target, maxHi) {
						return false
					}
					elseLeaves = leaves(eb)
				} else {
					if !st.checkInductiveBound([]ast.Stmt{x.Else}, elseEnv, target, maxHi) {
						return false
					}
				}
			}
			thenLeaves := leaves(x.Body)
			switch {
			case thenLeaves && !elseLeaves:
				clear(env)
				maps.Copy(env, elseEnv)
			case !thenLeaves && elseLeaves:
				clear(env)
				maps.Copy(env, thenEnv)
			default:
				mod := st.modifiedVars(x.Body)
				if x.Else != nil {
					for v := range st.modifiedVars(x.Else) {
						mod[v] = true
					}
				}
				for v := range mod {
					tIv, okT := thenEnv[v]
					eIv, okE := elseEnv[v]
					if okT && okE && tIv.spec.name == eIv.spec.name {
						env[v] = unionInterval(tIv, eIv)
					} else {
						delete(env, v)
					}
				}
			}
		case *ast.SwitchStmt:
			if x.Init != nil && !st.checkInductiveBound([]ast.Stmt{x.Init}, env, target, maxHi) {
				return false
			}
			for _, c := range x.Body.List {
				if !st.checkInductiveBound(c.(*ast.CaseClause).Body, cloneEnv(env), target, maxHi) {
					return false
				}
			}
			for v := range st.modifiedVars(x.Body) {
				delete(env, v)
			}
		case *ast.TypeSwitchStmt:
			if x.Init != nil && !st.checkInductiveBound([]ast.Stmt{x.Init}, env, target, maxHi) {
				return false
			}
			for _, c := range x.Body.List {
				if !st.checkInductiveBound(c.(*ast.CaseClause).Body, cloneEnv(env), target, maxHi) {
					return false
				}
			}
			for v := range st.modifiedVars(x.Body) {
				delete(env, v)
			}
		}
	}
	return true
}

func hasContinue(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if b, ok := x.(*ast.BranchStmt); ok && b.Tok == token.CONTINUE {
			found = true
			return false
		}
		return !found
	})
	return found
}

func hasContinueStmts(stmts []ast.Stmt) bool {
	for _, s := range stmts {
		if hasContinue(s) {
			return true
		}
	}
	return false
}

func leavesStmts(stmts []ast.Stmt) bool {
	return leaves(&ast.BlockStmt{List: stmts})
}

// inferReturnBounds computes sound return-value intervals for pure top-level integer helpers
// (e.g. `bitops.bitsInByteLoop` -> [0, 8], `bitsInByte` -> [0, 8], `fast3BitLookup` -> [0, 9])
// in 2 bottom-up rounds so caller loops can prove `sum + helper(y)` overflow-free.
func (st *arithState) inferReturnBounds(file *ast.File, paramBounds map[*ast.FuncDecl]rangeEnv, sticky map[*ast.FuncDecl]map[types.Object]intInterval) {
	for round := 0; round < 3; round++ {
		changed := false
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || fn.Name.Name == "main" || fn.Name.Name == "init" {
				continue
			}
			fnObj := st.r.info.Defs[fn.Name]
			if fnObj == nil {
				continue
			}
			sig, ok := fnObj.Type().(*types.Signature)
			if !ok || sig.Results().Len() != 1 {
				continue
			}
			retSpec, ok := intSpecOf(sig.Results().At(0).Type())
			if !ok {
				continue
			}
			// Skip self-recursive functions to keep return-bound inference trivially terminating & sound.
			selfRec := false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if c, isC := n.(*ast.CallExpr); isC && st.r.object(c.Fun) == fnObj {
					selfRec = true
					return false
				}
				return true
			})
			if selfRec {
				continue
			}
			env := rangeEnv{}
			if initEnv, has := paramBounds[fn]; has {
				maps.Copy(env, initEnv)
			}
			st.loopSticky = sticky[fn]
			var joined intInterval
			hasRet := false
			allBounded := true
			st.collectRetIntervals(fn.Body.List, env, retSpec, &joined, &hasRet, &allBounded)
			if hasRet && allBounded {
				if prev, exists := st.retBounds[fnObj]; !exists || prev != joined {
					st.retBounds[fnObj] = joined
					changed = true
				}
			}
			// Also infer additive accumulator delta summary `fn(..., p_k) == p_k + [0, maxD]`
			// for single-loop TCO helpers returning an incremented parameter (`bitops.bitsInByteInner`).
			if st.retDelta != nil {
				if d, okD := st.inferLoopAccDelta(fn, env, retSpec); okD {
					if prev, exists := st.retDelta[fnObj]; !exists || prev != d {
						st.retDelta[fnObj] = d
						changed = true
					}
				}
			}
		}
		if !changed {
			break
		}
	}
}

// inferLoopAccDelta checks whether `fn` consists of a single bounded `for` loop that only
// returns one of its signed integer parameters `p_k`, updated solely via non-negative
// increments bounded by `maxS` over `maxTrips` iterations.
func (st *arithState) inferLoopAccDelta(fn *ast.FuncDecl, entryEnv rangeEnv, retSpec intSpec) (accDelta, bool) {
	if retSpec.unsigned || fn.Body == nil || len(fn.Body.List) != 1 {
		return accDelta{}, false
	}
	loop, ok := fn.Body.List[0].(*ast.ForStmt)
	if !ok || loop.Body == nil || len(loop.Body.List) == 0 {
		return accDelta{}, false
	}
	var params []types.Object
	for _, field := range fn.Type.Params.List {
		if len(field.Names) == 0 {
			params = append(params, nil)
		}
		for _, nm := range field.Names {
			params = append(params, st.r.info.Defs[nm])
		}
	}
	// Check that every return inside `loop.Body` returns the same parameter `params[k]`.
	retIdx := -1
	retOk := true
	hasReturn := false
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		if !retOk {
			return false
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		ret, isRet := n.(*ast.ReturnStmt)
		if !isRet {
			return true
		}
		hasReturn = true
		if len(ret.Results) != 1 {
			retOk = false
			return false
		}
		obj := st.r.object(ret.Results[0])
		idx := slices.Index(params, obj)
		if idx < 0 {
			retOk = false
			return false
		}
		if retIdx == -1 {
			retIdx = idx
		} else if retIdx != idx {
			retOk = false
			return false
		}
		return true
	})
	if !retOk || !hasReturn || retIdx < 0 {
		return accDelta{}, false
	}
	accParam := params[retIdx]
	if sp, ok := st.trackable(accParam); !ok || sp.name != retSpec.name {
		return accDelta{}, false
	}
	// Simulate `accParam` starting at `[0, 0]` to extract the loop's additive delta `[0, delta]`
	// without depending on `accParam`'s caller-supplied entry bound!
	simEntry := cloneEnv(entryEnv)
	simEntry[accParam] = intInterval{spec: retSpec, sLo: 0, sHi: 0}
	simLoop := cloneEnv(simEntry)
	for v := range st.modifiedVars(loop.Body) {
		if sticky, ok := st.loopSticky[v]; ok && v != accParam {
			simLoop[v] = sticky
		} else {
			delete(simLoop, v)
		}
	}
	st.inferBoundedLoopCounters(loop, simEntry, simLoop)
	if res, has := simLoop[accParam]; has && res.sLo >= 0 && res.sHi >= res.sLo && res.sHi <= maxLenBound {
		return accDelta{paramIdx: retIdx, minD: res.sLo, maxD: res.sHi}, true
	}
	return accDelta{}, false
}

// inferNonNegStructFields runs an optimistic greatest-fixed-point analysis over immutable
// struct `rt.Int` fields and non-opaque function `rt.Int` parameters, proving invariants like
// `quicksort.Cut.At >= 0` across mutually recursive partition/qsort calls.
func (st *arithState) inferNonNegStructFields(file *ast.File) {
	if st.fieldBounds == nil {
		return
	}
	int64Spec := intSpecs["Int"]
	// 1. Collect all struct types declared in `file` and their `rt.Int` fields.
	nonNegField := map[*types.Struct]map[string]bool{}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, sp := range gd.Specs {
			ts, ok := sp.(*ast.TypeSpec)
			if !ok {
				continue
			}
			obj := st.r.info.Defs[ts.Name]
			if obj == nil || obj.Type() == nil {
				continue
			}
			sTyp, ok := obj.Type().Underlying().(*types.Struct)
			if !ok {
				continue
			}
			for i := 0; i < sTyp.NumFields(); i++ {
				f := sTyp.Field(i)
				if spF, okF := intSpecOf(f.Type()); okF && spF.name == "Int" {
					if nonNegField[sTyp] == nil {
						nonNegField[sTyp] = map[string]bool{}
					}
					nonNegField[sTyp][f.Name()] = true
				}
			}
		}
	}
	if len(nonNegField) == 0 {
		return
	}
	structOf := func(e ast.Expr) *types.Struct {
		t := st.r.info.TypeOf(e)
		if t == nil {
			return nil
		}
		u := t.Underlying()
		if p, ok := u.(*types.Pointer); ok {
			u = p.Elem().Underlying()
		}
		s, _ := u.(*types.Struct)
		return s
	}
	// Disqualify any struct field that is ever mutated by field assignment or addressed (e.g. schema setters).
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if sel, ok := ast.Unparen(l).(*ast.SelectorExpr); ok {
					if s := structOf(sel.X); s != nil && nonNegField[s] != nil {
						delete(nonNegField[s], sel.Sel.Name)
					}
				}
			}
		case *ast.IncDecStmt:
			if sel, ok := ast.Unparen(x.X).(*ast.SelectorExpr); ok {
				if s := structOf(sel.X); s != nil && nonNegField[s] != nil {
					delete(nonNegField[s], sel.Sel.Name)
				}
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if sel, ok := ast.Unparen(x.X).(*ast.SelectorExpr); ok {
					if s := structOf(sel.X); s != nil && nonNegField[s] != nil {
						delete(nonNegField[s], sel.Sel.Name)
					}
				}
			}
		}
		return true
	})

	// 2. Collect top-level non-opaque functions and their `rt.Int` params.
	byObj := map[types.Object]*ast.FuncDecl{}
	paramsOf := map[*ast.FuncDecl][]types.Object{}
	nonNegParam := map[types.Object]bool{}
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
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Name.Name == "main" || fn.Name.Name == "init" {
			continue
		}
		fnObj := st.r.info.Defs[fn.Name]
		if fnObj == nil {
			continue
		}
		byObj[fnObj] = fn
		for _, field := range fn.Type.Params.List {
			if len(field.Names) == 0 {
				paramsOf[fn] = append(paramsOf[fn], nil)
			}
			for _, nm := range field.Names {
				p := st.r.info.Defs[nm]
				paramsOf[fn] = append(paramsOf[fn], p)
				if p != nil {
					if sp, ok := st.trackable(p); ok && sp.name == "Int" {
						nonNegParam[p] = true
					}
				}
			}
		}
	}
	opaque := map[*ast.FuncDecl]bool{}
	seenCall := map[*ast.FuncDecl]bool{}
	for id, obj := range st.r.info.Uses {
		if fn := byObj[obj]; fn != nil {
			if !calledIdent[id] {
				opaque[fn] = true
			} else {
				seenCall[fn] = true
			}
		}
	}
	reachable := st.reachableFuncs(file, byObj, opaque)
	for fn, ps := range paramsOf {
		if opaque[fn] || !seenCall[fn] || !reachable[fn] {
			for _, p := range ps {
				delete(nonNegParam, p)
			}
		}
	}

	// Collect local variable assignments per function so `store := store__` and `fc__1` resolve cleanly.
	localAssigns := map[types.Object][]ast.Expr{}
	localBad := map[types.Object]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IncDecStmt:
			if o := st.r.object(x.X); o != nil {
				localBad[o] = true
			}
		case *ast.AssignStmt:
			if len(x.Lhs) != len(x.Rhs) {
				for _, l := range x.Lhs {
					if o := st.r.object(l); o != nil {
						localBad[o] = true
					}
				}
				return true
			}
			for i, l := range x.Lhs {
				if o := st.r.object(l); o != nil {
					localAssigns[o] = append(localAssigns[o], x.Rhs[i])
				}
			}
		}
		return true
	})

	var isNonNeg func(e ast.Expr, visiting map[types.Object]bool, depth int) bool
	isNonNeg = func(e ast.Expr, visiting map[types.Object]bool, depth int) bool {
		if e == nil || depth > 8 {
			return false
		}
		e = ast.Unparen(e)
		if s, _, neg, ok := st.constInt(e); ok {
			return !neg && s >= 0
		}
		switch x := e.(type) {
		case *ast.StarExpr:
			// `*new(rt.Int)` (emitted by mutual-TCO wrappers for inactive branch params) is exact 0 >= 0.
			if nc, okC := ast.Unparen(x.X).(*ast.CallExpr); okC && len(nc.Args) == 1 {
				if nid, okId := ast.Unparen(nc.Fun).(*ast.Ident); okId && nid.Name == "new" {
					if _, isB := st.r.info.Uses[nid].(*types.Builtin); isB {
						return true
					}
				}
			}
			return false
		case *ast.Ident:
			o := st.r.info.Uses[x]
			if o == nil {
				return false
			}
			if nonNegParam[o] {
				return true
			}
			if st.addressed[o] || localBad[o] {
				return false
			}
			rhsList := localAssigns[o]
			if len(rhsList) == 0 || visiting[o] {
				return false
			}
			visiting[o] = true
			defer delete(visiting, o)
			for _, rhs := range rhsList {
				if st.r.object(rhs) == o {
					continue
				}
				if !isNonNeg(rhs, visiting, depth+1) {
					return false
				}
			}
			return true
		case *ast.SelectorExpr:
			if s := structOf(x.X); s != nil && nonNegField[s] != nil && nonNegField[s][x.Sel.Name] {
				return true
			}
		case *ast.BinaryExpr:
			switch x.Op {
			case token.ADD, token.MUL:
				// Native `+`/`*` on rt.Int is only emitted by safeArith after proving no overflow.
				if sp, ok := intSpecOf(st.r.info.TypeOf(x)); ok && sp.name == "Int" {
					return isNonNeg(x.X, visiting, depth+1) && isNonNeg(x.Y, visiting, depth+1)
				}
			case token.AND:
				if s, _, neg, ok := st.constInt(x.X); ok && !neg && s >= 0 {
					return true
				}
				if s, _, neg, ok := st.constInt(x.Y); ok && !neg && s >= 0 {
					return true
				}
			case token.SHR:
				if _, _, neg, ok := st.constInt(x.Y); ok && !neg {
					return isNonNeg(x.X, visiting, depth+1)
				}
			case token.QUO, token.REM:
				if s, _, neg, ok := st.constInt(x.Y); ok && !neg && s > 0 {
					return isNonNeg(x.X, visiting, depth+1)
				}
			}
		case *ast.CallExpr:
			if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && id.Name == "len" && len(x.Args) == 1 {
				if _, isB := st.r.info.Uses[id].(*types.Builtin); isB {
					return true
				}
			}
			if len(x.Args) == 1 && isTypeConv(st.r.info, x.Fun, "Int") {
				if srcSp, ok := intSpecOf(st.r.info.TypeOf(x.Args[0])); ok && srcSp.unsigned && srcSp.uMax <= math.MaxInt64 {
					return true
				}
			}
			if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
				if pkg, okP := st.r.object(sel.X).(*types.PkgName); okP && pkg.Imported().Path() == "lang/rt" && sel.Sel.Name == "Length" {
					return true
				}
				switch sel.Sel.Name {
				case "Len", "Length", "Size", "OnesCount":
					return true
				case "Add", "Mul":
					if len(x.Args) == 1 {
						return isNonNeg(sel.X, visiting, depth+1) && isNonNeg(x.Args[0], visiting, depth+1)
					}
				case "ShiftRight":
					if len(x.Args) == 1 {
						if _, _, neg, ok := st.constInt(x.Args[0]); ok && !neg {
							return isNonNeg(sel.X, visiting, depth+1)
						}
					}
				}
			}
		}
		return false
	}

	// 3. Greatest-fixed-point convergence (drop any struct field or param with a non-proven source).
	for round := 0; round < 8; round++ {
		dropped := false
		// Check composite literal initializers for all surviving struct fields.
		ast.Inspect(file, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			s := structOf(cl)
			if s == nil || len(nonNegField[s]) == 0 {
				return true
			}
			for i, elt := range cl.Elts {
				if kv, isKV := elt.(*ast.KeyValueExpr); isKV {
					if kId, okK := kv.Key.(*ast.Ident); okK && nonNegField[s][kId.Name] {
						if !isNonNeg(kv.Value, map[types.Object]bool{}, 0) {
							delete(nonNegField[s], kId.Name)
							dropped = true
						}
					}
				} else if i < s.NumFields() {
					fname := s.Field(i).Name()
					if nonNegField[s][fname] && !isNonNeg(elt, map[types.Object]bool{}, 0) {
						delete(nonNegField[s], fname)
						dropped = true
					}
				}
			}
			return true
		})
		// Check all call sites and in-function updates for surviving params (live callers only).
		for _, d := range file.Decls {
			caller, ok := d.(*ast.FuncDecl)
			if !ok || caller.Body == nil {
				continue
			}
			if callerObj := st.r.info.Defs[caller.Name]; callerObj != nil && byObj[callerObj] != nil && !reachable[caller] {
				continue
			}
			ast.Inspect(caller.Body, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				fun := ast.Unparen(c.Fun)
				if ix, ok := fun.(*ast.IndexExpr); ok {
					fun = ix.X
				} else if ix, ok := fun.(*ast.IndexListExpr); ok {
					fun = ix.X
				}
				id, ok := fun.(*ast.Ident)
				if !ok {
					return true
				}
				callee := byObj[st.r.info.Uses[id]]
				if callee == nil || opaque[callee] {
					return true
				}
				ps := paramsOf[callee]
				for i, arg := range c.Args {
					if i >= len(ps) || ps[i] == nil || !nonNegParam[ps[i]] {
						continue
					}
					if callee == caller && st.r.object(arg) == ps[i] {
						continue
					}
					if !isNonNeg(arg, map[types.Object]bool{}, 0) {
						delete(nonNegParam, ps[i])
						dropped = true
					}
				}
				return true
			})
		}
		for p := range nonNegParam {
			if st.addressed[p] || localBad[p] {
				delete(nonNegParam, p)
				dropped = true
				continue
			}
			for _, rhs := range localAssigns[p] {
				if st.r.object(rhs) == p {
					continue
				}
				if !isNonNeg(rhs, map[types.Object]bool{}, 0) {
					delete(nonNegParam, p)
					dropped = true
					break
				}
			}
		}
		if !dropped {
			break
		}
	}

	for sTyp, fields := range nonNegField {
		if len(fields) == 0 {
			continue
		}
		st.fieldBounds[sTyp] = map[string]intInterval{}
		for fName := range fields {
			st.fieldBounds[sTyp][fName] = intInterval{spec: int64Spec, sLo: 0, sHi: int64Spec.sMax}
		}
	}
	st.nonNegParams = nonNegParam
}

// reachableFuncs computes the set of top-level functions in `byObj` reachable from
// `main`, `init`, package-level initializers, methods, or functions taken as values (`opaque`).
// Skipping unreachable functions prevents dead mutual-TCO wrappers (like `quicksort.sortAround`)
// from poisoning interprocedural bounds of live shared loops (`loop__quicksort__sortAround`).
func (st *arithState) reachableFuncs(file *ast.File, byObj map[types.Object]*ast.FuncDecl, opaque map[*ast.FuncDecl]bool) map[*ast.FuncDecl]bool {
	reach := map[*ast.FuncDecl]bool{}
	var queue []*ast.FuncDecl
	enqueue := func(fn *ast.FuncDecl) {
		if fn != nil && !reach[fn] {
			reach[fn] = true
			queue = append(queue, fn)
		}
	}
	scanNode := func(node ast.Node) {
		ast.Inspect(node, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if fn := byObj[st.r.info.Uses[id]]; fn != nil {
					enqueue(fn)
				}
			}
			return true
		})
	}
	for fn := range opaque {
		enqueue(fn)
	}
	hasMainWork := false
	for _, d := range file.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			if x.Body == nil {
				continue
			}
			if x.Recv != nil || x.Name.Name == "main" || x.Name.Name == "init" {
				if x.Name.Name == "main" && len(x.Body.List) > 0 {
					ast.Inspect(x.Body, func(n ast.Node) bool {
						if c, ok := n.(*ast.CallExpr); ok {
							if sel, okS := ast.Unparen(c.Fun).(*ast.SelectorExpr); okS && sel.Sel.Name == "SetMaxStack" {
								return true
							}
							hasMainWork = true
							return false
						}
						return !hasMainWork
					})
				}
				scanNode(x.Body)
			}
		case *ast.GenDecl:
			scanNode(x)
		}
	}
	// Unit-test snippets supply an empty `func main() {}` and test helper entry points like `run()`.
	// When `main()` has no real work, treat all functions as reachable.
	if !hasMainWork {
		for _, fn := range byObj {
			reach[fn] = true
		}
		return reach
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.Body != nil {
			scanNode(cur.Body)
		}
	}
	return reach
}

// branchlessBitOps lowers pure branchy bit-test selects into constant-time, zero-branch
// arithmetic so random-data cryptographic and bit-counting loops avoid 50% branch mispredictions:
//   - `if (x & (1<<k)) != 0 { return base ^ C }; return base`
//     -> `return base ^ (-T((uint64(x)>>k)&1) & C)`  (`crypto_aes.xtime`: -35% CPU)
//   - `if (x & m) != 0 { dst = base + 1 } else { dst = base }`
//     -> `bl__1 := x & m; dst = base + T((uint64(bl__1)|-uint64(bl__1))>>63)` (`bitops.bitsInByteLoop`)
func (r *refiner) branchlessBitOps(file *ast.File) {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		eachListIn(fn.Body, func(list []ast.Stmt) []ast.Stmt {
			list = slices.Clone(list)
			for i := 0; i < len(list); i++ {
				ifs, ok := list[i].(*ast.IfStmt)
				if !ok || ifs.Init != nil || ifs.Body == nil || len(ifs.Body.List) != 1 {
					continue
				}
				xExpr, maskExpr, bitK, nonZeroWhenTrue, okTest := r.matchBitTestCond(ifs.Cond)
				if !okTest {
					continue
				}
				// Case 1: `if cond { return eA } else { return eB }` or `if cond { return eA }; return eB`.
				if retA, okRA := ifs.Body.List[0].(*ast.ReturnStmt); okRA && len(retA.Results) == 1 {
					var retB *ast.ReturnStmt
					consumeNext := false
					if eb, okE := ifs.Else.(*ast.BlockStmt); okE && len(eb.List) == 1 {
						retB, _ = eb.List[0].(*ast.ReturnStmt)
					} else if ifs.Else == nil && i+1 < len(list) {
						if r2, ok2 := list[i+1].(*ast.ReturnStmt); ok2 {
							retB = r2
							consumeNext = true
						}
					}
					if retB != nil && len(retB.Results) == 1 {
						onExpr, offExpr := retA.Results[0], retB.Results[0]
						if !nonZeroWhenTrue {
							onExpr, offExpr = offExpr, onExpr
						}
						if pre, expr, okB := r.buildBranchlessSelect(xExpr, maskExpr, bitK, onExpr, offExpr); okB {
							repl := append(pre, &ast.ReturnStmt{Results: []ast.Expr{expr}})
							end := i + 1
							if consumeNext {
								end = i + 2
							}
							list = slices.Replace(list, i, end, repl...)
							i += len(repl) - 1
							r.counts["branchless"]++
							continue
						}
					}
				}
				// Case 2: `if cond { dst = eA } else { dst = eB }`.
				if asgA, okAA := ifs.Body.List[0].(*ast.AssignStmt); okAA && asgA.Tok == token.ASSIGN && len(asgA.Lhs) == 1 && len(asgA.Rhs) == 1 {
					if eb, okE := ifs.Else.(*ast.BlockStmt); okE && len(eb.List) == 1 {
						if asgB, okAB := eb.List[0].(*ast.AssignStmt); okAB && asgB.Tok == token.ASSIGN && len(asgB.Lhs) == 1 && len(asgB.Rhs) == 1 {
							if r.object(asgA.Lhs[0]) != nil && r.object(asgA.Lhs[0]) == r.object(asgB.Lhs[0]) {
								onExpr, offExpr := asgA.Rhs[0], asgB.Rhs[0]
								if !nonZeroWhenTrue {
									onExpr, offExpr = offExpr, onExpr
								}
								if pre, expr, okB := r.buildBranchlessSelect(xExpr, maskExpr, bitK, onExpr, offExpr); okB {
									repl := append(pre, &ast.AssignStmt{Lhs: asgA.Lhs, Tok: token.ASSIGN, Rhs: []ast.Expr{expr}})
									list = slices.Replace(list, i, i+1, repl...)
									i += len(repl) - 1
									r.counts["branchless"]++
									continue
								}
							}
						}
					}
				}
			}
			return list
		})
	}
}

// matchBitTestCond recognizes `(x & mask) != 0`, `!((x & mask) == 0)`, and `(x & mask) == 0`
// where `x` and `mask` are pure side-effect-free integer expressions. If `mask` is a single-bit
// power-of-2 constant `1 << k`, bitK is set to `k` (>= 0); otherwise bitK is -1.
func (r *refiner) matchBitTestCond(cond ast.Expr) (xExpr, maskExpr ast.Expr, bitK int, nonZeroWhenTrue, ok bool) {
	c := ast.Unparen(cond)
	negated := false
	for {
		if u, isU := c.(*ast.UnaryExpr); isU && u.Op == token.NOT {
			negated = !negated
			c = ast.Unparen(u.X)
			continue
		}
		break
	}
	bin, isBin := c.(*ast.BinaryExpr)
	if !isBin || (bin.Op != token.EQL && bin.Op != token.NEQ) {
		return nil, nil, -1, false, false
	}
	nonZero := bin.Op == token.NEQ
	if negated {
		nonZero = !nonZero
	}
	var lhs ast.Expr
	if isIntConstExpr(bin.Y, 0) {
		lhs = ast.Unparen(bin.X)
	} else if isIntConstExpr(bin.X, 0) {
		lhs = ast.Unparen(bin.Y)
	} else {
		return nil, nil, -1, false, false
	}
	andBin, isAnd := lhs.(*ast.BinaryExpr)
	if !isAnd || andBin.Op != token.AND {
		return nil, nil, -1, false, false
	}
	if _, okI := intSpecOf(r.info.TypeOf(andBin)); !okI {
		return nil, nil, -1, false, false
	}
	if !r.isPureSideEffectFree(andBin.X) || !r.isPureSideEffectFree(andBin.Y) {
		return nil, nil, -1, false, false
	}
	// Detect single-bit constant mask on either side.
	checkPow2 := func(e ast.Expr) (int, bool) {
		st := &arithState{r: r}
		s, u, neg, okC := st.constInt(e)
		if !okC || neg {
			return -1, false
		}
		var v uint64
		if s > 0 {
			v = uint64(s)
		} else {
			v = u
		}
		if v != 0 && bits.OnesCount64(v) == 1 {
			return bits.TrailingZeros64(v), true
		}
		return -1, false
	}
	if k, okK := checkPow2(andBin.Y); okK {
		return andBin.X, andBin.Y, k, nonZero, true
	}
	if k, okK := checkPow2(andBin.X); okK {
		return andBin.Y, andBin.X, k, nonZero, true
	}
	return andBin.X, andBin.Y, -1, nonZero, true
}

func (r *refiner) buildBranchlessSelect(xExpr, maskExpr ast.Expr, bitK int, onExpr, offExpr ast.Expr) ([]ast.Stmt, ast.Expr, bool) {
	t := r.info.TypeOf(offExpr)
	spec, okT := intSpecOf(t)
	if !okT || !r.isPureSideEffectFree(onExpr) || !r.isPureSideEffectFree(offExpr) {
		return nil, nil, false
	}
	onBin, isBin := ast.Unparen(onExpr).(*ast.BinaryExpr)
	if !isBin || (onBin.Op != token.XOR && onBin.Op != token.ADD) {
		return nil, nil, false
	}
	// Match `onExpr == offExpr ^ delta` or `onExpr == offExpr + 1`.
	var delta ast.Expr
	if exprTextEqual(onBin.X, offExpr) {
		delta = onBin.Y
	} else if exprTextEqual(onBin.Y, offExpr) {
		delta = onBin.X
	} else {
		return nil, nil, false
	}
	if onBin.Op == token.ADD && !isIntConstExpr(delta, 1) {
		return nil, nil, false
	}

	// Build branchless 0/1 bit of type `rt.<spec.name>`.
	var pre []ast.Stmt
	var bitExpr ast.Expr
	rtType := &ast.SelectorExpr{X: ident("rt"), Sel: ident(spec.name)}
	if bitK >= 0 {
		// `rt.T((uint64(x) >> k) & 1)`
		u64 := &ast.CallExpr{Fun: ident("uint64"), Args: []ast.Expr{cloneExprPlain(xExpr)}}
		var shifted ast.Expr = u64
		if bitK > 0 {
			shifted = &ast.BinaryExpr{X: u64, Op: token.SHR, Y: &ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(bitK)}}
		}
		bitExpr = &ast.CallExpr{
			Fun: rtType,
			Args: []ast.Expr{&ast.BinaryExpr{
				X:  parens(shifted),
				Op: token.AND,
				Y:  &ast.BasicLit{Kind: token.INT, Value: "1"},
			}},
		}
	} else {
		// `bl__N := uint64(x & mask)` -> `rt.T((bl__N | -bl__N) >> 63)`
		r.temps++
		tmp := "bl__" + strconv.Itoa(r.temps)
		pre = append(pre, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(tmp)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{&ast.CallExpr{
				Fun: ident("uint64"),
				Args: []ast.Expr{&ast.BinaryExpr{
					X:  cloneExprPlain(xExpr),
					Op: token.AND,
					Y:  cloneExprPlain(maskExpr),
				}},
			}},
		})
		bitExpr = &ast.CallExpr{
			Fun: rtType,
			Args: []ast.Expr{&ast.BinaryExpr{
				X: parens(&ast.BinaryExpr{
					X:  ident(tmp),
					Op: token.OR,
					Y:  &ast.UnaryExpr{Op: token.SUB, X: ident(tmp)},
				}),
				Op: token.SHR,
				Y:  &ast.BasicLit{Kind: token.INT, Value: "63"},
			}},
		}
	}
	if onBin.Op == token.ADD {
		return pre, &ast.BinaryExpr{X: cloneExprPlain(offExpr), Op: token.ADD, Y: bitExpr}, true
	}
	// XOR: `offExpr ^ (-bitExpr & delta)`
	mask := &ast.UnaryExpr{Op: token.SUB, X: bitExpr}
	return pre, &ast.BinaryExpr{
		X:  cloneExprPlain(offExpr),
		Op: token.XOR,
		Y:  parens(&ast.BinaryExpr{X: mask, Op: token.AND, Y: cloneExprPlain(delta)}),
	}, true
}

func exprTextEqual(a, b ast.Expr) bool {
	if a == nil || b == nil {
		return a == b
	}
	a, b = ast.Unparen(a), ast.Unparen(b)
	switch x := a.(type) {
	case *ast.Ident:
		y, ok := b.(*ast.Ident)
		return ok && x.Name == y.Name
	case *ast.BasicLit:
		y, ok := b.(*ast.BasicLit)
		return ok && x.Kind == y.Kind && x.Value == y.Value
	case *ast.UnaryExpr:
		y, ok := b.(*ast.UnaryExpr)
		return ok && x.Op == y.Op && exprTextEqual(x.X, y.X)
	case *ast.BinaryExpr:
		y, ok := b.(*ast.BinaryExpr)
		return ok && x.Op == y.Op && exprTextEqual(x.X, y.X) && exprTextEqual(x.Y, y.Y)
	case *ast.SelectorExpr:
		y, ok := b.(*ast.SelectorExpr)
		return ok && x.Sel.Name == y.Sel.Name && exprTextEqual(x.X, y.X)
	case *ast.CallExpr:
		y, ok := b.(*ast.CallExpr)
		if !ok || len(x.Args) != len(y.Args) || !exprTextEqual(x.Fun, y.Fun) {
			return false
		}
		for i := range x.Args {
			if !exprTextEqual(x.Args[i], y.Args[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func (st *arithState) collectRetIntervals(list []ast.Stmt, env rangeEnv, retSpec intSpec, joined *intInterval, hasRet, allBounded *bool) {
	for _, s := range list {
		if !*allBounded {
			return
		}
		switch x := s.(type) {
		case *ast.ReturnStmt:
			if len(x.Results) != 1 {
				*allBounded = false
				return
			}
			iv, ok := st.intervalOf(x.Results[0], env)
			if !ok || iv.spec.name != retSpec.name {
				*allBounded = false
				return
			}
			if !*hasRet {
				*joined = iv
				*hasRet = true
			} else {
				*joined = unionInterval(*joined, iv)
			}
		case *ast.AssignStmt:
			if len(x.Lhs) == len(x.Rhs) {
				for i, l := range x.Lhs {
					if o := st.r.object(l); o != nil {
						if _, ok := st.trackable(o); ok {
							if iv, ok := st.intervalOf(x.Rhs[i], env); ok {
								env[o] = iv
							} else {
								delete(env, o)
							}
						}
					}
				}
			}
		case *ast.IfStmt:
			thenEnv := cloneEnv(env)
			st.applyCond(x.Cond, true, thenEnv)
			st.collectRetIntervals(x.Body.List, thenEnv, retSpec, joined, hasRet, allBounded)
			elseEnv := cloneEnv(env)
			st.applyCond(x.Cond, false, elseEnv)
			if x.Else != nil {
				if eb, ok := x.Else.(*ast.BlockStmt); ok {
					st.collectRetIntervals(eb.List, elseEnv, retSpec, joined, hasRet, allBounded)
				} else {
					st.collectRetIntervals([]ast.Stmt{x.Else}, elseEnv, retSpec, joined, hasRet, allBounded)
				}
			}
			if leaves(x.Body) && x.Else == nil {
				clear(env)
				maps.Copy(env, elseEnv)
			}
		case *ast.ForStmt:
			entryEnv := cloneEnv(env)
			for v := range st.modifiedVars(x.Body) {
				if sticky, ok := st.loopSticky[v]; ok {
					env[v] = sticky
				} else {
					delete(env, v)
				}
			}
			st.inferBoundedLoopCounters(x, entryEnv, env)
			bodyEnv := cloneEnv(env)
			if x.Cond != nil {
				st.applyCond(x.Cond, true, bodyEnv)
			}
			st.collectRetIntervals(x.Body.List, bodyEnv, retSpec, joined, hasRet, allBounded)
		case *ast.BlockStmt:
			st.collectRetIntervals(x.List, env, retSpec, joined, hasRet, allBounded)
		}
	}
}
