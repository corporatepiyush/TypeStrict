// Byte-generation fusion (`fastBytes`) and TCO list-accumulator sinking (`sinkListAccumulators`).
//
// Wave 6 eliminated persistent List/Dict copies across the corpus, leaving owned slice
// accumulation (`List[string].AppendOwned`, `List[U8].AppendOwned`, `List[Bytes].AppendOwned`),
// `PackBytes(Generate(...))`, and O(n^2) recursive byte-padding (`zeros(n)`) as the top
// remaining heap allocators across parsers, encoders, and formatters (`date_format_tofte`,
// `base64`, `jsondoc`, `jsongrammar`, `string_unpack`, `string_fasta`, `md5`, `sha256`,
// `sync_fs`, `async_fs`).
//
// Two sound Stage-2 passes eliminate these intermediate allocations:
//  1. `fastBytes`:
//     - Fuses `rt.PackBytes(rt.Generate(n, f))` -> `rt.GenerateBytes(n, f)` (single alloc,
//     zero intermediate `List[U8]`, zero double-copy).
//     - Rewrites recursive constant-byte padding
//     `func zeros(ctx__, n rt.Int) rt.Bytes { if n <= 0 { return rt.NoBytes }; return b.Concat(zeros(ctx__, n - 1)) }`
//     into `return rt.RepeatBytes(b, n)` (O(n) single alloc instead of O(n^2)).
//  2. `sinkListAccumulators`:
//     - Case 1 (TCO `List[string]` -> `rt.Builder`): replaces a TCO loop's owned `List[string]`
//     accumulator that starts empty at every caller and is only consumed by `rt.Join(out, "")`
//     with a local `rt.Builder` (`WriteString` / `String()`).
//     - Case 2 (TCO `List[U8]` + `rt.PackBytes` -> `rt.Builder`): replaces a TCO loop returning
//     `List[U8]` where every caller immediately wraps `rt.PackBytes(fn(..., rt.ListOf[rt.U8]()))`
//     with a local `rt.Builder` (`AddU8` / `Bytes()`), dropping both `List[U8]` and `PackBytes`.
//     - Case 3 (Mutual-TCO `List[Bytes]` -> `rt.Builder`): replaces a mutual-TCO state machine's
//     `List[Bytes]` chunk list (always initialized empty at every external wrapper call and
//     consumed only by `rt.JoinBytes(parts)` or a dedicated `if parts.Len() == 0 { last } else
//     { rt.JoinBytes(parts.AppendOwned(last)) }` finisher) with one local `rt.Builder`
//     (`WriteBytes` / `Bytes()`). Unescaped fast paths touch zero heap memory!
package refine

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
)

// ---- 1. fastBytes: PackBytes(Generate(...)) fusion & recursive zeros(n) -> RepeatBytes ----

func (r *refiner) fastBytes(file *ast.File) {
	// First rewrite recursive repeated-byte helpers `zeros(n)` -> `rt.RepeatBytes(b, n)` so
	// callers passing `zeros(ctx__, gap)` inside `rt.JoinBytes(rt.ListOf(...))` can be sunk
	// straight into `bb__.WriteRepeatByte(u, gap)` with zero intermediate buffer allocation.
	repeatFuncs := map[types.Object]ast.Expr{} // fnObj -> single-byte U8 expression for `zeros(ctx__, n)`
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			r.rewriteRepeatBytesFunc(fn)
			if u8 := r.matchRepeatByteFunc(fn); u8 != nil {
				if fnObj := r.info.Defs[fn.Name]; fnObj != nil {
					repeatFuncs[fnObj] = u8
				}
			}
		}
	}

	// Fuse:
	//  - `rt.Sha256(a.Concat(b))` / `rt.Sha256(rt.JoinBytes(rt.ListOf(a, b)))` -> `rt.Sha256Concat2(a, b)`
	//  - `rt.Sha256(a.Concat(b).Concat(c))` / `rt.Sha256(rt.JoinBytes(rt.ListOf(a, b, c)))` -> `rt.Sha256Concat3(a, b, c)`
	//  - `rt.PackBytes(rt.Generate(n, f))` -> `rt.GenerateBytes(n, f)`
	//  - `rt.PackBytes(rt.Filled(n, b))` -> `rt.RepeatBytes(rt.ByteOf(b), n)`
	//  - `rt.PackBytes(rt.ListOf[rt.U8](b0..bk))` (k = 2..4) -> `rt.Bytes2/3/4(b0..bk)`
	//  - `rt.JoinBytes(rt.ListOf[T](e1..ek).Map[rt.Bytes](func(x T) rt.Bytes { return rt.Word32be(x) }))`
	//    -> single-alloc `rt.Builder` writing each element directly from stack (`sha256.sha`)
	//  - `rt.JoinBytes(rt.ListOf[rt.Bytes](e1..ek))` -> single-alloc pre-grown `rt.Builder`
	//    flattening nested `.Concat(...)` and sinking `ByteOf`, `Word32be`, `Int32be`, `Word16be`,
	//    `Int16be`, `RepeatBytes(ByteOf)` and `zeros(ctx__, n)` without intermediate slices/strings.
	var rw func(e ast.Expr) ast.Expr
	rw = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		// Match `rt.Sha256(a.Concat(b)[.Concat(c)])` and `rt.Sha256(rt.JoinBytes(rt.ListOf(a, b[, c])))`
		// BEFORE lowering inner `JoinBytes` into an `rt.Builder` IIFE, so hashing 2 or 3 concatenated
		// byte slices avoids allocating any intermediate buffer at all (`hmac_hkdf`, Merkle trees).
		if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 {
			if sel, okS := ast.Unparen(c.Fun).(*ast.SelectorExpr); okS && sel.Sel.Name == "Sha256" && isRTPkg(r, sel.X) {
				if parts := r.matchSha256ConcatParts(c.Args[0]); len(parts) == 2 || len(parts) == 3 {
					for i := range parts {
						parts[i] = rw(parts[i])
					}
					fnName := "Sha256Concat2"
					if len(parts) == 3 {
						fnName = "Sha256Concat3"
					}
					r.counts["fast-bytes"]++
					return &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident(fnName)},
						Args: parts,
					}
				}
			}
		}
		walkExprChildren(e, rw)
		c, ok := e.(*ast.CallExpr)
		if !ok || len(c.Args) != 1 {
			return e
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok || !isRTPkg(r, sel.X) {
			return e
		}
		if sel.Sel.Name == "JoinBytes" {
			if lowered := r.lowerJoinBytesListOf(c.Args[0], repeatFuncs); lowered != nil {
				r.counts["fast-bytes"]++
				return lowered
			}
			return e
		}
		if sel.Sel.Name != "PackBytes" {
			return e
		}
		// Fuse `rt.PackBytes(rt.ListOf[rt.U8](b0..bk))` (k = 2..4) -> `rt.Bytes2/3/4(b0..bk)` (zero slice alloc).
		if u8Args := r.matchListOfArgs(c.Args[0]); len(u8Args) >= 2 && len(u8Args) <= 4 {
			names := map[int]string{2: "Bytes2", 3: "Bytes3", 4: "Bytes4"}
			r.counts["fast-bytes"]++
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident(names[len(u8Args)])},
				Args: u8Args,
			}
		}
		inner, ok := ast.Unparen(c.Args[0]).(*ast.CallExpr)
		if !ok || len(inner.Args) != 2 {
			return e
		}
		ifun := ast.Unparen(inner.Fun)
		if ix, isIx := ifun.(*ast.IndexExpr); isIx {
			ifun = ast.Unparen(ix.X)
		}
		isel, ok := ifun.(*ast.SelectorExpr)
		if !ok || !isRTPkg(r, isel.X) {
			return e
		}
		if isel.Sel.Name == "Generate" {
			r.counts["fast-bytes"]++
			return &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("GenerateBytes")},
				Args: inner.Args,
			}
		}
		// Fuse `rt.PackBytes(rt.Filled(n, b))` -> `rt.RepeatBytes(rt.ByteOf(b), n)`!
		if isel.Sel.Name == "Filled" {
			r.counts["fast-bytes"]++
			return &ast.CallExpr{
				Fun: &ast.SelectorExpr{X: ident("rt"), Sel: ident("RepeatBytes")},
				Args: []ast.Expr{
					&ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("ByteOf")},
						Args: []ast.Expr{inner.Args[1]},
					},
					inner.Args[0],
				},
			}
		}
		return e
	}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			rewriteNodeExprs(fn.Body, rw)
			r.fuseJoinByteMapLoops(fn.Body)
		}
	}
}

// fuseJoinByteMapLoops fuses the 3-statement pattern produced by `list.map((x) => byteOf(e)).joinBytes`:
//
//	t4 := make([]rt.Bytes, len(src))
//	for idx, elem := range src { t4[idx] = rt.ByteOf(u8Expr) }
//	return rt.JoinBytes(rt.ListOf(t4...))   // or `dst := rt.JoinBytes(rt.ListOf(t4...))`
//
// into a stack-backed `[32]byte` buffer (falling back to heap `make([]byte, n)` for `n > 32`)
// followed by `rt.Utf8(string(buf))`, eliminating the `[]rt.Bytes` slice allocation and
// `strings.Builder` copy completely (`md5.little`: 22 MB -> 0 MB intermediate slice allocs).
func (r *refiner) fuseJoinByteMapLoops(body *ast.BlockStmt) {
	eachListIn(body, func(list []ast.Stmt) []ast.Stmt {
		list = slices.Clone(list)
		for i := 0; i+2 < len(list); i++ {
			mk, ok0 := list[i].(*ast.AssignStmt)
			rng, ok1 := list[i+1].(*ast.RangeStmt)
			if !ok0 || !ok1 || mk.Tok != token.DEFINE || len(mk.Lhs) != 1 || len(mk.Rhs) != 1 {
				continue
			}
			sliceId, okId := mk.Lhs[0].(*ast.Ident)
			if !okId {
				continue
			}
			sliceObj := r.info.Defs[sliceId]
			if sliceObj == nil {
				continue
			}
			// Match `sliceId := make([]rt.Bytes, len(srcExpr))`.
			mkCall, okMk := ast.Unparen(mk.Rhs[0]).(*ast.CallExpr)
			if !okMk || len(mkCall.Args) != 2 {
				continue
			}
			mkFun, okFun := ast.Unparen(mkCall.Fun).(*ast.Ident)
			if !okFun || mkFun.Name != "make" {
				continue
			}
			arrT, okArr := mkCall.Args[0].(*ast.ArrayType)
			if !okArr || arrT.Len != nil {
				continue
			}
			eltSel, okElt := arrT.Elt.(*ast.SelectorExpr)
			if !okElt || eltSel.Sel.Name != "Bytes" || !isRTPkg(r, eltSel.X) {
				continue
			}
			lenCall, okLen := ast.Unparen(mkCall.Args[1]).(*ast.CallExpr)
			if !okLen || len(lenCall.Args) != 1 {
				continue
			}
			lenId, okLenId := ast.Unparen(lenCall.Fun).(*ast.Ident)
			if !okLenId || lenId.Name != "len" {
				continue
			}
			srcExpr := ast.Unparen(lenCall.Args[0])
			// Verify `srcExpr` is a pure simple `id` or `id.Items` matching `rng.X`.
			srcKey := simpleSliceExprKey(r, srcExpr)
			if srcKey == "" || srcKey != simpleSliceExprKey(r, ast.Unparen(rng.X)) {
				continue
			}
			// Match `for idx, elem := range src { [prefix...]; sliceId[idx] = rt.ByteOf(u8Expr) }`.
			if rng.Tok != token.DEFINE || rng.Body == nil || len(rng.Body.List) == 0 {
				continue
			}
			idxId, okIdx := rng.Key.(*ast.Ident)
			if !okIdx || idxId.Name == "_" {
				continue
			}
			prefixStmts := rng.Body.List[:len(rng.Body.List)-1]
			badPrefix := false
			for _, ps := range prefixStmts {
				if r.uses(ps, sliceObj) {
					badPrefix = true
					break
				}
				ast.Inspect(ps, func(n ast.Node) bool {
					if badPrefix {
						return false
					}
					if _, isLit := n.(*ast.FuncLit); isLit {
						return false
					}
					switch n.(type) {
					case *ast.ReturnStmt, *ast.BranchStmt, *ast.DeferStmt:
						badPrefix = true
						return false
					}
					return true
				})
				if badPrefix {
					break
				}
			}
			if badPrefix {
				continue
			}
			bodyAsg, okBA := rng.Body.List[len(rng.Body.List)-1].(*ast.AssignStmt)
			if !okBA || bodyAsg.Tok != token.ASSIGN || len(bodyAsg.Lhs) != 1 || len(bodyAsg.Rhs) != 1 {
				continue
			}
			lhsIx, okIx := bodyAsg.Lhs[0].(*ast.IndexExpr)
			if !okIx || r.object(lhsIx.X) != sliceObj || r.object(lhsIx.Index) != r.info.Defs[idxId] {
				continue
			}
			boCall, okBO := ast.Unparen(bodyAsg.Rhs[0]).(*ast.CallExpr)
			if !okBO || len(boCall.Args) != 1 {
				continue
			}
			boSel, okBOS := ast.Unparen(boCall.Fun).(*ast.SelectorExpr)
			if !okBOS || boSel.Sel.Name != "ByteOf" || !isRTPkg(r, boSel.X) {
				continue
			}
			if r.uses(boCall.Args[0], sliceObj) {
				continue
			}
			// Match `return rt.JoinBytes(rt.ListOf(sliceId...))` or `dst := rt.JoinBytes(rt.ListOf(sliceId...))`.
			isJoinOfSlice := func(e ast.Expr) bool {
				jc, ok := ast.Unparen(e).(*ast.CallExpr)
				if !ok || len(jc.Args) != 1 {
					return false
				}
				jsel, ok := ast.Unparen(jc.Fun).(*ast.SelectorExpr)
				if !ok || jsel.Sel.Name != "JoinBytes" || !isRTPkg(r, jsel.X) {
					return false
				}
				lc, ok := ast.Unparen(jc.Args[0]).(*ast.CallExpr)
				if !ok || len(lc.Args) != 1 || !lc.Ellipsis.IsValid() || r.object(lc.Args[0]) != sliceObj {
					return false
				}
				lfun := ast.Unparen(lc.Fun)
				if ix, ok := lfun.(*ast.IndexExpr); ok {
					lfun = ast.Unparen(ix.X)
				}
				lsel, ok := lfun.(*ast.SelectorExpr)
				return ok && lsel.Sel.Name == "ListOf" && isRTPkg(r, lsel.X)
			}
			var setFinal func(expr ast.Expr) ast.Stmt
			switch st2 := list[i+2].(type) {
			case *ast.ReturnStmt:
				if len(st2.Results) != 1 || !isJoinOfSlice(st2.Results[0]) {
					continue
				}
				setFinal = func(e ast.Expr) ast.Stmt { return &ast.ReturnStmt{Results: []ast.Expr{e}} }
			case *ast.AssignStmt:
				if len(st2.Lhs) != 1 || len(st2.Rhs) != 1 || !isJoinOfSlice(st2.Rhs[0]) {
					continue
				}
				// Ensure sliceObj is never used after statement i+2.
				usedLater := false
				for j := i + 3; j < len(list); j++ {
					if r.uses(list[j], sliceObj) {
						usedLater = true
						break
					}
				}
				if usedLater {
					continue
				}
				orig := st2
				setFinal = func(e ast.Expr) ast.Stmt {
					return &ast.AssignStmt{Lhs: orig.Lhs, Tok: orig.Tok, Rhs: []ast.Expr{e}}
				}
			default:
				continue
			}

			r.temps++
			nName := "jb__n" + strconv.Itoa(r.temps)
			stkName := "jb__stk" + strconv.Itoa(r.temps)
			bufName := "jb__buf" + strconv.Itoa(r.temps)
			lenSrc := &ast.CallExpr{Fun: ident("len"), Args: []ast.Expr{cloneExprPlain(srcExpr)}}
			initN := &ast.AssignStmt{Lhs: []ast.Expr{ident(nName)}, Tok: token.DEFINE, Rhs: []ast.Expr{lenSrc}}
			declStk := &ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{
				&ast.ValueSpec{Names: []*ast.Ident{ident(stkName)}, Type: &ast.ArrayType{
					Len: &ast.BasicLit{Kind: token.INT, Value: "32"},
					Elt: ident("byte"),
				}},
			}}}
			declBuf := &ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{
				&ast.ValueSpec{Names: []*ast.Ident{ident(bufName)}, Type: &ast.ArrayType{Elt: ident("byte")}},
			}}}
			pickBuf := &ast.IfStmt{
				Cond: &ast.BinaryExpr{X: ident(nName), Op: token.LEQ, Y: &ast.BasicLit{Kind: token.INT, Value: "32"}},
				Body: &ast.BlockStmt{List: []ast.Stmt{
					&ast.AssignStmt{Lhs: []ast.Expr{ident(bufName)}, Tok: token.ASSIGN, Rhs: []ast.Expr{
						&ast.SliceExpr{X: ident(stkName), High: ident(nName)},
					}},
				}},
				Else: &ast.BlockStmt{List: []ast.Stmt{
					&ast.AssignStmt{Lhs: []ast.Expr{ident(bufName)}, Tok: token.ASSIGN, Rhs: []ast.Expr{
						&ast.CallExpr{Fun: ident("make"), Args: []ast.Expr{&ast.ArrayType{Elt: ident("byte")}, ident(nName)}},
					}},
				}},
			}
			loopBody := append(slices.Clone(prefixStmts), &ast.AssignStmt{
				Lhs: []ast.Expr{&ast.IndexExpr{X: ident(bufName), Index: ident(idxId.Name)}},
				Tok: token.ASSIGN,
				Rhs: []ast.Expr{&ast.CallExpr{Fun: ident("byte"), Args: []ast.Expr{boCall.Args[0]}}},
			})
			newLoop := &ast.RangeStmt{
				Key:   rng.Key,
				Value: rng.Value,
				Tok:   token.DEFINE,
				X:     rng.X,
				Body:  &ast.BlockStmt{List: loopBody},
			}
			finalExpr := &ast.CallExpr{
				Fun: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Utf8")},
				Args: []ast.Expr{
					&ast.CallExpr{Fun: ident("string"), Args: []ast.Expr{ident(bufName)}},
				},
			}
			repl := []ast.Stmt{initN, declStk, declBuf, pickBuf, newLoop, setFinal(finalExpr)}
			list = slices.Replace(list, i, i+3, repl...)
			i += len(repl) - 1
			r.counts["fast-bytes"]++
		}
		return list
	})
}

