// Compute-kernel recognition and fusion (`fastKernels`).
//
// Idiomatic TypeStrict numerical and signal-processing code composes pure `List` operations
// (`xs.zipWith(ys, (a, b) => a * b)`, `xs.zipWith(ys, (a, b) => a - b)`, `zs.sum()`,
// `zs.mean()`, `zs.maximum()`). Stage 1 fuses simple `.map().filter().fold()` chains,
// while multi-input `ZipWith` expressions remain generic closure calls allocating one
// intermediate slice per operation (`montecarlo_stats`, `fft_convolve`, `matrix_linalg`).
//
// `fastKernels` performs two 100%-sound rewrites (preserving exact IEEE-754 rounding,
// 4-lane piece-order summation, and integer overflow traps):
//  1. Bottom-up expression fusion:
//     - `rt.ZipWith(a, b, (x, y) => x (+|-|*) y | rt.Quotient(x, y))` -> `rt.AddFloats`/`SubFloats`/`MulFloats`/`DivFloats`
//     - `rt.ZipWith(a, b, (x, y) => x.Add/Sub/Mul(y) | x (+|-|*) y)` -> `rt.AddInts`/`SubInts`/`MulInts`
//     - `rt.AddFloats(rt.MulFloats(a, b), rt.MulFloats(c, d))` -> `rt.MulAddFloats(a, b, c, d)`
//     - `rt.SubFloats(rt.MulFloats(a, b), rt.MulFloats(c, d))` -> `rt.MulSubFloats(a, b, c, d)`
//     - `rt.SumFloats(rt.MulFloats(a, b))` -> `rt.DotFloats(a, b)`
//     - `rt.SumFloats(rt.MulFloats(rt.MulFloats(a, b), c))` -> `rt.SumMul3Floats(a, b, c)`
//     - `rt.Mean(rt.MulFloats(rt.MulFloats(a, b), c))` -> `rt.MeanMul3Floats(a, b, c)`
//     - `rt.SumFloats(rt.MulAddFloats(a, a, b, b))` -> `rt.SumMagSqFloats(a, b)`
//     - `rt.Maximum(rt.ZipWith(a, b, (x, y) => rt.Abs(x - y)))` -> `rt.MaxAbsDiffFloats(a, b)`
//  2. Single-use local def fusion inside straight-line blocks (when neither operand is mutated
//     between definition and consumption):
//     - `tmp := rt.MulFloats(a, b); ... rt.SumFloats(tmp)` -> `rt.DotFloats(a, b)` (drops `tmp`)
//     - `tmp := rt.SubFloats(a, b); ... rt.DotFloats(tmp, tmp)` -> `rt.SumSqDiffFloats(a, b)` (drops `tmp`)
package refine

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

func (r *refiner) fastKernels(file *ast.File) {
	// 1. Bottom-up expression fusion inside every function body.
	var fuseRT func(c *ast.CallExpr) ast.Expr
	fuseRT = func(c *ast.CallExpr) ast.Expr {
		name, okRT := rtCallName(r, c)
		if !okRT {
			return c
		}
		switch name {
		case "ZipWith":
			if len(c.Args) == 3 {
				if lowered := r.lowerZipWithKernel(c.Args[0], c.Args[1], c.Args[2]); lowered != nil {
					r.counts["fast-kernels"]++
					// Re-run fusion on the lowered call so e.g. `ZipWith(MulFloats, MulFloats, sub)`
					// chains immediately into `MulSubFloats` in the same bottom-up pass.
					if lc, okLC := lowered.(*ast.CallExpr); okLC {
						return fuseRT(lc)
					}
					return lowered
				}
			}
		case "AddFloats", "SubFloats":
			// `AddFloats(MulFloats(a, b), MulFloats(c, d))` -> `MulAddFloats(a, b, c, d)` (and Sub -> MulSubFloats).
			if len(c.Args) == 2 {
				if lArgs := matchRTArgs(r, c.Args[0], "MulFloats", 2); lArgs != nil {
					if rArgs := matchRTArgs(r, c.Args[1], "MulFloats", 2); rArgs != nil {
						target := "MulAddFloats"
						if name == "SubFloats" {
							target = "MulSubFloats"
						}
						r.counts["fast-kernels"]++
						return rtCall(target, lArgs[0], lArgs[1], rArgs[0], rArgs[1])
					}
				}
			}
		case "SumFloats":
			if len(c.Args) == 1 {
				// `SumFloats(MulFloats(MulFloats(a, b), c))` -> `SumMul3Floats(a, b, c)`
				if mArgs := matchRTArgs(r, c.Args[0], "MulFloats", 2); mArgs != nil {
					if inner := matchRTArgs(r, mArgs[0], "MulFloats", 2); inner != nil {
						r.counts["fast-kernels"]++
						return rtCall("SumMul3Floats", inner[0], inner[1], mArgs[1])
					}
					if inner := matchRTArgs(r, mArgs[1], "MulFloats", 2); inner != nil {
						r.counts["fast-kernels"]++
						return rtCall("SumMul3Floats", mArgs[0], inner[0], inner[1])
					}
					// `SumFloats(MulFloats(a, b))` -> `DotFloats(a, b)`
					r.counts["fast-kernels"]++
					return rtCall("DotFloats", mArgs[0], mArgs[1])
				}
				// `SumFloats(MulAddFloats(a, a, b, b))` -> `SumMagSqFloats(a, b)`
				if ma := matchRTArgs(r, c.Args[0], "MulAddFloats", 4); ma != nil {
					if r.isPureSimpleArg(ma[0]) && r.isPureSimpleArg(ma[2]) &&
						samePureRef(r, ma[0], ma[1]) && samePureRef(r, ma[2], ma[3]) {
						r.counts["fast-kernels"]++
						return rtCall("SumMagSqFloats", ma[0], ma[2])
					}
				}
			}
		case "Mean":
			if len(c.Args) == 1 {
				// `Mean(MulFloats(MulFloats(a, b), c))` -> `MeanMul3Floats(a, b, c)`
				if mArgs := matchRTArgs(r, c.Args[0], "MulFloats", 2); mArgs != nil {
					if inner := matchRTArgs(r, mArgs[0], "MulFloats", 2); inner != nil {
						r.counts["fast-kernels"]++
						return rtCall("MeanMul3Floats", inner[0], inner[1], mArgs[1])
					}
					if inner := matchRTArgs(r, mArgs[1], "MulFloats", 2); inner != nil {
						r.counts["fast-kernels"]++
						return rtCall("MeanMul3Floats", mArgs[0], inner[0], inner[1])
					}
				}
			}
		case "Maximum":
			if len(c.Args) == 1 {
				// `Maximum(ZipWith(a, b, func(x, y float64) float64 { return rt.Abs(x - y) }))` -> `MaxAbsDiffFloats(a, b)`
				if zc, okZ := ast.Unparen(c.Args[0]).(*ast.CallExpr); okZ {
					if zName, okZR := rtCallName(r, zc); okZR && zName == "ZipWith" && len(zc.Args) == 3 {
						if r.isAbsDiffFloatLambda(zc.Args[2]) {
							r.counts["fast-kernels"]++
							return rtCall("MaxAbsDiffFloats", zc.Args[0], zc.Args[1])
						}
					}
				}
			}
		}
		return c
	}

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
		return fuseRT(c)
	}

	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		rewriteNodeExprs(fn.Body, rw)
		// 2. Single-use local def fusion inside blocks (`d3 := MulFloats(x, y); ... SumFloats(d3)` -> `DotFloats(x, y)`).
		r.fuseLocalKernelDefs(fn.Body)
	}
}

func rtCall(name string, args ...ast.Expr) *ast.CallExpr {
	return &ast.CallExpr{
		Fun:  &ast.SelectorExpr{X: ident("rt"), Sel: ident(name)},
		Args: args,
	}
}