func simpleSliceExprKey(r *refiner, e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		if o := r.info.Uses[x]; o != nil {
			return "id:" + o.Name() + ":" + strconv.Itoa(int(o.Pos()))
		}
	case *ast.SelectorExpr:
		if id, ok := ast.Unparen(x.X).(*ast.Ident); ok {
			if o := r.info.Uses[id]; o != nil {
				return "sel:" + o.Name() + ":" + strconv.Itoa(int(o.Pos())) + "." + x.Sel.Name
			}
		}
	}
	return ""
}

// matchRepeatByteFunc reports the constant U8 expression `u` if `fn` has body
// `return rt.RepeatBytes(rt.ByteOf(u), n)` (where `fn` takes `(ctx__ rt.Env, n rt.Int)`).
func (r *refiner) matchRepeatByteFunc(fn *ast.FuncDecl) ast.Expr {
	if fn.Recv != nil || fn.Body == nil || len(fn.Body.List) != 1 || fn.Type.Params == nil {
		return nil
	}
	var params []types.Object
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			params = append(params, r.info.Defs[nm])
		}
	}
	if len(params) != 2 || params[0] == nil || params[1] == nil || params[0].Name() != "ctx__" {
		return nil
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	c, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || len(c.Args) != 2 {
		return nil
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "RepeatBytes" || !isRTPkgOrSynth(r, sel.X) {
		return nil
	}
	// Note: `c.Args[1]` may be freshly synthesized by `rewriteRepeatBytesFunc` in the same pass,
	// so match by `object` or identical parameter name when unresolved.
	if r.object(c.Args[1]) != params[1] {
		if id, isId := ast.Unparen(c.Args[1]).(*ast.Ident); !isId || id.Name != params[1].Name() || r.info.Uses[id] != nil {
			return nil
		}
	}
	bc, ok := ast.Unparen(c.Args[0]).(*ast.CallExpr)
	if !ok || len(bc.Args) != 1 {
		return nil
	}
	bsel, ok := ast.Unparen(bc.Fun).(*ast.SelectorExpr)
	if !ok || bsel.Sel.Name != "ByteOf" || !isRTPkgOrSynth(r, bsel.X) {
		return nil
	}
	if r.uses(bc.Args[0], params[0]) || r.uses(bc.Args[0], params[1]) {
		return nil
	}
	return bc.Args[0]
}

func isRTPkgOrSynth(r *refiner, e ast.Expr) bool {
	if isRTPkg(r, e) {
		return true
	}
	if id, ok := ast.Unparen(e).(*ast.Ident); ok && id.Name == "rt" && r.info.Uses[id] == nil {
		return true
	}
	return false
}

// bytePackMethod maps `rt.<Name>` single-arg binary packers to `(BuilderMethod, byteWidth)`.
var bytePackMethod = map[string]struct {
	method string
	width  int
}{
	"ByteOf":   {"AddU8", 1},
	"Int16be":  {"WriteInt16be", 2},
	"Word16be": {"WriteWord16be", 2},
	"Int32be":  {"WriteInt32be", 4},
	"Word32be": {"WriteWord32be", 4},
}

// lowerJoinBytesListOf rewrites fixed-arity binary frame builders into a single pre-sized
// `rt.Builder` IIFE (eliminating the temporary `ListOf` slice, `.Map` slice, and every
// intermediate `Word32be`/`Int32be`/`ByteOf`/`RepeatBytes` string allocation):
//  1. `rt.JoinBytes(rt.ListOf[T](e1..ek).Map[rt.Bytes](func(x T) rt.Bytes { return rt.Word32be(x) }))`
//  2. `rt.JoinBytes(rt.ListOf[rt.Bytes](e1..ek))` (when `k >= 2` and at least one piece is
//     a sinkable packer/repeat or `k >= 2` avoids allocating the `[]rt.Bytes` slice!)
func (r *refiner) lowerJoinBytesListOf(arg ast.Expr, repeatFuncs map[types.Object]ast.Expr) ast.Expr {
	arg = ast.Unparen(arg)
	// Pattern A: `rt.ListOf[T](e1..ek).Map[rt.Bytes](func(x T) rt.Bytes { return rt.Word32be(x) })`
	if mc, ok := arg.(*ast.CallExpr); ok && len(mc.Args) == 1 {
		mfun := ast.Unparen(mc.Fun)
		if ix, isIx := mfun.(*ast.IndexExpr); isIx {
			mfun = ast.Unparen(ix.X)
		}
		if msel, isSel := mfun.(*ast.SelectorExpr); isSel && msel.Sel.Name == "Map" {
			if listArgs := r.matchListOfArgs(msel.X); len(listArgs) >= 1 {
				if lit, isLit := ast.Unparen(mc.Args[0]).(*ast.FuncLit); isLit && lit.Body != nil && len(lit.Body.List) == 1 {
					if packName := r.matchUnaryBytePackLambda(lit); packName != "" {
						info := bytePackMethod[packName]
						stmts := []ast.Stmt{
							&ast.DeclStmt{Decl: &ast.GenDecl{
								Tok: token.VAR,
								Specs: []ast.Spec{&ast.ValueSpec{
									Names: []*ast.Ident{ident("bb__")},
									Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
								}},
							}},
							&ast.ExprStmt{X: &ast.CallExpr{
								Fun:  &ast.SelectorExpr{X: ident("bb__"), Sel: ident("Grow")},
								Args: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(len(listArgs) * info.width)}},
							}},
						}
						for _, el := range listArgs {
							stmts = append(stmts, &ast.ExprStmt{X: &ast.CallExpr{
								Fun:  &ast.SelectorExpr{X: ident("bb__"), Sel: ident(info.method)},
								Args: []ast.Expr{el},
							}})
						}
						stmts = append(stmts, &ast.ReturnStmt{Results: []ast.Expr{
							&ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("bb__"), Sel: ident("Bytes")}},
						}})
						return &ast.CallExpr{
							Fun: &ast.FuncLit{
								Type: &ast.FuncType{
									Params:  &ast.FieldList{},
									Results: &ast.FieldList{List: []*ast.Field{{Type: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Bytes")}}}},
								},
								Body: &ast.BlockStmt{List: stmts},
							},
						}
					}
				}
			}
		}
	}

	// Pattern B: `rt.ListOf[rt.Bytes](e1..ek)` (k >= 2).
	// Flatten any nested `a.Concat(b)` inside the list items (e.g. inlined `word64be` ->
	// `rt.Word32be(hi).Concat(rt.Word32be(lo))`) so every fixed-width packer sinks directly
	// into `bb__.WriteWord32be` without intermediate 4-byte or 8-byte strings.
	rawListArgs := r.matchListOfArgs(arg)
	if len(rawListArgs) < 2 {
		return nil
	}
	var listArgs []ast.Expr
	for _, el := range rawListArgs {
		listArgs = append(listArgs, r.flattenBytesConcat(el)...)
	}
	// Evaluate every piece's operands left-to-right into locals FIRST so trap/call order
	// matches `rt.ListOf(e1, ..., ek)` identically, then compute exact capacity -> 1 alloc!
	type piece struct {
		kind    string // "bytes", "pack", "repeat"
		method  string
		width   int
		valName string
		u8Name  string
		nName   string
	}
	var pieces []piece
	var stmts []ast.Stmt
	constBytes := 0
	var dynLenTerms []ast.Expr
	for i, el := range listArgs {
		el = ast.Unparen(el)
		// Check `rt.ByteOf(u)` / `rt.Word32be(w)` / `rt.Int32be(w)` / `rt.Word16be(w)` / `rt.Int16be(w)`
		if pc, ok := el.(*ast.CallExpr); ok && len(pc.Args) == 1 {
			if psel, okS := ast.Unparen(pc.Fun).(*ast.SelectorExpr); okS && isRTPkg(r, psel.X) {
				if info, isPack := bytePackMethod[psel.Sel.Name]; isPack {
					nm := fmt.Sprintf("jb__%d", i)
					stmts = append(stmts, &ast.AssignStmt{
						Lhs: []ast.Expr{ident(nm)},
						Tok: token.DEFINE,
						Rhs: []ast.Expr{pc.Args[0]},
					})
					pieces = append(pieces, piece{kind: "pack", method: info.method, width: info.width, valName: nm})
					constBytes += info.width
					continue
				}
			}
		}
		// Check `rt.RepeatBytes(rt.ByteOf(u), n)` or call to a proven `zeros(ctx__, n)` helper.
		if u8Expr, nExpr, okRep := r.matchRepeatByteExpr(el, repeatFuncs); okRep {
			uNm := fmt.Sprintf("jbu__%d", i)
			nNm := fmt.Sprintf("jbn__%d", i)
			stmts = append(stmts,
				&ast.AssignStmt{Lhs: []ast.Expr{ident(uNm)}, Tok: token.DEFINE, Rhs: []ast.Expr{u8Expr}},
				&ast.AssignStmt{Lhs: []ast.Expr{ident(nNm)}, Tok: token.DEFINE, Rhs: []ast.Expr{nExpr}},
			)
			pieces = append(pieces, piece{kind: "repeat", u8Name: uNm, nName: nNm})
			// Add `max(0, int(nNm))` via `if jbn__ > 0 { total__ += int(jbn__) }`
			dynLenTerms = append(dynLenTerms, ident(nNm))
			continue
		}
		// Generic `rt.Bytes` expression.
		nm := fmt.Sprintf("jb__%d", i)
		stmts = append(stmts, &ast.AssignStmt{
			Lhs: []ast.Expr{ident(nm)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{el},
		})
		pieces = append(pieces, piece{kind: "bytes", valName: nm})
	}

	// Build exact capacity calculation: `total__ := constBytes + int(jb__0.Length()) + ...`
	var totalExpr ast.Expr = &ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(constBytes)}
	for _, p := range pieces {
		if p.kind == "bytes" {
			lenTerm := &ast.CallExpr{
				Fun: ident("int"),
				Args: []ast.Expr{&ast.CallExpr{
					Fun: &ast.SelectorExpr{X: ident(p.valName), Sel: ident("Length")},
				}},
			}
			totalExpr = &ast.BinaryExpr{X: totalExpr, Op: token.ADD, Y: lenTerm}
		}
	}
	stmts = append(stmts, &ast.AssignStmt{
		Lhs: []ast.Expr{ident("total__")},
		Tok: token.DEFINE,
		Rhs: []ast.Expr{totalExpr},
	})
	for _, nId := range dynLenTerms {
		stmts = append(stmts, &ast.IfStmt{
			Cond: &ast.BinaryExpr{X: nId, Op: token.GTR, Y: &ast.BasicLit{Kind: token.INT, Value: "0"}},
			Body: &ast.BlockStmt{List: []ast.Stmt{
				&ast.AssignStmt{
					Lhs: []ast.Expr{ident("total__")},
					Tok: token.ADD_ASSIGN,
					Rhs: []ast.Expr{&ast.CallExpr{Fun: ident("int"), Args: []ast.Expr{nId}}},
				},
			}},
		})
	}
	stmts = append(stmts,
		&ast.DeclStmt{Decl: &ast.GenDecl{
			Tok: token.VAR,
			Specs: []ast.Spec{&ast.ValueSpec{
				Names: []*ast.Ident{ident("bb__")},
				Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
			}},
		}},
		&ast.ExprStmt{X: &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: ident("bb__"), Sel: ident("Grow")},
			Args: []ast.Expr{ident("total__")},
		}},
	)
	for _, p := range pieces {
		switch p.kind {
		case "bytes":
			stmts = append(stmts, &ast.ExprStmt{X: &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident("bb__"), Sel: ident("WriteBytes")},
				Args: []ast.Expr{ident(p.valName)},
			}})
		case "pack":
			stmts = append(stmts, &ast.ExprStmt{X: &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident("bb__"), Sel: ident(p.method)},
				Args: []ast.Expr{ident(p.valName)},
			}})
		case "repeat":
			stmts = append(stmts, &ast.ExprStmt{X: &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident("bb__"), Sel: ident("WriteRepeatByte")},
				Args: []ast.Expr{ident(p.u8Name), ident(p.nName)},
			}})
		}
	}
	stmts = append(stmts, &ast.ReturnStmt{Results: []ast.Expr{
		&ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("bb__"), Sel: ident("Bytes")}},
	}})
	return &ast.CallExpr{
		Fun: &ast.FuncLit{
			Type: &ast.FuncType{
				Params:  &ast.FieldList{},
				Results: &ast.FieldList{List: []*ast.Field{{Type: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Bytes")}}}},
			},
			Body: &ast.BlockStmt{List: stmts},
		},
	}
}

func (r *refiner) matchListOfArgs(e ast.Expr) []ast.Expr {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || c.Ellipsis != token.NoPos {
		return nil
	}
	fun := ast.Unparen(c.Fun)
	if ix, isIx := fun.(*ast.IndexExpr); isIx {
		fun = ast.Unparen(ix.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "ListOf" || !isRTPkg(r, sel.X) {
		return nil
	}
	return c.Args
}

func (r *refiner) matchUnaryBytePackLambda(lit *ast.FuncLit) string {
	if lit.Type.Params == nil || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 1 {
		return ""
	}
	paramObj := r.info.Defs[lit.Type.Params.List[0].Names[0]]
	if paramObj == nil {
		return ""
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return ""
	}
	c, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 || r.object(c.Args[0]) != paramObj {
		return ""
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || !isRTPkg(r, sel.X) {
		return ""
	}
	if _, okP := bytePackMethod[sel.Sel.Name]; okP {
		return sel.Sel.Name
	}
	return ""
}

func (r *refiner) matchRepeatByteExpr(e ast.Expr, repeatFuncs map[types.Object]ast.Expr) (ast.Expr, ast.Expr, bool) {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return nil, nil, false
	}
	if len(c.Args) == 2 {
		if sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr); isSel && sel.Sel.Name == "RepeatBytes" && isRTPkg(r, sel.X) {
			if bc, isBC := ast.Unparen(c.Args[0]).(*ast.CallExpr); isBC && len(bc.Args) == 1 {
				if bsel, isBS := ast.Unparen(bc.Fun).(*ast.SelectorExpr); isBS && bsel.Sel.Name == "ByteOf" && isRTPkg(r, bsel.X) {
					return bc.Args[0], c.Args[1], true
				}
			}
		}
		if id, isId := ast.Unparen(c.Fun).(*ast.Ident); isId {
			if u8, okF := repeatFuncs[r.info.Uses[id]]; okF {
				return cloneSimpleExpr(u8), c.Args[1], true
			}
		}
	}
	return nil, nil, false
}

// cloneSimpleExpr duplicates a pure constant/identifier expression so reusing a repeat-byte
// literal across multiple call sites never shares mutable AST nodes.
func cloneSimpleExpr(e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case *ast.Ident:
		return ident(x.Name)
	case *ast.BasicLit:
		return &ast.BasicLit{Kind: x.Kind, Value: x.Value}
	case *ast.ParenExpr:
		return &ast.ParenExpr{X: cloneSimpleExpr(x.X)}
	case *ast.SelectorExpr:
		return &ast.SelectorExpr{X: cloneSimpleExpr(x.X), Sel: ident(x.Sel.Name)}
	case *ast.CallExpr:
		args := make([]ast.Expr, len(x.Args))
		for i, a := range x.Args {
			args[i] = cloneSimpleExpr(a)
		}
		return &ast.CallExpr{Fun: cloneSimpleExpr(x.Fun), Args: args}
	default:
		return e
	}
}

func isRTPkg(r *refiner, e ast.Expr) bool {
	pkg, ok := r.object(e).(*types.PkgName)
	return ok && pkg.Imported().Path() == "lang/rt"
}

// rewriteRepeatBytesFunc recognizes:
//
//	func f(ctx__ rt.Env, n rt.Int) rt.Bytes {
//	    if n <= rt.Int(0) { return rt.NoBytes }
//	    return unitExpr.Concat(f(ctx__, n - rt.Int(1)))
//	}
//
// (where unitExpr is pure and independent of `n`, e.g. `rt.ByteOf(rt.U8(0))`),
// and replaces the O(n^2) recursion with `return rt.RepeatBytes(unitExpr, n)`.
func (r *refiner) rewriteRepeatBytesFunc(fn *ast.FuncDecl) {
	if fn.Recv != nil || fn.Body == nil || fn.Type.Params == nil || fn.Type.Results == nil {
		return
	}
	fnObj := r.info.Defs[fn.Name]
	if fnObj == nil {
		return
	}
	sig, ok := fnObj.Type().(*types.Signature)
	if !ok || sig.Results().Len() != 1 || !library(sig.Results().At(0).Type(), "Bytes") {
		return
	}
	var params []types.Object
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			params = append(params, r.info.Defs[nm])
		}
	}
	if len(params) != 2 || params[0] == nil || params[1] == nil || params[0].Name() != "ctx__" {
		return
	}
	nObj := params[1]
	if spec, ok := intSpecOf(nObj.Type()); !ok || spec.name != "Int" {
		return
	}
	// Strip leading rt.Check(ctx__) / blank discards if present.
	stmts := fn.Body.List
	start := 0
	for start < len(stmts) && isRTCheck(r, stmts[start]) {
		start++
	}
	stmts = stmts[start:]
	var ifs *ast.IfStmt
	var ret1 *ast.ReturnStmt
	if len(stmts) == 2 {
		var ok1, ok2 bool
		ifs, ok1 = stmts[0].(*ast.IfStmt)
		ret1, ok2 = stmts[1].(*ast.ReturnStmt)
		if !ok1 || !ok2 || ifs.Init != nil || ifs.Else != nil || len(ifs.Body.List) != 1 {
			return
		}
	} else if len(stmts) == 1 {
		var ok1 bool
		ifs, ok1 = stmts[0].(*ast.IfStmt)
		if !ok1 || ifs.Init != nil || ifs.Else == nil || len(ifs.Body.List) != 1 {
			return
		}
		eb, okE := ifs.Else.(*ast.BlockStmt)
		if !okE || len(eb.List) != 1 {
			return
		}
		var ok2 bool
		ret1, ok2 = eb.List[0].(*ast.ReturnStmt)
		if !ok2 {
			return
		}
	} else {
		return
	}
	// Cond: `n <= rt.Int(0)` (or `n <= 0`)
	cond, ok := ast.Unparen(ifs.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.LEQ || r.object(cond.X) != nObj || !isZeroIntExpr(cond.Y) {
		return
	}
	ret0, ok := ifs.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret0.Results) != 1 || !isNoBytesExpr(r, ret0.Results[0]) {
		return
	}
	if len(ret1.Results) != 1 {
		return
	}
	// Return: `unit.Concat(fn(ctx__, n - 1))` or `fn(ctx__, n - 1).Concat(unit)`
	c, ok := ast.Unparen(ret1.Results[0]).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Concat" || !library(r.info.TypeOf(sel.X), "Bytes") {
		return
	}
	var unitExpr ast.Expr
	if isSelfMinusOneCall(r, c.Args[0], fnObj, params[0], nObj) {
		unitExpr = sel.X
	} else if isSelfMinusOneCall(r, sel.X, fnObj, params[0], nObj) {
		unitExpr = c.Args[0]
	} else {
		return
	}
	if r.uses(unitExpr, nObj) || r.uses(unitExpr, params[0]) {
		return
	}
	// Must be pure (e.g. `rt.ByteOf(rt.U8(0))`, global Bytes, or literal `rt.Utf8("...")`).
	if !isPureRepeatUnit(r, unitExpr) {
		return
	}
	fn.Body.List = []ast.Stmt{
		&ast.ReturnStmt{Results: []ast.Expr{
			&ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("RepeatBytes")},
				Args: []ast.Expr{unitExpr, ident(nObj.Name())},
			},
		}},
	}
	r.counts["fast-bytes"]++
}