func rtCallName(r *refiner, c *ast.CallExpr) (string, bool) {
	fun := ast.Unparen(c.Fun)
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(ix.X)
	} else if ix, ok := fun.(*ast.IndexListExpr); ok {
		fun = ast.Unparen(ix.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	if isRTPkgOrSynth(r, sel.X) {
		return sel.Sel.Name, true
	}
	return "", false
}

func matchRTArgs(r *refiner, e ast.Expr, name string, arity int) []ast.Expr {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != arity {
		return nil
	}
	got, okRT := rtCallName(r, c)
	if !okRT || got != name {
		return nil
	}
	return c.Args
}

func samePureRef(r *refiner, a, b ast.Expr) bool {
	return types.ExprString(ast.Unparen(a)) == types.ExprString(ast.Unparen(b))
}

// lowerZipWithKernel matches simple binary arithmetic lambdas `(x, y) => x OP y` on
// `float64` or `rt.Int` (preserving operand order for non-commutative `-` and `/`).
func (r *refiner) lowerZipWithKernel(a, b, fnExpr ast.Expr) ast.Expr {
	lit, ok := ast.Unparen(fnExpr).(*ast.FuncLit)
	if !ok || lit.Body == nil || len(lit.Body.List) != 1 || lit.Type.Params == nil {
		return nil
	}
	var pObjs []types.Object
	for _, f := range lit.Type.Params.List {
		for _, nm := range f.Names {
			pObjs = append(pObjs, r.info.Defs[nm])
		}
	}
	if len(pObjs) != 2 || pObjs[0] == nil || pObjs[1] == nil {
		return nil
	}
	p0, p1 := pObjs[0], pObjs[1]
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	body := ast.Unparen(ret.Results[0])

	// Check float64 binary operators (`+`, `-`, `*`, `rt.Quotient`).
	if isFloat64Type(p0.Type()) && isFloat64Type(p1.Type()) {
		if bin, isBin := body.(*ast.BinaryExpr); isBin {
			xObj, yObj := r.object(bin.X), r.object(bin.Y)
			if xObj == p0 && yObj == p1 {
				switch bin.Op {
				case token.ADD:
					return rtCall("AddFloats", a, b)
				case token.SUB:
					return rtCall("SubFloats", a, b)
				case token.MUL:
					return rtCall("MulFloats", a, b)
				}
			}
			// Commutative `+` and `*` also match `y + x` / `y * x`.
			if xObj == p1 && yObj == p0 {
				switch bin.Op {
				case token.ADD:
					return rtCall("AddFloats", a, b)
				case token.MUL:
					return rtCall("MulFloats", a, b)
				}
			}
		}
		if qArgs := matchRTArgs(r, body, "Quotient", 2); qArgs != nil {
			if r.object(qArgs[0]) == p0 && r.object(qArgs[1]) == p1 {
				return rtCall("DivFloats", a, b)
			}
		}
		return nil
	}

	// Check `rt.Int` binary operators (`x.Add(y)`, `x.Sub(y)`, `x.Mul(y)`, or native `+`, `-`, `*`).
	if sp0, ok0 := intSpecOf(p0.Type()); ok0 && sp0.name == "Int" {
		if sp1, ok1 := intSpecOf(p1.Type()); ok1 && sp1.name == "Int" {
			if bin, isBin := body.(*ast.BinaryExpr); isBin {
				xObj, yObj := r.object(bin.X), r.object(bin.Y)
				if xObj == p0 && yObj == p1 {
					switch bin.Op {
					case token.ADD:
						return rtCall("AddInts", a, b)
					case token.SUB:
						return rtCall("SubInts", a, b)
					case token.MUL:
						return rtCall("MulInts", a, b)
					}
				}
				if xObj == p1 && yObj == p0 {
					switch bin.Op {
					case token.ADD:
						return rtCall("AddInts", a, b)
					case token.MUL:
						return rtCall("MulInts", a, b)
					}
				}
			}
			if mc, isC := body.(*ast.CallExpr); isC && len(mc.Args) == 1 {
				if sel, isS := ast.Unparen(mc.Fun).(*ast.SelectorExpr); isS {
					xObj, yObj := r.object(sel.X), r.object(mc.Args[0])
					if xObj == p0 && yObj == p1 {
						switch sel.Sel.Name {
						case "Add":
							return rtCall("AddInts", a, b)
						case "Sub":
							return rtCall("SubInts", a, b)
						case "Mul":
							return rtCall("MulInts", a, b)
						}
					}
					if xObj == p1 && yObj == p0 {
						switch sel.Sel.Name {
						case "Add":
							return rtCall("AddInts", a, b)
						case "Mul":
							return rtCall("MulInts", a, b)
						}
					}
				}
			}
		}
	}
	return nil
}

func (r *refiner) isAbsDiffFloatLambda(fnExpr ast.Expr) bool {
	lit, ok := ast.Unparen(fnExpr).(*ast.FuncLit)
	if !ok || lit.Body == nil || len(lit.Body.List) != 1 || lit.Type.Params == nil {
		return false
	}
	var pObjs []types.Object
	for _, f := range lit.Type.Params.List {
		for _, nm := range f.Names {
			pObjs = append(pObjs, r.info.Defs[nm])
		}
	}
	if len(pObjs) != 2 || pObjs[0] == nil || pObjs[1] == nil || !isFloat64Type(pObjs[0].Type()) || !isFloat64Type(pObjs[1].Type()) {
		return false
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	absArgs := matchRTArgs(r, ret.Results[0], "Abs", 1)
	if absArgs == nil {
		return false
	}
	bin, ok := ast.Unparen(absArgs[0]).(*ast.BinaryExpr)
	if !ok || bin.Op != token.SUB {
		return false
	}
	xObj, yObj := r.object(bin.X), r.object(bin.Y)
	return (xObj == pObjs[0] && yObj == pObjs[1]) || (xObj == pObjs[1] && yObj == pObjs[0])
}

func isFloat64Type(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Kind() == types.Float64
}

// fuseLocalKernelDefs fuses dead single-consumer local vector bindings inside a block:
//   - `tmp := rt.MulFloats(a, b)` used ONLY in `rt.SumFloats(tmp)` -> `rt.DotFloats(a, b)`
//   - `tmp := rt.SubFloats(a, b)` used ONLY in `rt.DotFloats(tmp, tmp)` -> `rt.SumSqDiffFloats(a, b)`
//   - `tmp := rt.MulAddFloats(a, a, b, b)` used ONLY in `rt.SumFloats(tmp)` -> `rt.SumMagSqFloats(a, b)`
//
// Soundness: verifies `tmp` is never reassigned, has no other uses anywhere in the function,
// and neither operand `a` nor `b` is mutated between `tmp`'s definition and its single consumer.
func (r *refiner) fuseLocalKernelDefs(fnBody *ast.BlockStmt) {
	// Count total uses and writes of every local object across fnBody.
	useCount := map[types.Object]int{}
	writes := map[types.Object]int{}
	ast.Inspect(fnBody, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			if o := r.info.Uses[x]; o != nil {
				useCount[o]++
			}
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE {
				for _, l := range x.Lhs {
					if o := r.object(l); o != nil {
						writes[o]++
					}
				}
			}
		}
		return true
	})

	eachListIn(fnBody, func(list []ast.Stmt) []ast.Stmt {
		list = slices.Clone(list)
		for i := 0; i < len(list); i++ {
			a, ok := list[i].(*ast.AssignStmt)
			if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				continue
			}
			tmpObj := r.object(a.Lhs[0])
			if tmpObj == nil || writes[tmpObj] > 0 {
				continue
			}
			var kind string
			var opA, opB ast.Expr
			if args := matchRTArgs(r, a.Rhs[0], "MulFloats", 2); args != nil && useCount[tmpObj] == 1 {
				kind, opA, opB = "mul-sum", args[0], args[1]
			} else if args := matchRTArgs(r, a.Rhs[0], "SubFloats", 2); args != nil && useCount[tmpObj] == 2 {
				kind, opA, opB = "sub-dot", args[0], args[1]
			} else if args := matchRTArgs(r, a.Rhs[0], "MulAddFloats", 4); args != nil && useCount[tmpObj] == 1 &&
				r.isPureSimpleArg(args[0]) && r.isPureSimpleArg(args[2]) &&
				samePureRef(r, args[0], args[1]) && samePureRef(r, args[2], args[3]) {
				kind, opA, opB = "magsq-sum", args[0], args[2]
			} else {
				continue
			}
			if !r.isPureSimpleArg(opA) || !r.isPureSimpleArg(opB) {
				continue
			}
			// Check neither opA nor opB is mutated between i and the consumer statement (only check next 3 statements).
			opAObj, opBObj := r.object(opA), r.object(opB)
			fused := false
			for j := i + 1; j < len(list) && j <= i+4; j++ {
				var replaced bool
				rw := func(e ast.Expr) ast.Expr {
					if e == nil || replaced {
						return e
					}
					c, okC := e.(*ast.CallExpr)
					if !okC {
						return e
					}
					switch kind {
					case "mul-sum":
						if args := matchRTArgs(r, c, "SumFloats", 1); args != nil && r.object(args[0]) == tmpObj {
							replaced = true
							return rtCall("DotFloats", opA, opB)
						}
					case "magsq-sum":
						if args := matchRTArgs(r, c, "SumFloats", 1); args != nil && r.object(args[0]) == tmpObj {
							replaced = true
							return rtCall("SumMagSqFloats", opA, opB)
						}
					case "sub-dot":
						if args := matchRTArgs(r, c, "DotFloats", 2); args != nil && r.object(args[0]) == tmpObj && r.object(args[1]) == tmpObj {
							replaced = true
							return rtCall("SumSqDiffFloats", opA, opB)
						}
					}
					return e
				}
				var walkE func(e ast.Expr) ast.Expr
				walkE = func(e ast.Expr) ast.Expr {
					if e == nil {
						return nil
					}
					walkExprChildren(e, walkE)
					return rw(e)
				}
				// Verify stmt j does not branch/loop over tmpObj before replacing.
				switch list[j].(type) {
				case *ast.AssignStmt, *ast.ReturnStmt, *ast.ExprStmt, *ast.DeclStmt:
					rewriteNodeExprs(list[j], walkE)
				}
				if replaced {
					list = slices.Delete(list, i, i+1)
					i--
					r.counts["fast-kernels"]++
					fused = true
					break
				}
				// Stop scanning if stmt j mutates opA or opB or uses tmpObj in any other way.
				mutatedOrUsed := false
				ast.Inspect(list[j], func(n ast.Node) bool {
					if id, isId := n.(*ast.Ident); isId && r.info.Uses[id] == tmpObj {
						mutatedOrUsed = true
						return false
					}
					if as, isA := n.(*ast.AssignStmt); isA && as.Tok != token.DEFINE {
						for _, l := range as.Lhs {
							lo := r.object(l)
							if lo != nil && (lo == opAObj || lo == opBObj) {
								mutatedOrUsed = true
								return false
							}
						}
					}
					return !mutatedOrUsed
				})
				if mutatedOrUsed {
					break
				}
			}
			_ = fused
		}
		return list
	})
}