func isZeroIntExpr(e ast.Expr) bool {
	e = ast.Unparen(e)
	if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.INT && lit.Value == "0" {
		return true
	}
	if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 {
		if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Int" {
			return isZeroIntExpr(c.Args[0])
		}
	}
	return false
}

func isNoBytesExpr(r *refiner, e ast.Expr) bool {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "NoBytes" && isRTPkg(r, sel.X)
}

func isSelfMinusOneCall(r *refiner, e ast.Expr, fnObj, ctxObj, nObj types.Object) bool {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != 2 || r.object(c.Fun) != fnObj || r.object(c.Args[0]) != ctxObj {
		return false
	}
	arg := ast.Unparen(c.Args[1])
	if bin, ok := arg.(*ast.BinaryExpr); ok && bin.Op == token.SUB && r.object(bin.X) == nObj {
		return isOneIntExpr(bin.Y)
	}
	if sc, ok := arg.(*ast.CallExpr); ok && len(sc.Args) == 1 {
		if sel, ok := ast.Unparen(sc.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Sub" && r.object(sel.X) == nObj {
			return isOneIntExpr(sc.Args[0])
		}
	}
	return false
}

func isOneIntExpr(e ast.Expr) bool {
	e = ast.Unparen(e)
	if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.INT && lit.Value == "1" {
		return true
	}
	if c, ok := e.(*ast.CallExpr); ok && len(c.Args) == 1 {
		if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Int" {
			return isOneIntExpr(c.Args[0])
		}
	}
	return false
}

func isPureRepeatUnit(r *refiner, e ast.Expr) bool {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.Ident:
		return true
	case *ast.CallExpr:
		if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && isRTPkg(r, sel.X) && (sel.Sel.Name == "ByteOf" || sel.Sel.Name == "Utf8") && len(x.Args) == 1 {
			return r.isPureSimpleArg(x.Args[0])
		}
	}
	return false
}

// ---- 2. sinkListAccumulators: TCO List[string] / List[U8] / List[Bytes] -> rt.Builder ----

func (r *refiner) sinkListAccumulators(file *ast.File) {
	// Index all top-level functions and their direct call sites (rejecting functions used as values).
	funcs := map[types.Object]*ast.FuncDecl{}
	calledId := map[*ast.Ident]bool{}
	callSites := map[types.Object][]*ast.CallExpr{}
	callParent := map[*ast.CallExpr]ast.Node{}

	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil {
			if o := r.info.Defs[fn.Name]; o != nil {
				funcs[o] = fn
			}
		}
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		walk(fn.Body, func(n ast.Node, parents []ast.Node) {
			c, isC := n.(*ast.CallExpr)
			if !isC {
				return
			}
			fun := ast.Unparen(c.Fun)
			if id, isId := fun.(*ast.Ident); isId {
				calledId[id] = true
				if target := r.info.Uses[id]; funcs[target] != nil {
					callSites[target] = append(callSites[target], c)
					if len(parents) > 0 {
						callParent[c] = parents[len(parents)-1]
					}
				}
			}
		})
	}
	asValue := map[types.Object]bool{}
	for id, obj := range r.info.Uses {
		if funcs[obj] != nil && !calledId[id] {
			asValue[obj] = true
		}
	}

	// Run Case 1 (TCO List[string] -> rt.Builder), Case 2 (TCO List[U8] + PackBytes -> rt.Builder),
	// Case 3 (Mutual-TCO List[Bytes] -> rt.Builder), and Case 4 (Recursive List[Bytes] Cluster -> *rt.Builder).
	for fnObj, fn := range funcs {
		if asValue[fnObj] || fn.Name.Name == "main" || fn.Name.Name == "init" {
			continue
		}
		if r.sinkStringListTCO(fnObj, fn, callSites[fnObj]) {
			continue
		}
		if r.sinkU8ListPackBytesTCO(fnObj, fn, callSites[fnObj], callParent, file) {
			continue
		}
		if r.sinkBytesListJoinTCO(fnObj, fn, callSites[fnObj], callParent, file) {
			continue
		}
		if len(fn.Name.Name) > 6 && fn.Name.Name[:6] == "loop__" {
			r.sinkMutualBytesListTCO(fnObj, fn, funcs, callSites, asValue)
		}
	}
	r.sinkRecursiveBytesClusters(funcs, callSites, callParent, asValue)
}

func isEmptyListOfCall(r *refiner, e ast.Expr) bool {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != 0 {
		return false
	}
	fun := ast.Unparen(c.Fun)
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(ix.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "ListOf" && isRTPkg(r, sel.X)
}

func listElemType(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || !library(named, "List") || named.TypeArgs() == nil || named.TypeArgs().Len() != 1 {
		return nil
	}
	return named.TypeArgs().At(0)
}

func isStringType(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Kind() == types.String
}

func isU8Type(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "lang/rt" && named.Obj().Name() == "U8"
}

// extractAppendOwnedChain unwraps `recv.AppendOwned(a1).AppendOwned(a2)...` into
// (left-to-right args, root receiver object).
func (r *refiner) extractAppendOwnedChain(e ast.Expr) ([]ast.Expr, types.Object) {
	var rev []ast.Expr
	cur := ast.Unparen(e)
	for {
		c, ok := cur.(*ast.CallExpr)
		if !ok || len(c.Args) != 1 {
			break
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "AppendOwned" {
			break
		}
		rev = append(rev, c.Args[0])
		cur = ast.Unparen(sel.X)
	}
	if len(rev) == 0 {
		return nil, nil
	}
	recvObj := r.object(cur)
	if recvObj == nil {
		return nil, nil
	}
	slices.Reverse(rev)
	return rev, recvObj
}

// Case 1: Single-TCO `List[string]` accumulator (`date_format_tofte.formatLoop`, `string_fasta.randomLine`).
func (r *refiner) sinkStringListTCO(fnObj types.Object, fn *ast.FuncDecl, calls []*ast.CallExpr) bool {
	if len(calls) == 0 || fn.Type.Params == nil || len(fn.Body.List) != 1 {
		return false
	}
	loop, ok := fn.Body.List[0].(*ast.ForStmt)
	if !ok || loop.Init != nil || loop.Cond != nil || loop.Post != nil {
		return false
	}
	var params []types.Object
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			params = append(params, r.info.Defs[nm])
		}
	}
	for pi, p := range params {
		if p == nil || !isStringType(listElemType(p.Type())) {
			continue
		}
		// Every call site must pass empty `rt.ListOf[string]()` for parameter `pi`.
		allEmpty := true
		for _, c := range calls {
			if pi >= len(c.Args) || !isEmptyListOfCall(r, c.Args[pi]) {
				allEmpty = false
				break
			}
		}
		if !allEmpty {
			continue
		}
		// Collect turn-head alias `out := out__` inside loop.Body.
		names := map[types.Object]bool{p: true}
		for _, s := range loop.Body.List {
			if a, isA := s.(*ast.AssignStmt); isA && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 && r.object(a.Rhs[0]) == p {
				if dst := r.object(a.Lhs[0]); dst != nil {
					names[dst] = true
				}
			}
		}
		// Verify EVERY use of `names` inside loop.Body is:
		//  - alias def `out := out__`, or `_ = out`
		//  - `rt.Join(out, "")` inside a ReturnStmt
		//  - LHS/RHS of a loop-update AssignStmt: `p = out` or `p = out.AppendOwned(s1)...`
		var joinCalls []*ast.CallExpr
		type appendUpdate struct {
			stmt *ast.AssignStmt
			lane int
			args []ast.Expr
		}
		var updates []appendUpdate
		safe := true
		walk(loop.Body, func(n ast.Node, parents []ast.Node) {
			if !safe {
				return
			}
			id, isId := n.(*ast.Ident)
			if !isId || !names[r.info.Uses[id]] {
				return
			}
			if inside[*ast.FuncLit](parents) {
				safe = false
				return
			}
			if len(parents) == 0 {
				safe = false
				return
			}
			// Ignore `_ = out` or `out := out__`
			if a, isA := parents[len(parents)-1].(*ast.AssignStmt); isA {
				if len(a.Lhs) == 1 && len(a.Rhs) == 1 && (blank(a.Lhs[0]) || (a.Tok == token.DEFINE && names[r.object(a.Lhs[0])])) {
					return
				}
				// Ignore LHS `p = ...` and unchanged RHS `p = out` when in the matching lane
				if a.Tok == token.ASSIGN && len(a.Lhs) == len(a.Rhs) {
					for k := range a.Lhs {
						if a.Lhs[k] == id && r.object(a.Lhs[k]) == p {
							return
						}
						if a.Rhs[k] == id && r.object(a.Lhs[k]) == p {
							return
						}
					}
				}
				safe = false
				return
			}
			// Check `rt.Join(out, "")` inside a ReturnStmt
			if c, isC := parents[len(parents)-1].(*ast.CallExpr); isC && len(c.Args) == 2 && c.Args[0] == id {
				if sel, isS := ast.Unparen(c.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "Join" && isRTPkg(r, sel.X) {
					if lit, isLit := ast.Unparen(c.Args[1]).(*ast.BasicLit); isLit && lit.Kind == token.STRING && lit.Value == `""` {
						if inside[*ast.ReturnStmt](parents) {
							joinCalls = append(joinCalls, c)
							return
						}
					}
				}
			}
			// Check root of `out.AppendOwned(...)...` directly in RHS lane k of `p = ...`
			if sel, isS := parents[len(parents)-1].(*ast.SelectorExpr); isS && sel.X == id && sel.Sel.Name == "AppendOwned" {
				// Walk up chained `.AppendOwned(...)` to find enclosing AssignStmt!
				top := len(parents) - 1
				for top >= 2 {
					if c, isC := parents[top-1].(*ast.CallExpr); isC && ast.Unparen(c.Fun) == parents[top] {
						top--
						if top >= 1 {
							if s2, isS2 := parents[top-1].(*ast.SelectorExpr); isS2 && s2.X == c && s2.Sel.Name == "AppendOwned" {
								top--
								continue
							}
						}
						break
					}
					break
				}
				if top >= 1 {
					if a, isA := parents[top-1].(*ast.AssignStmt); isA && a.Tok == token.ASSIGN && len(a.Lhs) == len(a.Rhs) {
						chainExpr := parents[top].(ast.Expr)
						for k := range a.Rhs {
							if a.Rhs[k] == chainExpr && r.object(a.Lhs[k]) == p {
								args, recv := r.extractAppendOwnedChain(chainExpr)
								if len(args) > 0 && names[recv] {
									// Ensure no sibling RHS reads `names` and no arg reads `names`.
									for _, arg := range args {
										for nm := range names {
											if r.uses(arg, nm) {
												safe = false
												return
											}
										}
									}
									for j := range a.Rhs {
										if j != k {
											for nm := range names {
												if r.uses(a.Rhs[j], nm) {
													safe = false
													return
												}
											}
										}
									}
									updates = append(updates, appendUpdate{stmt: a, lane: k, args: args})
									return
								}
							}
						}
					}
				}
			}
			safe = false
		})
		if !safe || len(joinCalls) == 0 || len(updates) == 0 {
			continue
		}
		bName := "sb__" + p.Name()
		if hasNameConflict(fn, bName) {
			continue
		}
		// Apply rewrite!
		// 1. Replace every `rt.Join(out, "")` with `bName.String()`.
		joinSet := map[*ast.CallExpr]bool{}
		for _, jc := range joinCalls {
			joinSet[jc] = true
		}
		var rwJoin func(e ast.Expr) ast.Expr
		rwJoin = func(e ast.Expr) ast.Expr {
			if e == nil {
				return nil
			}
			walkExprChildren(e, rwJoin)
			if c, ok := e.(*ast.CallExpr); ok && joinSet[c] {
				return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(bName), Sel: ident("String")}}
			}
			return e
		}
		rewriteNodeExprs(loop.Body, rwJoin)

		// 2. Replace each `p = out.AppendOwned(s1)...` with `(&bName).WriteString(s1); ...`,
		//    and rewrite unchanged hand-offs `p = out` to `p = p` before dropping `out := p`.
		byStmt := map[*ast.AssignStmt]appendUpdate{}
		for _, u := range updates {
			byStmt[u.stmt] = u
		}
		eachListIn(loop.Body, func(list []ast.Stmt) []ast.Stmt {
			for i := 0; i < len(list); i++ {
				a, ok := list[i].(*ast.AssignStmt)
				if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != len(a.Rhs) {
					continue
				}
				for k := range a.Lhs {
					if r.object(a.Lhs[k]) == p && names[r.object(a.Rhs[k])] {
						a.Rhs[k] = ident(p.Name())
					}
				}
				u, found := byStmt[a]
				if !found {
					continue
				}
				var writes []ast.Stmt
				for _, arg := range u.args {
					writes = append(writes, &ast.ExprStmt{X: &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: &ast.UnaryExpr{Op: token.AND, X: ident(bName)}, Sel: ident("WriteString")},
						Args: []ast.Expr{arg},
					}})
				}
				a.Rhs[u.lane] = ident(p.Name()) // becomes self-assign, cleaned by tidy
				list = slices.Insert(list, i, writes...)
				i += len(writes)
			}
			return list
		})

		// 3. Remove now-unused turn-head alias `out := out__` (and any `_ = out`) so Go typechecks cleanly.
		dropListAliases(loop.Body, p, names)
		// 4. Declare `var bName rt.Builder` and `_ = p` before the loop.
		bDecl := &ast.DeclStmt{Decl: &ast.GenDecl{
			Tok: token.VAR,
			Specs: []ast.Spec{&ast.ValueSpec{
				Names: []*ast.Ident{ident(bName)},
				Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
			}},
		}}
		silence := &ast.AssignStmt{
			Lhs: []ast.Expr{ident("_")},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{ident(p.Name())},
		}
		fn.Body.List = slices.Insert(fn.Body.List, 0, ast.Stmt(silence), ast.Stmt(bDecl))
		r.counts["sink-list-accum"]++
		return true
	}
	return false
}

// Case 2: Single-TCO `List[U8]` accumulator wrapped in `rt.PackBytes(...)` (`base64.encode`, `base64.decode`).
func (r *refiner) sinkU8ListPackBytesTCO(fnObj types.Object, fn *ast.FuncDecl, calls []*ast.CallExpr, callParent map[*ast.CallExpr]ast.Node, file *ast.File) bool {
	if len(calls) == 0 || fn.Type.Params == nil || fn.Type.Results == nil || len(fn.Body.List) != 1 {
		return false
	}
	sig, ok := fnObj.Type().(*types.Signature)
	if !ok || sig.Results().Len() != 1 || !isU8Type(listElemType(sig.Results().At(0).Type())) {
		return false
	}
	loop, ok := fn.Body.List[0].(*ast.ForStmt)
	if !ok || loop.Init != nil || loop.Cond != nil || loop.Post != nil {
		return false
	}
	// Every call site must be the sole argument of `rt.PackBytes(fn(...))`!
	packWrappers := map[*ast.CallExpr]*ast.CallExpr{} // outer PackBytes call -> inner fn call
	for _, c := range calls {
		outer, isC := callParent[c].(*ast.CallExpr)
		if !isC || len(outer.Args) != 1 || outer.Args[0] != c {
			return false
		}
		sel, isS := ast.Unparen(outer.Fun).(*ast.SelectorExpr)
		if !isS || sel.Sel.Name != "PackBytes" || !isRTPkg(r, sel.X) {
			return false
		}
		packWrappers[outer] = c
	}
	var params []types.Object
	var bytesParam types.Object // optional Bytes input param for pre-sizing Grow hint
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			o := r.info.Defs[nm]
			params = append(params, o)
			if bytesParam == nil && o != nil && library(o.Type(), "Bytes") {
				bytesParam = o
			}
		}
	}
	for pi, p := range params {
		if p == nil || !isU8Type(listElemType(p.Type())) {
			continue
		}
		allEmpty := true
		for _, c := range calls {
			if pi >= len(c.Args) || !isEmptyListOfCall(r, c.Args[pi]) {
				allEmpty = false
				break
			}
		}
		if !allEmpty {
			continue
		}
		names := map[types.Object]bool{p: true}
		for _, s := range loop.Body.List {
			if a, isA := s.(*ast.AssignStmt); isA && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 && r.object(a.Rhs[0]) == p {
				if dst := r.object(a.Lhs[0]); dst != nil {
					names[dst] = true
				}
			}
		}
		var retStmts []*ast.ReturnStmt
		type appendUpdate struct {
			stmt *ast.AssignStmt
			lane int
			args []ast.Expr
		}
		var updates []appendUpdate
		safe := true
		walk(loop.Body, func(n ast.Node, parents []ast.Node) {
			if !safe {
				return
			}
			id, isId := n.(*ast.Ident)
			if !isId || !names[r.info.Uses[id]] {
				return
			}
			if inside[*ast.FuncLit](parents) || len(parents) == 0 {
				safe = false
				return
			}
			switch par := parents[len(parents)-1].(type) {
			case *ast.ReturnStmt:
				if len(par.Results) == 1 && par.Results[0] == id {
					retStmts = append(retStmts, par)
					return
				}
			case *ast.AssignStmt:
				if len(par.Lhs) == 1 && len(par.Rhs) == 1 && (blank(par.Lhs[0]) || (par.Tok == token.DEFINE && names[r.object(par.Lhs[0])])) {
					return
				}
				if par.Tok == token.ASSIGN && len(par.Lhs) == len(par.Rhs) {
					for k := range par.Lhs {
						if (par.Lhs[k] == id || par.Rhs[k] == id) && r.object(par.Lhs[k]) == p {
							return
						}
					}
				}
			case *ast.SelectorExpr:
				if par.X == id && par.Sel.Name == "AppendOwned" {
					top := len(parents) - 1
					for top >= 2 {
						if c, isC := parents[top-1].(*ast.CallExpr); isC && ast.Unparen(c.Fun) == parents[top] {
							top--
							if top >= 1 {
								if s2, isS2 := parents[top-1].(*ast.SelectorExpr); isS2 && s2.X == c && s2.Sel.Name == "AppendOwned" {
									top--
									continue
								}
							}
							break
						}
						break
					}
					if top >= 1 {
						if a, isA := parents[top-1].(*ast.AssignStmt); isA && a.Tok == token.ASSIGN && len(a.Lhs) == len(a.Rhs) {
							chainExpr := parents[top].(ast.Expr)
							for k := range a.Rhs {
								if a.Rhs[k] == chainExpr && r.object(a.Lhs[k]) == p {
									args, recv := r.extractAppendOwnedChain(chainExpr)
									if len(args) > 0 && names[recv] {
										for _, arg := range args {
											for nm := range names {
												if r.uses(arg, nm) {
													safe = false
													return
												}
											}
										}
										for j := range a.Rhs {
											if j != k {
												for nm := range names {
													if r.uses(a.Rhs[j], nm) {
														safe = false
														return
													}
												}
											}
										}
										updates = append(updates, appendUpdate{stmt: a, lane: k, args: args})
										return
									}
								}
							}
						}
					}
				}
			}
			safe = false
		})
		if !safe || len(retStmts) == 0 || len(updates) == 0 {
			continue
		}
		bName := "bb__" + p.Name()
		if hasNameConflict(fn, bName) {
			continue
		}
		// Apply rewrite:
		// 1. Change fn's return type from `rt.List[rt.U8]` to `rt.Bytes`.
		fn.Type.Results.List[0].Type = &ast.SelectorExpr{X: ident("rt"), Sel: ident("Bytes")}
		// 2. Replace every `return out` with `return bb__.Bytes()`.
		for _, ret := range retStmts {
			ret.Results[0] = &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(bName), Sel: ident("Bytes")}}
		}
		// 3. Replace each `p = out.AppendOwned(b1)...` with `(&bb__).AddU8(b1); ...`,
		//    and rewrite unchanged hand-offs `p = out` to `p = p` before dropping `out := p`.
		byStmt := map[*ast.AssignStmt]appendUpdate{}
		for _, u := range updates {
			byStmt[u.stmt] = u
		}
		eachListIn(loop.Body, func(list []ast.Stmt) []ast.Stmt {
			for i := 0; i < len(list); i++ {
				a, ok := list[i].(*ast.AssignStmt)
				if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != len(a.Rhs) {
					continue
				}
				for k := range a.Lhs {
					if r.object(a.Lhs[k]) == p && names[r.object(a.Rhs[k])] {
						a.Rhs[k] = ident(p.Name())
					}
				}
				u, found := byStmt[a]
				if !found {
					continue
				}
				var writes []ast.Stmt
				for _, arg := range u.args {
					writes = append(writes, &ast.ExprStmt{X: &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: &ast.UnaryExpr{Op: token.AND, X: ident(bName)}, Sel: ident("AddU8")},
						Args: []ast.Expr{arg},
					}})
				}
				a.Rhs[u.lane] = ident(p.Name())
				list = slices.Insert(list, i, writes...)
				i += len(writes)
			}
			return list
		})
		// 4. Unwrap `rt.PackBytes(fn(...))` -> `fn(...)` at every caller!
		var rwPack func(e ast.Expr) ast.Expr
		rwPack = func(e ast.Expr) ast.Expr {
			if e == nil {
				return nil
			}
			walkExprChildren(e, rwPack)
			if c, ok := e.(*ast.CallExpr); ok {
				if inner, found := packWrappers[c]; found {
					return inner
				}
			}
			return e
		}
		for _, d := range file.Decls {
			if dfn, ok := d.(*ast.FuncDecl); ok && dfn.Body != nil {
				rewriteNodeExprs(dfn.Body, rwPack)
			}
		}
		// 5. Remove now-unused turn-head alias `out := out__` (and any `_ = out`).
		dropListAliases(loop.Body, p, names)
		// 6. Declare `var bb__ rt.Builder` + optional `(&bb__).Grow(int(data.Length()))` before the loop.
		var prelude []ast.Stmt
		prelude = append(prelude, &ast.AssignStmt{Lhs: []ast.Expr{ident("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{ident(p.Name())}})
		prelude = append(prelude, &ast.DeclStmt{Decl: &ast.GenDecl{
			Tok: token.VAR,
			Specs: []ast.Spec{&ast.ValueSpec{
				Names: []*ast.Ident{ident(bName)},
				Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
			}},
		}})
		if bytesParam != nil {
			prelude = append(prelude, &ast.ExprStmt{X: &ast.CallExpr{
				Fun: &ast.SelectorExpr{X: &ast.UnaryExpr{Op: token.AND, X: ident(bName)}, Sel: ident("Grow")},
				Args: []ast.Expr{&ast.CallExpr{
					Fun:  ident("int"),
					Args: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(bytesParam.Name()), Sel: ident("Length")}}},
				}},
			}})
		}
		fn.Body.List = slices.Insert(fn.Body.List, 0, prelude...)
		r.counts["sink-list-accum"]++
		return true
	}
	return false
}

// Case 2b: Single-TCO `List[Bytes]` accumulator wrapped in `rt.JoinBytes(...)`
// (`jsondoc.m1__plain`, `jsongrammar.m1__plain`, `docs_file.m1__plain`).
// When a TCO function starts with empty `rt.ListOf[rt.Bytes]()`, only appends chunks via
// `.AppendOwned(...)`, and returns `parts.AppendOwned(tail)` (or `parts`), rewriting it to
// return `rt.Bytes` directly with a local `rt.Builder` AND a zero-alloc fast path when
// `bb__.Len() == 0` eliminates BOTH `List[Bytes]` and `rt.JoinBytes` on every unescaped string!
func (r *refiner) sinkBytesListJoinTCO(fnObj types.Object, fn *ast.FuncDecl, calls []*ast.CallExpr, callParent map[*ast.CallExpr]ast.Node, file *ast.File) bool {
	if len(calls) == 0 || fn.Type.Params == nil || fn.Type.Results == nil || len(fn.Body.List) != 1 {
		return false
	}
	sig, ok := fnObj.Type().(*types.Signature)
	if !ok || sig.Results().Len() != 1 || !library(listElemType(sig.Results().At(0).Type()), "Bytes") {
		return false
	}
	loop, ok := fn.Body.List[0].(*ast.ForStmt)
	if !ok || loop.Init != nil || loop.Cond != nil || loop.Post != nil {
		return false
	}
	// Every call site must be the sole argument of `rt.JoinBytes(fn(...))`!
	joinWrappers := map[*ast.CallExpr]*ast.CallExpr{}
	for _, c := range calls {
		outer, isC := callParent[c].(*ast.CallExpr)
		if !isC || len(outer.Args) != 1 || outer.Args[0] != c {
			return false
		}
		sel, isS := ast.Unparen(outer.Fun).(*ast.SelectorExpr)
		if !isS || sel.Sel.Name != "JoinBytes" || !isRTPkg(r, sel.X) {
			return false
		}
		joinWrappers[outer] = c
	}
	var params []types.Object
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			params = append(params, r.info.Defs[nm])
		}
	}
	for pi, p := range params {
		if p == nil || !library(listElemType(p.Type()), "Bytes") {
			continue
		}
		allEmpty := true
		for _, c := range calls {
			if pi >= len(c.Args) || !isEmptyListOfCall(r, c.Args[pi]) {
				allEmpty = false
				break
			}
		}
		if !allEmpty {
			continue
		}
		names := map[types.Object]bool{p: true}
		for _, s := range loop.Body.List {
			if a, isA := s.(*ast.AssignStmt); isA && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 && r.object(a.Rhs[0]) == p {
				if dst := r.object(a.Lhs[0]); dst != nil {
					names[dst] = true
				}
			}
		}
		type retKind struct {
			ret  *ast.ReturnStmt
			tail ast.Expr // non-nil for `return parts.AppendOwned(tail)`, nil for `return parts`
		}
		var retSites []retKind
		type appendUpdate struct {
			stmt *ast.AssignStmt
			lane int
			args []ast.Expr
		}
		var updates []appendUpdate
		safe := true
		walk(loop.Body, func(n ast.Node, parents []ast.Node) {
			if !safe {
				return
			}
			id, isId := n.(*ast.Ident)
			if !isId || !names[r.info.Uses[id]] {
				return
			}
			if inside[*ast.FuncLit](parents) || len(parents) == 0 {
				safe = false
				return
			}
			switch par := parents[len(parents)-1].(type) {
			case *ast.ReturnStmt:
				if len(par.Results) == 1 && par.Results[0] == id {
					retSites = append(retSites, retKind{ret: par})
					return
				}
			case *ast.AssignStmt:
				if len(par.Lhs) == 1 && len(par.Rhs) == 1 && (blank(par.Lhs[0]) || (par.Tok == token.DEFINE && names[r.object(par.Lhs[0])])) {
					return
				}
				if par.Tok == token.ASSIGN && len(par.Lhs) == len(par.Rhs) {
					for k := range par.Lhs {
						if (par.Lhs[k] == id || par.Rhs[k] == id) && r.object(par.Lhs[k]) == p {
							return
						}
					}
				}
			case *ast.SelectorExpr:
				if par.X == id && par.Sel.Name == "AppendOwned" {
					// Check `return parts.AppendOwned(tail)` (single AppendOwned in ReturnStmt)!
					if len(parents) >= 3 {
						if c, isC := parents[len(parents)-2].(*ast.CallExpr); isC && ast.Unparen(c.Fun) == par && len(c.Args) == 1 {
							if ret, isRet := parents[len(parents)-3].(*ast.ReturnStmt); isRet && len(ret.Results) == 1 && ret.Results[0] == c {
								for nm := range names {
									if r.uses(c.Args[0], nm) {
										safe = false
										return
									}
								}
								retSites = append(retSites, retKind{ret: ret, tail: c.Args[0]})
								return
							}
						}
					}
					// Check loop-update `p = parts.AppendOwned(a1)...`
					top := len(parents) - 1
					for top >= 2 {
						if c, isC := parents[top-1].(*ast.CallExpr); isC && ast.Unparen(c.Fun) == parents[top] {
							top--
							if top >= 1 {
								if s2, isS2 := parents[top-1].(*ast.SelectorExpr); isS2 && s2.X == c && s2.Sel.Name == "AppendOwned" {
									top--
									continue
								}
							}
							break
						}
						break
					}
					if top >= 1 {
						if a, isA := parents[top-1].(*ast.AssignStmt); isA && a.Tok == token.ASSIGN && len(a.Lhs) == len(a.Rhs) {
							chainExpr := parents[top].(ast.Expr)
							for k := range a.Rhs {
								if a.Rhs[k] == chainExpr && r.object(a.Lhs[k]) == p {
									args, recv := r.extractAppendOwnedChain(chainExpr)
									if len(args) > 0 && names[recv] {
										for _, arg := range args {
											for nm := range names {
												if r.uses(arg, nm) {
													safe = false
													return
												}
											}
										}
										for j := range a.Rhs {
											if j != k {
												for nm := range names {
													if r.uses(a.Rhs[j], nm) {
														safe = false
														return
													}
												}
											}
										}
										updates = append(updates, appendUpdate{stmt: a, lane: k, args: args})
										return
									}
								}
							}
						}
					}
				}
			}
			safe = false
		})
		if !safe || len(retSites) == 0 || len(updates) == 0 {
			continue
		}
		bName := "bb__" + p.Name()
		if hasNameConflict(fn, bName) {
			continue
		}
		// 1. Change fn's return type from `rt.List[rt.Bytes]` to `rt.Bytes`.
		fn.Type.Results.List[0].Type = &ast.SelectorExpr{X: ident("rt"), Sel: ident("Bytes")}
		// 2. Rewrite every return site:
		//    - `return parts` -> `return bb__.Bytes()`
		//    - `return parts.AppendOwned(tail)` ->
		//        if bb__.Len() == 0 { return tail }
		//        (&bb__).WriteBytes(tail)
		//        return bb__.Bytes()
		//      (ZERO allocations on the unescaped fast path!)
		retMap := map[*ast.ReturnStmt]retKind{}
		for _, rs := range retSites {
			retMap[rs.ret] = rs
		}
		eachListIn(loop.Body, func(list []ast.Stmt) []ast.Stmt {
			for i := 0; i < len(list); i++ {
				ret, ok := list[i].(*ast.ReturnStmt)
				if !ok {
					continue
				}
				rs, found := retMap[ret]
				if !found {
					continue
				}
				if rs.tail == nil {
					ret.Results[0] = &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(bName), Sel: ident("Bytes")}}
					continue
				}
				// Evaluate tail once into `tail__` so `if bb__.Len() == 0` doesn't duplicate tail!
				tailName := "tail__" + p.Name()
				defTail := &ast.AssignStmt{Lhs: []ast.Expr{ident(tailName)}, Tok: token.DEFINE, Rhs: []ast.Expr{rs.tail}}
				fastRet := &ast.IfStmt{
					Cond: &ast.BinaryExpr{
						X:  &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(bName), Sel: ident("Len")}},
						Op: token.EQL,
						Y:  &ast.BasicLit{Kind: token.INT, Value: "0"},
					},
					Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{ident(tailName)}}}},
				}
				writeTail := &ast.ExprStmt{X: &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: &ast.UnaryExpr{Op: token.AND, X: ident(bName)}, Sel: ident("WriteBytes")},
					Args: []ast.Expr{ident(tailName)},
				}}
				ret.Results[0] = &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(bName), Sel: ident("Bytes")}}
				list = slices.Insert(list, i, ast.Stmt(defTail), ast.Stmt(fastRet), ast.Stmt(writeTail))
				i += 3
			}
			return list
		})
		// 3. Rewrite each `p = parts.AppendOwned(c1)...` into `(&bb__).WriteBytes(c1); ...`,
		//    and rewrite unchanged hand-offs `p = parts` to `p = p` before dropping `parts := p`.
		byStmt := map[*ast.AssignStmt]appendUpdate{}
		for _, u := range updates {
			byStmt[u.stmt] = u
		}
		eachListIn(loop.Body, func(list []ast.Stmt) []ast.Stmt {
			for i := 0; i < len(list); i++ {
				a, ok := list[i].(*ast.AssignStmt)
				if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != len(a.Rhs) {
					continue
				}
				for k := range a.Lhs {
					if r.object(a.Lhs[k]) == p && names[r.object(a.Rhs[k])] {
						a.Rhs[k] = ident(p.Name())
					}
				}
				u, found := byStmt[a]
				if !found {
					continue
				}
				var writes []ast.Stmt
				for _, arg := range u.args {
					writes = append(writes, &ast.ExprStmt{X: &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: &ast.UnaryExpr{Op: token.AND, X: ident(bName)}, Sel: ident("WriteBytes")},
						Args: []ast.Expr{arg},
					}})
				}
				a.Rhs[u.lane] = ident(p.Name())
				list = slices.Insert(list, i, writes...)
				i += len(writes)
			}
			return list
		})
		// 4. Unwrap `rt.JoinBytes(fn(...))` -> `fn(...)` at every caller!
		var rwJoin func(e ast.Expr) ast.Expr
		rwJoin = func(e ast.Expr) ast.Expr {
			if e == nil {
				return nil
			}
			walkExprChildren(e, rwJoin)
			if c, ok := e.(*ast.CallExpr); ok {
				if inner, found := joinWrappers[c]; found {
					return inner
				}
			}
			return e
		}
		for _, d := range file.Decls {
			if dfn, ok := d.(*ast.FuncDecl); ok && dfn.Body != nil {
				rewriteNodeExprs(dfn.Body, rwJoin)
			}
		}
		// 5. Drop unused turn-head aliases and declare `var bb__ rt.Builder` before the loop.
		dropListAliases(loop.Body, p, names)
		prelude := []ast.Stmt{
			&ast.AssignStmt{Lhs: []ast.Expr{ident("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{ident(p.Name())}},
			&ast.DeclStmt{Decl: &ast.GenDecl{
				Tok: token.VAR,
				Specs: []ast.Spec{&ast.ValueSpec{
					Names: []*ast.Ident{ident(bName)},
					Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
				}},
			}},
		}
		fn.Body.List = slices.Insert(fn.Body.List, 0, prelude...)
		r.counts["sink-list-accum"]++
		return true
	}
	return false
}

// Case 3: Mutual-TCO `List[Bytes]` accumulator (`string_unpack`, `jsondoc`, `jsongrammar`).
// Targets Stage-1 mutual-TCO loops `func loop__A__B__C(...)` whose `List[Bytes]` state
// parameters are ALWAYS passed empty `rt.ListOf[rt.Bytes]()` (or `*new(rt.List[rt.Bytes])`)
// at every entry wrapper, and inside the state machine are only moved between states,
// appended via `.AppendOwned(chunk)`, or consumed at return by `rt.JoinBytes(p)` or a
// dedicated finisher helper (`m1__finished` doing `if parts.Len() == 0 { last } else { rt.JoinBytes(parts.AppendOwned(last)) }`).
func (r *refiner) sinkMutualBytesListTCO(
	loopObj types.Object,
	loopFn *ast.FuncDecl,
	funcs map[types.Object]*ast.FuncDecl,
	callSites map[types.Object][]*ast.CallExpr,
	asValue map[types.Object]bool,
) bool {
	if loopFn.Type.Params == nil || len(loopFn.Body.List) != 1 {
		return false
	}
	loop, ok := loopFn.Body.List[0].(*ast.ForStmt)
	if !ok || loop.Init != nil || loop.Cond != nil || loop.Post != nil {
		return false
	}
	// Collect ALL `rt.List[rt.Bytes]` parameters of `loopFn`.
	var params []types.Object
	listParams := map[types.Object]int{}
	for _, f := range loopFn.Type.Params.List {
		for _, nm := range f.Names {
			o := r.info.Defs[nm]
			idx := len(params)
			params = append(params, o)
			if o != nil && library(listElemType(o.Type()), "Bytes") {
				listParams[o] = idx
			}
		}
	}
	if len(listParams) == 0 {
		return false
	}
	// Verify EVERY call to `loopFn` comes from a trivial forwarding wrapper `func W(args...) { return loop__(...) }`,
	// AND every call to those wrappers passes empty `rt.ListOf[rt.Bytes]()` for any `List[Bytes]` param!
	loopCalls := callSites[loopObj]
	if len(loopCalls) == 0 {
		return false
	}
	for _, lc := range loopCalls {
		// Find enclosing wrapper function.
		var wrapperObj types.Object
		var wrapperFn *ast.FuncDecl
		for fObj, fDecl := range funcs {
			if fDecl.Body != nil && lc.Pos() >= fDecl.Body.Pos() && lc.End() <= fDecl.Body.End() {
				wrapperObj, wrapperFn = fObj, fDecl
				break
			}
		}
		if wrapperFn == nil || asValue[wrapperObj] {
			return false
		}
		var wParams []types.Object
		for _, f := range wrapperFn.Type.Params.List {
			for _, nm := range f.Names {
				wParams = append(wParams, r.info.Defs[nm])
			}
		}
		for _, pi := range listParams {
			if pi >= len(lc.Args) {
				return false
			}
			arg := ast.Unparen(lc.Args[pi])
			if isEmptyListOfCall(r, arg) || isStarNewExpr(arg) {
				continue
			}
			// Must be forwarded from a wrapper parameter `wParam` whose every caller passes `rt.ListOf[rt.Bytes]()`.
			argObj := r.object(arg)
			wIdx := -1
			for wi, wp := range wParams {
				if wp == argObj {
					wIdx = wi
					break
				}
			}
			if wIdx < 0 {
				return false
			}
			for _, wc := range callSites[wrapperObj] {
				if wIdx >= len(wc.Args) || !isEmptyListOfCall(r, wc.Args[wIdx]) {
					return false
				}
			}
		}
	}

	// Collect all local aliases (`X__3pl := X__3p`) inside `loop.Body`.
	names := map[types.Object]bool{}
	for p := range listParams {
		names[p] = true
	}
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			if names[r.object(a.Rhs[0])] {
				if dst := r.object(a.Lhs[0]); dst != nil {
					names[dst] = true
				}
			}
		}
		return true
	})

	// Inspect every use of `names` inside `loop.Body`:
	// Allowed:
	//  - `pl := p` / `p = *new(rt.List[rt.Bytes])` / `_ = p`
	//  - `pDst = pl` (state hand-off)
	//  - `pDst = pl.AppendOwned(chunk)` (chunk append + state hand-off)
	//  - `rt.JoinBytes(pl)` (direct return)
	//  - `finisher(ctx__, ..., pl)` where `finisher` is ONLY called here and only reads `parts.Len() == 0` & `rt.JoinBytes(parts.AppendOwned(last))`!
	var joinCalls []*ast.CallExpr
	type appendUpdate struct {
		stmt *ast.AssignStmt
		lane int
		dstP types.Object
		args []ast.Expr
	}
	var updates []appendUpdate
	type finishCall struct {
		call     *ast.CallExpr
		argIdx   int
		finObj   types.Object
		finDecl  *ast.FuncDecl
		partsObj types.Object
	}
	var finCalls []finishCall
	safe := true

	walk(loop.Body, func(n ast.Node, parents []ast.Node) {
		if !safe {
			return
		}
		id, isId := n.(*ast.Ident)
		if !isId || !names[r.info.Uses[id]] {
			return
		}
		if inside[*ast.FuncLit](parents) || len(parents) == 0 {
			safe = false
			return
		}
		switch par := parents[len(parents)-1].(type) {
		case *ast.AssignStmt:
			if len(par.Lhs) == 1 && len(par.Rhs) == 1 {
				if blank(par.Lhs[0]) {
					return
				}
				if par.Tok == token.DEFINE && names[r.object(par.Lhs[0])] {
					return
				}
				if par.Tok == token.ASSIGN && par.Lhs[0] == id && isStarNewExpr(par.Rhs[0]) {
					return
				}
			}
			if par.Tok == token.ASSIGN && len(par.Lhs) == len(par.Rhs) {
				for k := range par.Lhs {
					if par.Lhs[k] == id && listParams[r.object(par.Lhs[k])] >= 0 {
						_, isLP := listParams[r.object(par.Lhs[k])]
						if isLP {
							return
						}
					}
					if par.Rhs[k] == id {
						if _, isLP := listParams[r.object(par.Lhs[k])]; isLP {
							return
						}
					}
				}
			}
		case *ast.CallExpr:
			if len(par.Args) == 1 && par.Args[0] == id {
				if sel, isS := ast.Unparen(par.Fun).(*ast.SelectorExpr); isS && sel.Sel.Name == "JoinBytes" && isRTPkg(r, sel.X) {
					if inside[*ast.ReturnStmt](parents) {
						joinCalls = append(joinCalls, par)
						return
					}
				}
			}
			// Check dedicated finisher helper call in return position (`return m1__finished(ctx__, ..., parts)`).
			if inside[*ast.ReturnStmt](parents) {
				if fObj := r.object(par.Fun); fObj != nil && funcs[fObj] != nil && !asValue[fObj] && len(callSites[fObj]) > 0 {
					argIdx := -1
					for ai, a := range par.Args {
						if a == id {
							argIdx = ai
							break
						}
					}
					if argIdx >= 0 {
						if partsObj := r.matchBytesFinisher(funcs[fObj], argIdx); partsObj != nil {
							finCalls = append(finCalls, finishCall{call: par, argIdx: argIdx, finObj: fObj, finDecl: funcs[fObj], partsObj: partsObj})
							return
						}
					}
				}
			}
		case *ast.SelectorExpr:
			if par.X == id && par.Sel.Name == "AppendOwned" {
				top := len(parents) - 1
				for top >= 2 {
					if c, isC := parents[top-1].(*ast.CallExpr); isC && ast.Unparen(c.Fun) == parents[top] {
						top--
						if top >= 1 {
							if s2, isS2 := parents[top-1].(*ast.SelectorExpr); isS2 && s2.X == c && s2.Sel.Name == "AppendOwned" {
								top--
								continue
							}
						}
						break
					}
					break
				}
				if top >= 1 {
					if a, isA := parents[top-1].(*ast.AssignStmt); isA && a.Tok == token.ASSIGN && len(a.Lhs) == len(a.Rhs) {
						chainExpr := parents[top].(ast.Expr)
						for k := range a.Rhs {
							if a.Rhs[k] == chainExpr {
								dstObj := r.object(a.Lhs[k])
								if _, isLP := listParams[dstObj]; isLP {
									args, recv := r.extractAppendOwnedChain(chainExpr)
									if len(args) > 0 && names[recv] {
										for _, arg := range args {
											for nm := range names {
												if r.uses(arg, nm) {
													safe = false
													return
												}
											}
										}
										updates = append(updates, appendUpdate{stmt: a, lane: k, dstP: dstObj, args: args})
										return
									}
								}
							}
						}
					}
				}
			}
		}
		safe = false
	})
	if !safe || len(updates) == 0 || (len(joinCalls) == 0 && len(finCalls) == 0) {
		return false
	}
	// Verify every finisher function is ONLY called from `finCalls` (never from anywhere else!).
	finSet := map[types.Object]int{}
	for _, fc := range finCalls {
		finSet[fc.finObj]++
	}
	for fObj, count := range finSet {
		if len(callSites[fObj]) != count {
			return false
		}
	}

	bName := "bb__parts"
	if hasNameConflict(loopFn, bName) {
		return false
	}

	// Apply rewrite!
	// 1. Replace `rt.JoinBytes(pl)` with `bb__parts.Bytes()`.
	joinSet := map[*ast.CallExpr]bool{}
	for _, jc := range joinCalls {
		joinSet[jc] = true
	}
	var rwJoin func(e ast.Expr) ast.Expr
	rwJoin = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		walkExprChildren(e, rwJoin)
		if c, ok := e.(*ast.CallExpr); ok && joinSet[c] {
			return &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(bName), Sel: ident("Bytes")}}
		}
		return e
	}
	rewriteNodeExprs(loop.Body, rwJoin)

	// 2. Rewrite each finisher helper (`m1__finished`) to take `*rt.Builder` instead of `rt.List[rt.Bytes]`,
	//    and pass `&bb__parts` at each call site!
	rewrittenFin := map[types.Object]bool{}
	for _, fc := range finCalls {
		fc.call.Args[fc.argIdx] = &ast.UnaryExpr{Op: token.AND, X: ident(bName)}
		if !rewrittenFin[fc.finObj] {
			rewrittenFin[fc.finObj] = true
			r.rewriteBytesFinisher(fc.finDecl, fc.argIdx, fc.partsObj)
		}
	}

	// 3. Replace each `pDst = pl.AppendOwned(chunk)...` with `(&bb__parts).WriteBytes(chunk); ...`,
	//    and rewrite unchanged state hand-offs `pDst = pl` to `pDst = pDst` before dropping `pl := p`.
	byStmt := map[*ast.AssignStmt]appendUpdate{}
	for _, u := range updates {
		byStmt[u.stmt] = u
	}
	eachListIn(loop.Body, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i < len(list); i++ {
			a, ok := list[i].(*ast.AssignStmt)
			if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != len(a.Rhs) {
				continue
			}
			// Rewrite unchanged state hand-off `pDst = pl` (or `pDst = pSrc`) to self-assign `pDst = pDst`.
			for k := range a.Lhs {
				if dstObj := r.object(a.Lhs[k]); dstObj != nil {
					if _, isLP := listParams[dstObj]; isLP {
						if rObj := r.object(a.Rhs[k]); rObj != nil && names[rObj] {
							a.Rhs[k] = ident(dstObj.Name())
						}
					}
				}
			}
			u, found := byStmt[a]
			if !found {
				continue
			}
			var writes []ast.Stmt
			for _, arg := range u.args {
				writes = append(writes, &ast.ExprStmt{X: &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: &ast.UnaryExpr{Op: token.AND, X: ident(bName)}, Sel: ident("WriteBytes")},
					Args: []ast.Expr{arg},
				}})
			}
			a.Rhs[u.lane] = ident(u.dstP.Name())
			list = slices.Insert(list, i, writes...)
			i += len(writes)
		}
		return list
	})

	// 4. Drop now-unused mutual-TCO alias defs `pl := p` and silence listParams.
	eachListIn(loop.Body, func(list []ast.Stmt) []ast.Stmt {
		out := list[:0]
		for _, s := range list {
			if a, ok := s.(*ast.AssignStmt); ok && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				if a.Tok == token.DEFINE {
					if dst := r.object(a.Lhs[0]); dst != nil && names[dst] {
						if _, isLP := listParams[dst]; !isLP {
							continue
						}
					}
				} else if blank(a.Lhs[0]) && names[r.object(a.Rhs[0])] {
					continue
				}
			}
			out = append(out, s)
		}
		return out
	})
	var prelude []ast.Stmt
	for p := range listParams {
		prelude = append(prelude, &ast.AssignStmt{Lhs: []ast.Expr{ident("_")}, Tok: token.ASSIGN, Rhs: []ast.Expr{ident(p.Name())}})
	}
	bDecl := &ast.DeclStmt{Decl: &ast.GenDecl{
		Tok: token.VAR,
		Specs: []ast.Spec{&ast.ValueSpec{
			Names: []*ast.Ident{ident(bName)},
			Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
		}},
	}}
	prelude = append(prelude, bDecl)
	loopFn.Body.List = slices.Insert(loopFn.Body.List, 0, prelude...)
	r.counts["sink-list-accum"]++
	return true
}

func dropListAliases(body *ast.BlockStmt, p types.Object, names map[types.Object]bool) {
	out := body.List[:0]
	for _, s := range body.List {
		if a, ok := s.(*ast.AssignStmt); ok && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
			if a.Tok == token.DEFINE {
				if id, okId := a.Lhs[0].(*ast.Ident); okId && id.Name != p.Name() {
					if rId, okR := a.Rhs[0].(*ast.Ident); okR && rId.Name == p.Name() {
						continue
					}
				}
			}
		}
		out = append(out, s)
	}
	body.List = out
	// Also strip any `_ = alias` statements for dropped aliases.
	aliasNames := map[string]bool{}
	for o := range names {
		if o != p {
			aliasNames[o.Name()] = true
		}
	}
	if len(aliasNames) > 0 {
		eachListIn(body, func(list []ast.Stmt) []ast.Stmt {
			kept := list[:0]
			for _, s := range list {
				if a, ok := s.(*ast.AssignStmt); ok && len(a.Lhs) == 1 && len(a.Rhs) == 1 && blank(a.Lhs[0]) {
					if rId, okR := a.Rhs[0].(*ast.Ident); okR && aliasNames[rId.Name] {
						continue
					}
				}
				kept = append(kept, s)
			}
			return kept
		})
	}
}

func isStarNewExpr(e ast.Expr) bool {
	star, ok := ast.Unparen(e).(*ast.StarExpr)
	if !ok {
		return false
	}
	c, ok := ast.Unparen(star.X).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return false
	}
	id, ok := ast.Unparen(c.Fun).(*ast.Ident)
	return ok && id.Name == "new"
}

// matchBytesFinisher checks whether parameter `argIdx` (`parts`) of `finDecl` is ONLY used in:
//   - `parts.Len()` (which `*rt.Builder` also provides!)
//   - `rt.JoinBytes(parts.AppendOwned(last))` (which becomes `parts.WriteBytes(last); ... = parts.Bytes()`)
func (r *refiner) matchBytesFinisher(finDecl *ast.FuncDecl, argIdx int) types.Object {
	if finDecl.Body == nil || finDecl.Type.Params == nil {
		return nil
	}
	var params []types.Object
	for _, f := range finDecl.Type.Params.List {
		for _, nm := range f.Names {
			params = append(params, r.info.Defs[nm])
		}
	}
	if argIdx >= len(params) || params[argIdx] == nil {
		return nil
	}
	partsObj := params[argIdx]
	if !library(listElemType(partsObj.Type()), "Bytes") {
		return nil
	}
	ok := true
	sawJoinAppend := false
	walk(finDecl.Body, func(n ast.Node, parents []ast.Node) {
		if !ok {
			return
		}
		id, isId := n.(*ast.Ident)
		if !isId || r.info.Uses[id] != partsObj {
			return
		}
		if len(parents) < 2 {
			ok = false
			return
		}
		sel, isS := parents[len(parents)-1].(*ast.SelectorExpr)
		c, isC := parents[len(parents)-2].(*ast.CallExpr)
		if !isS || !isC || sel.X != id || ast.Unparen(c.Fun) != sel {
			ok = false
			return
		}
		if sel.Sel.Name == "Len" && len(c.Args) == 0 {
			return
		}
		// Match `rt.JoinBytes(parts.AppendOwned(last))` on RHS of an AssignStmt!
		if sel.Sel.Name == "AppendOwned" && len(c.Args) == 1 && len(parents) >= 4 {
			if jc, isJC := parents[len(parents)-3].(*ast.CallExpr); isJC && len(jc.Args) == 1 && jc.Args[0] == c {
				if jsel, isJS := ast.Unparen(jc.Fun).(*ast.SelectorExpr); isJS && jsel.Sel.Name == "JoinBytes" && isRTPkg(r, jsel.X) {
					if a, isA := parents[len(parents)-4].(*ast.AssignStmt); isA && len(a.Lhs) == 1 && len(a.Rhs) == 1 && a.Rhs[0] == jc {
						sawJoinAppend = true
						return
					}
				}
			}
		}
		ok = false
	})
	if !ok || !sawJoinAppend {
		return nil
	}
	return partsObj
}

func (r *refiner) rewriteBytesFinisher(finDecl *ast.FuncDecl, argIdx int, partsObj types.Object) {
	// 1. Change param `argIdx`'s type to `*rt.Builder`.
	idx := 0
	for _, f := range finDecl.Type.Params.List {
		for range f.Names {
			if idx == argIdx {
				f.Type = &ast.StarExpr{X: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")}}
			}
			idx++
		}
	}
	// 2. Replace `t = rt.JoinBytes(parts.AppendOwned(last))` with `parts.WriteBytes(last); t = parts.Bytes()`.
	eachListIn(finDecl.Body, func(list []ast.Stmt) []ast.Stmt {
		for i := 0; i < len(list); i++ {
			a, ok := list[i].(*ast.AssignStmt)
			if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			jc, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
			if !ok || len(jc.Args) != 1 {
				continue
			}
			jsel, ok := ast.Unparen(jc.Fun).(*ast.SelectorExpr)
			if !ok || jsel.Sel.Name != "JoinBytes" || !isRTPkg(r, jsel.X) {
				continue
			}
			ac, ok := ast.Unparen(jc.Args[0]).(*ast.CallExpr)
			if !ok || len(ac.Args) != 1 {
				continue
			}
			asel, ok := ast.Unparen(ac.Fun).(*ast.SelectorExpr)
			if !ok || asel.Sel.Name != "AppendOwned" || r.object(asel.X) != partsObj {
				continue
			}
			writeStmt := &ast.ExprStmt{X: &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: ident(partsObj.Name()), Sel: ident("WriteBytes")},
				Args: []ast.Expr{ac.Args[0]},
			}}
			a.Rhs[0] = &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(partsObj.Name()), Sel: ident("Bytes")}}
			list = slices.Insert(list, i, ast.Stmt(writeStmt))
			i++
		}
		return list
	})
}

// flattenBytesConcat splits nested `a.Concat(b)` calls on `rt.Bytes` into their
// left-to-right operand list so `JoinBytes(ListOf(...))` and `Sha256(...)` can sink
// every component directly into `rt.Builder` or `rt.Sha256Concat2`/`3`.
func (r *refiner) flattenBytesConcat(e ast.Expr) []ast.Expr {
	u := ast.Unparen(e)
	c, ok := u.(*ast.CallExpr)
	if ok && len(c.Args) == 1 {
		if sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr); isSel && sel.Sel.Name == "Concat" {
			if t := r.info.TypeOf(sel.X); t != nil && library(t, "Bytes") {
				left := r.flattenBytesConcat(sel.X)
				right := r.flattenBytesConcat(c.Args[0])
				return append(left, right...)
			}
		}
	}
	return []ast.Expr{e}
}

// matchSha256ConcatParts extracts 2 or 3 byte operands from `a.Concat(b)[.Concat(c)]`
// or `rt.JoinBytes(rt.ListOf[rt.Bytes](a, b[, c]))` passed to `rt.Sha256(...)`.
func (r *refiner) matchSha256ConcatParts(e ast.Expr) []ast.Expr {
	u := ast.Unparen(e)
	if c, ok := u.(*ast.CallExpr); ok && len(c.Args) == 1 {
		if sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr); isSel && sel.Sel.Name == "JoinBytes" && isRTPkg(r, sel.X) {
			if args := r.matchListOfArgs(c.Args[0]); len(args) >= 2 {
				var flat []ast.Expr
				for _, a := range args {
					flat = append(flat, r.flattenBytesConcat(a)...)
				}
				if len(flat) == 2 || len(flat) == 3 {
					return flat
				}
			}
			return nil
		}
	}
	parts := r.flattenBytesConcat(u)
	if len(parts) == 2 || len(parts) == 3 {
		return parts
	}
	return nil
}

// ---- Case 4: Recursive List[Bytes] Cluster DPS Sinking (`cbor_codec` & binary serializers) ----
//
// Sinks a closed mutually-recursive group of `List[Bytes]` encoder functions (e.g.
// `{encodeInto, encodeArrayItems, encodeMapEntries}` invoked from `rt.JoinBytes(encodeInto(..., ListOf()))`)
// into a single `*rt.Builder` parameter with void return, eliminating 100% of intermediate
// `List[Bytes]` slice growth and single-byte/header `Bytes` allocations.
func (r *refiner) sinkRecursiveBytesClusters(
	funcs map[types.Object]*ast.FuncDecl,
	callSites map[types.Object][]*ast.CallExpr,
	callParent map[*ast.CallExpr]ast.Node,
	asValue map[types.Object]bool,
) {
	// Map each call expression to its enclosing top-level function.
	callInFn := map[*ast.CallExpr]types.Object{}
	for fnObj, fn := range funcs {
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				callInFn[c] = fnObj
			}
			return true
		})
	}

	// 1. Collect candidate functions returning `rt.List[rt.Bytes]` with an `rt.List[rt.Bytes]` param.
	cluster := map[types.Object]int{} // fnObj -> acc param index
	accObjs := map[types.Object]types.Object{}
	for fnObj, fn := range funcs {
		if asValue[fnObj] || fn.Name.Name == "main" || fn.Name.Name == "init" || fn.Type.TypeParams != nil {
			continue
		}
		if fn.Type.Results == nil || len(fn.Type.Results.List) != 1 || len(fn.Type.Results.List[0].Names) != 0 {
			continue
		}
		sig, ok := fnObj.Type().(*types.Signature)
		if !ok || sig.Results().Len() != 1 {
			continue
		}
		retElem := listElemType(sig.Results().At(0).Type())
		if retElem == nil || !library(retElem, "Bytes") {
			continue
		}
		// Pick the last parameter of type `rt.List[rt.Bytes]` (idiomatic accumulator slot).
		accIdx := -1
		var accObj types.Object
		idx := 0
		for _, f := range fn.Type.Params.List {
			for _, nm := range f.Names {
				o := r.info.Defs[nm]
				if o != nil {
					if el := listElemType(o.Type()); el != nil && library(el, "Bytes") {
						accIdx = idx
						accObj = o
					}
				}
				idx++
			}
		}
		if accIdx >= 0 && accObj != nil {
			cluster[fnObj] = accIdx
			accObjs[fnObj] = accObj
		}
	}
	if len(cluster) == 0 {
		return
	}

	isEntryJoinCall := func(c *ast.CallExpr, accIdx int) (*ast.CallExpr, bool) {
		if accIdx >= len(c.Args) || !isEmptyListOfCall(r, c.Args[accIdx]) {
			return nil, false
		}
		jc, ok := callParent[c].(*ast.CallExpr)
		if !ok || len(jc.Args) != 1 || ast.Unparen(jc.Args[0]) != c {
			return nil, false
		}
		sel, ok := ast.Unparen(jc.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "JoinBytes" || !isRTPkg(r, sel.X) {
			return nil, false
		}
		return jc, true
	}

	// 2. Prune cluster to a fixed point until every member's body AND every call site across
	// the entire program strictly follow accumulator-threading DPS rules.
	var pipeCalls map[types.Object]map[*ast.CallExpr]bool
	for {
		pipeCalls = map[types.Object]map[*ast.CallExpr]bool{}
		changed := false
		for fnObj := range cluster {
			pc, ok := r.checkBytesClusterMember(funcs[fnObj], accObjs[fnObj], cluster)
			if !ok {
				delete(cluster, fnObj)
				changed = true
				continue
			}
			pipeCalls[fnObj] = pc
		}
		if changed {
			continue
		}
		for fnObj, accIdx := range cluster {
			valid := true
			for _, c := range callSites[fnObj] {
				if _, isEntry := isEntryJoinCall(c, accIdx); isEntry {
					continue
				}
				caller := callInFn[c]
				if caller != nil && pipeCalls[caller][c] {
					continue
				}
				valid = false
				break
			}
			if !valid {
				delete(cluster, fnObj)
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	if len(cluster) == 0 {
		return
	}

	// 3. Keep only functions reachable from at least one external `rt.JoinBytes(fn(..., ListOf()))` entry.
	reachable := map[types.Object]bool{}
	entryJoins := map[*ast.CallExpr]*ast.CallExpr{} // outer JoinBytes call -> inner cluster call
	var queue []types.Object
	for fnObj, accIdx := range cluster {
		for _, c := range callSites[fnObj] {
			if jc, ok := isEntryJoinCall(c, accIdx); ok {
				entryJoins[jc] = c
				if !reachable[fnObj] {
					reachable[fnObj] = true
					queue = append(queue, fnObj)
				}
			}
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for c := range pipeCalls[cur] {
			if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok {
				if target := r.info.Uses[id]; cluster[target] >= 0 {
					if _, inC := cluster[target]; inC && !reachable[target] {
						reachable[target] = true
						queue = append(queue, target)
					}
				}
			}
		}
	}
	for fnObj := range cluster {
		if !reachable[fnObj] {
			delete(cluster, fnObj)
		}
	}
	if len(cluster) == 0 || len(entryJoins) == 0 {
		return
	}

	// 4. Rewrite every member function in `cluster` to take `*rt.Builder` and return void.
	for fnObj, accIdx := range cluster {
		fn := funcs[fnObj]
		accObj := accObjs[fnObj]
		bbName := accObj.Name()
		// Update param type to `*rt.Builder` and remove result list.
		idx := 0
		for _, f := range fn.Type.Params.List {
			for range f.Names {
				if idx == accIdx {
					f.Type = &ast.StarExpr{X: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")}}
				}
				idx++
			}
		}
		fn.Type.Results = nil
		// Rewrite returns and loop-accumulator assignments inside fn.Body (skipping nested FuncLits).
		r.rewriteBytesClusterBody(fn.Body, accObj, bbName, cluster)
	}

	// 5. Rewrite every `rt.JoinBytes(fn(..., rt.ListOf[rt.Bytes](), ...))` call site.
	for _, fn := range funcs {
		var rw func(e ast.Expr) ast.Expr
		rw = func(e ast.Expr) ast.Expr {
			if e == nil {
				return nil
			}
			walkExprChildren(e, rw)
			jc, ok := e.(*ast.CallExpr)
			if !ok {
				return e
			}
			inner, isEntry := entryJoins[jc]
			if !isEntry {
				return e
			}
			id, ok := ast.Unparen(inner.Fun).(*ast.Ident)
			if !ok {
				return e
			}
			target := r.info.Uses[id]
			accIdx, inC := cluster[target]
			if !inC {
				return e
			}
			inner.Args[accIdx] = &ast.UnaryExpr{Op: token.AND, X: ident("bb__")}
			r.counts["sink-builders"]++
			return &ast.CallExpr{
				Fun: &ast.FuncLit{
					Type: &ast.FuncType{
						Params:  &ast.FieldList{},
						Results: &ast.FieldList{List: []*ast.Field{{Type: &ast.SelectorExpr{X: ident("rt"), Sel: ident("Bytes")}}}},
					},
					Body: &ast.BlockStmt{List: []ast.Stmt{
						&ast.DeclStmt{Decl: &ast.GenDecl{
							Tok: token.VAR,
							Specs: []ast.Spec{&ast.ValueSpec{
								Names: []*ast.Ident{ident("bb__")},
								Type:  &ast.SelectorExpr{X: ident("rt"), Sel: ident("Builder")},
							}},
						}},
						&ast.ExprStmt{X: inner},
						&ast.ReturnStmt{Results: []ast.Expr{
							&ast.CallExpr{Fun: &ast.SelectorExpr{X: ident("bb__"), Sel: ident("Bytes")}},
						}},
					}},
				},
			}
		}
		rewriteNodeExprs(fn.Body, rw)
	}
}

// checkBytesClusterMember verifies that fn uses accObj strictly as a linear DPS Bytes
// accumulator (AppendOwned chains, recursive calls to cluster members, loop self-updates,
// and direct returns) and returns the set of internal cluster calls found in its pipelines.
func (r *refiner) checkBytesClusterMember(
	fn *ast.FuncDecl,
	accObj types.Object,
	cluster map[types.Object]int,
) (map[*ast.CallExpr]bool, bool) {
	pipeCalls := map[*ast.CallExpr]bool{}
	valid := true
	countedUses := 0

	var checkPipe func(e ast.Expr) bool
	checkPipe = func(e ast.Expr) bool {
		e = ast.Unparen(e)
		if r.object(e) == accObj {
			countedUses++
			return true
		}
		c, ok := e.(*ast.CallExpr)
		if !ok {
			return false
		}
		if sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr); isSel && sel.Sel.Name == "AppendOwned" && len(c.Args) == 1 {
			if r.uses(c.Args[0], accObj) {
				return false
			}
			return checkPipe(sel.X)
		}
		if id, isId := ast.Unparen(c.Fun).(*ast.Ident); isId {
			if target := r.info.Uses[id]; target != nil {
				if accIdx, inC := cluster[target]; inC && accIdx < len(c.Args) {
					for i, a := range c.Args {
						if i != accIdx && r.uses(a, accObj) {
							return false
						}
					}
					if checkPipe(c.Args[accIdx]) {
						pipeCalls[c] = true
						return true
					}
				}
			}
		}
		return false
	}

	// Count total uses of accObj in fn.Body (including inside nested FuncLits — any capture fails).
	totalUses := 0
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && r.info.Uses[id] == accObj {
			totalUses++
		}
		return true
	})

	// Walk statements outside nested FuncLits and validate every ReturnStmt / acc AssignStmt / blank discard.
	var walkStmt func(s ast.Stmt)
	walkStmt = func(s ast.Stmt) {
		if !valid || s == nil {
			return
		}
		switch x := s.(type) {
		case *ast.BlockStmt:
			for _, st := range x.List {
				walkStmt(st)
			}
		case *ast.IfStmt:
			walkStmt(x.Init)
			walkStmt(x.Body)
			walkStmt(x.Else)
		case *ast.ForStmt:
			walkStmt(x.Init)
			walkStmt(x.Post)
			walkStmt(x.Body)
		case *ast.RangeStmt:
			walkStmt(x.Body)
		case *ast.SwitchStmt:
			walkStmt(x.Init)
			walkStmt(x.Body)
		case *ast.TypeSwitchStmt:
			walkStmt(x.Init)
			walkStmt(x.Assign)
			walkStmt(x.Body)
		case *ast.CaseClause:
			for _, st := range x.Body {
				walkStmt(st)
			}
		case *ast.LabeledStmt:
			walkStmt(x.Stmt)
		case *ast.ReturnStmt:
			if len(x.Results) != 1 || !checkPipe(x.Results[0]) {
				valid = false
			}
		case *ast.AssignStmt:
			// Blank discard `_ = accObj`
			if len(x.Lhs) == 1 && len(x.Rhs) == 1 && blank(x.Lhs[0]) && r.object(x.Rhs[0]) == accObj {
				countedUses++
				return
			}
			accLane := -1
			for i, l := range x.Lhs {
				if r.object(l) == accObj {
					if x.Tok != token.ASSIGN || accLane >= 0 || len(x.Lhs) != len(x.Rhs) {
						valid = false
						return
					}
					accLane = i
					countedUses++ // LHS use
				}
			}
			if accLane >= 0 {
				for i, rhs := range x.Rhs {
					if i != accLane && r.uses(rhs, accObj) {
						valid = false
						return
					}
				}
				if !checkPipe(x.Rhs[accLane]) {
					valid = false
				}
			}
		}
	}
	walkStmt(fn.Body)
	if !valid || countedUses != totalUses {
		return nil, false
	}
	return pipeCalls, true
}

func (r *refiner) rewriteBytesClusterBody(
	block *ast.BlockStmt,
	accObj types.Object,
	bbName string,
	cluster map[types.Object]int,
) {
	if block == nil {
		return
	}
	var out []ast.Stmt
	for _, s := range block.List {
		switch x := s.(type) {
		case *ast.BlockStmt:
			r.rewriteBytesClusterBody(x, accObj, bbName, cluster)
			out = append(out, x)
		case *ast.IfStmt:
			r.rewriteBytesClusterBody(x.Body, accObj, bbName, cluster)
			if eb, ok := x.Else.(*ast.BlockStmt); ok {
				r.rewriteBytesClusterBody(eb, accObj, bbName, cluster)
			} else if ei, ok := x.Else.(*ast.IfStmt); ok {
				wrap := &ast.BlockStmt{List: []ast.Stmt{ei}}
				r.rewriteBytesClusterBody(wrap, accObj, bbName, cluster)
				x.Else = wrap.List[0]
			}
			out = append(out, x)
		case *ast.ForStmt:
			r.rewriteBytesClusterBody(x.Body, accObj, bbName, cluster)
			out = append(out, x)
		case *ast.RangeStmt:
			r.rewriteBytesClusterBody(x.Body, accObj, bbName, cluster)
			out = append(out, x)
		case *ast.SwitchStmt:
			for _, cc := range x.Body.List {
				cl := cc.(*ast.CaseClause)
				w := &ast.BlockStmt{List: cl.Body}
				r.rewriteBytesClusterBody(w, accObj, bbName, cluster)
				cl.Body = w.List
			}
			out = append(out, x)
		case *ast.TypeSwitchStmt:
			for _, cc := range x.Body.List {
				cl := cc.(*ast.CaseClause)
				w := &ast.BlockStmt{List: cl.Body}
				r.rewriteBytesClusterBody(w, accObj, bbName, cluster)
				cl.Body = w.List
			}
			out = append(out, x)
		case *ast.LabeledStmt:
			w := &ast.BlockStmt{List: []ast.Stmt{x.Stmt}}
			r.rewriteBytesClusterBody(w, accObj, bbName, cluster)
			if len(w.List) == 1 {
				x.Stmt = w.List[0]
			} else {
				x.Stmt = w
			}
			out = append(out, x)
		case *ast.ReturnStmt:
			if len(x.Results) == 1 {
				out = append(out, r.emitBytesAccPipe(x.Results[0], accObj, bbName, cluster)...)
				out = append(out, &ast.ReturnStmt{})
			} else {
				out = append(out, x)
			}
		case *ast.AssignStmt:
			if len(x.Lhs) == 1 && len(x.Rhs) == 1 && blank(x.Lhs[0]) && r.object(x.Rhs[0]) == accObj {
				out = append(out, x)
				continue
			}
			accLane := -1
			for i, l := range x.Lhs {
				if r.object(l) == accObj {
					accLane = i
					break
				}
			}
			if accLane < 0 {
				out = append(out, x)
				continue
			}
			// Preserve exact Go left-to-right multi-assignment evaluation order:
			// evaluate RHS lanes before accLane into temps, emit accLane into bb,
			// evaluate RHS lanes after accLane into temps, then assign non-acc LHS lanes.
			var newLhs, newRhs []ast.Expr
			for i := 0; i < accLane; i++ {
				r.temps++
				tn := fmt.Sprintf("sba__%d", r.temps)
				out = append(out, &ast.AssignStmt{Lhs: []ast.Expr{ident(tn)}, Tok: token.DEFINE, Rhs: []ast.Expr{x.Rhs[i]}})
				newLhs = append(newLhs, x.Lhs[i])
				newRhs = append(newRhs, ident(tn))
			}
			out = append(out, r.emitBytesAccPipe(x.Rhs[accLane], accObj, bbName, cluster)...)
			for i := accLane + 1; i < len(x.Lhs); i++ {
				r.temps++
				tn := fmt.Sprintf("sba__%d", r.temps)
				out = append(out, &ast.AssignStmt{Lhs: []ast.Expr{ident(tn)}, Tok: token.DEFINE, Rhs: []ast.Expr{x.Rhs[i]}})
				newLhs = append(newLhs, x.Lhs[i])
				newRhs = append(newRhs, ident(tn))
			}
			if len(newLhs) > 0 {
				out = append(out, &ast.AssignStmt{Lhs: newLhs, Tok: token.ASSIGN, Rhs: newRhs})
			}
		default:
			out = append(out, x)
		}
	}
	block.List = out
}

// emitBytesAccPipe lowers a validated `List[Bytes]` DPS pipeline expression into
// sequential `*rt.Builder` writes and void cluster calls in exact evaluation order.
func (r *refiner) emitBytesAccPipe(
	e ast.Expr,
	accObj types.Object,
	bbName string,
	cluster map[types.Object]int,
) []ast.Stmt {
	e = ast.Unparen(e)
	if r.object(e) == accObj {
		return nil
	}
	c := e.(*ast.CallExpr)
	if sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr); isSel && sel.Sel.Name == "AppendOwned" && len(c.Args) == 1 {
		stmts := r.emitBytesAccPipe(sel.X, accObj, bbName, cluster)
		return append(stmts, r.emitBuilderWriteBytes(bbName, c.Args[0])...)
	}
	id := ast.Unparen(c.Fun).(*ast.Ident)
	target := r.info.Uses[id]
	accIdx := cluster[target]
	// Evaluate non-simple arguments positioned BEFORE accIdx prior to running inner pipeline,
	// preserving exact Go left-to-right call/trap order (e.g. `encodeInto(ctx, entries.At(i).Value, encodeInto(ctx, entries.At(i).Key, acc))`).
	var stmts []ast.Stmt
	newArgs := make([]ast.Expr, len(c.Args))
	copy(newArgs, c.Args)
	innerIsTrivial := r.object(ast.Unparen(c.Args[accIdx])) == accObj
	if !innerIsTrivial {
		for i := 0; i < accIdx; i++ {
			if !r.isPureSimpleArg(newArgs[i]) {
				r.temps++
				tn := fmt.Sprintf("sba__%d", r.temps)
				stmts = append(stmts, &ast.AssignStmt{Lhs: []ast.Expr{ident(tn)}, Tok: token.DEFINE, Rhs: []ast.Expr{newArgs[i]}})
				newArgs[i] = ident(tn)
			}
		}
	}
	stmts = append(stmts, r.emitBytesAccPipe(c.Args[accIdx], accObj, bbName, cluster)...)
	newArgs[accIdx] = ident(bbName)
	stmts = append(stmts, &ast.ExprStmt{X: &ast.CallExpr{Fun: c.Fun, Args: newArgs}})
	return stmts
}

// emitBuilderWriteBytes writes a `rt.Bytes` chunk into builder `bbName`, sinking
// `rt.ByteOf`, `rt.Bytes2/3/4`, `rt.Word16be`, `rt.Int16be`, `rt.Word32be`, `rt.Int32be`
// straight into zero-allocation `rt.Builder` methods.
func (r *refiner) emitBuilderWriteBytes(bbName string, chunk ast.Expr) []ast.Stmt {
	u := ast.Unparen(chunk)
	if c, ok := u.(*ast.CallExpr); ok {
		if sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr); isSel && isRTPkg(r, sel.X) {
			if len(c.Args) == 1 {
				if info, isPack := bytePackMethod[sel.Sel.Name]; isPack {
					return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: ident(bbName), Sel: ident(info.method)},
						Args: []ast.Expr{c.Args[0]},
					}}}
				}
			}
			if (sel.Sel.Name == "Bytes2" && len(c.Args) == 2) ||
				(sel.Sel.Name == "Bytes3" && len(c.Args) == 3) ||
				(sel.Sel.Name == "Bytes4" && len(c.Args) == 4) {
				out := make([]ast.Stmt, 0, len(c.Args))
				for _, a := range c.Args {
					out = append(out, &ast.ExprStmt{X: &ast.CallExpr{
						Fun:  &ast.SelectorExpr{X: ident(bbName), Sel: ident("AddU8")},
						Args: []ast.Expr{a},
					}})
				}
				return out
			}
		}
	}
	return []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{
		Fun:  &ast.SelectorExpr{X: ident(bbName), Sel: ident("WriteBytes")},
		Args: []ast.Expr{chunk},
	}}}
}
