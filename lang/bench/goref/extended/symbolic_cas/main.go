package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Tag uint8

const (
	TagLit Tag = iota
	TagCoef
	TagX
	TagNeg
	TagAdd
	TagSub
	TagMul
	TagSin
	TagCos
	TagExp
)

type Expr struct {
	Tag Tag
	N   int64
	V   float64
	L   *Expr
	R   *Expr
}

var (
	exprX = &Expr{Tag: TagX}
	expr0 = &Expr{Tag: TagLit, N: 0}
	expr1 = &Expr{Tag: TagLit, N: 1}
	expr2 = &Expr{Tag: TagLit, N: 2}
)

func mkLit(n int64) *Expr {
	switch n {
	case 0:
		return expr0
	case 1:
		return expr1
	case 2:
		return expr2
	default:
		return &Expr{Tag: TagLit, N: n}
	}
}

func mkCoef(v float64) *Expr   { return &Expr{Tag: TagCoef, V: v} }
func mkNeg(e *Expr) *Expr      { return &Expr{Tag: TagNeg, L: e} }
func mkAdd(l, r *Expr) *Expr   { return &Expr{Tag: TagAdd, L: l, R: r} }
func mkSub(l, r *Expr) *Expr   { return &Expr{Tag: TagSub, L: l, R: r} }
func mkMul(l, r *Expr) *Expr   { return &Expr{Tag: TagMul, L: l, R: r} }
func mkSin(e *Expr) *Expr      { return &Expr{Tag: TagSin, L: e} }
func mkCos(e *Expr) *Expr      { return &Expr{Tag: TagCos, L: e} }
func mkExp(e *Expr) *Expr      { return &Expr{Tag: TagExp, L: e} }

func evalExpr(e *Expr, x float64) float64 {
	switch e.Tag {
	case TagLit:
		return float64(e.N)
	case TagCoef:
		return e.V
	case TagX:
		return x
	case TagNeg:
		return -evalExpr(e.L, x)
	case TagAdd:
		return evalExpr(e.L, x) + evalExpr(e.R, x)
	case TagSub:
		return evalExpr(e.L, x) - evalExpr(e.R, x)
	case TagMul:
		return evalExpr(e.L, x) * evalExpr(e.R, x)
	case TagSin:
		return math.Sin(evalExpr(e.L, x))
	case TagCos:
		return math.Cos(evalExpr(e.L, x))
	case TagExp:
		return math.Exp(evalExpr(e.L, x))
	}
	return 0
}

func writeExpr(sb *strings.Builder, e *Expr) {
	switch e.Tag {
	case TagLit:
		sb.WriteString(strconv.FormatInt(e.N, 10))
	case TagCoef:
		sb.WriteString(fmt.Sprintf("%.2f", e.V))
	case TagX:
		sb.WriteByte('x')
	case TagNeg:
		sb.WriteString("(-")
		writeExpr(sb, e.L)
		sb.WriteByte(')')
	case TagAdd:
		sb.WriteByte('(')
		writeExpr(sb, e.L)
		sb.WriteByte('+')
		writeExpr(sb, e.R)
		sb.WriteByte(')')
	case TagSub:
		sb.WriteByte('(')
		writeExpr(sb, e.L)
		sb.WriteByte('-')
		writeExpr(sb, e.R)
		sb.WriteByte(')')
	case TagMul:
		sb.WriteByte('(')
		writeExpr(sb, e.L)
		sb.WriteByte('*')
		writeExpr(sb, e.R)
		sb.WriteByte(')')
	case TagSin:
		sb.WriteString("sin(")
		writeExpr(sb, e.L)
		sb.WriteByte(')')
	case TagCos:
		sb.WriteString("cos(")
		writeExpr(sb, e.L)
		sb.WriteByte(')')
	case TagExp:
		sb.WriteString("exp(")
		writeExpr(sb, e.L)
		sb.WriteByte(')')
	}
}

func printExprLen(e *Expr) int64 {
	var sb strings.Builder
	writeExpr(&sb, e)
	return int64(sb.Len())
}

func exprSize(e *Expr) int64 {
	switch e.Tag {
	case TagLit, TagCoef, TagX:
		return 1
	case TagNeg, TagSin, TagCos, TagExp:
		return 1 + exprSize(e.L)
	case TagAdd, TagSub, TagMul:
		return 1 + exprSize(e.L) + exprSize(e.R)
	}
	return 0
}

func diff(e *Expr) *Expr {
	switch e.Tag {
	case TagLit, TagCoef:
		return expr0
	case TagX:
		return expr1
	case TagNeg:
		return mkNeg(diff(e.L))
	case TagAdd:
		return mkAdd(diff(e.L), diff(e.R))
	case TagSub:
		return mkSub(diff(e.L), diff(e.R))
	case TagMul:
		return mkAdd(mkMul(diff(e.L), e.R), mkMul(e.L, diff(e.R)))
	case TagSin:
		return mkMul(mkCos(e.L), diff(e.L))
	case TagCos:
		return mkMul(mkNeg(mkSin(e.L)), diff(e.L))
	case TagExp:
		return mkMul(mkExp(e.L), diff(e.L))
	}
	return expr0
}

func simplifyOnce(e *Expr) *Expr {
	switch e.Tag {
	case TagLit, TagCoef, TagX:
		return e
	case TagNeg:
		inner := simplifyOnce(e.L)
		if inner.Tag == TagLit {
			if inner.N == 0 {
				return expr0
			}
			return mkLit(-inner.N)
		}
		if inner.Tag == TagNeg {
			return inner.L
		}
		return mkNeg(inner)
	case TagAdd:
		l := simplifyOnce(e.L)
		r := simplifyOnce(e.R)
		if l.Tag == TagLit && l.N == 0 {
			return r
		}
		if r.Tag == TagLit && r.N == 0 {
			return l
		}
		if l.Tag == TagX && r.Tag == TagX {
			return mkMul(expr2, exprX)
		}
		if l.Tag == TagLit && r.Tag == TagLit {
			return mkLit(l.N + r.N)
		}
		if l.Tag == TagCoef && r.Tag == TagCoef {
			return mkCoef(l.V + r.V)
		}
		if l.Tag == TagMul && l.L.Tag == TagLit && l.R.Tag == TagX && r.Tag == TagX {
			return mkMul(mkLit(l.L.N+1), exprX)
		}
		if l.Tag == TagX && r.Tag == TagMul && r.L.Tag == TagLit && r.R.Tag == TagX {
			return mkMul(mkLit(r.L.N+1), exprX)
		}
		if l.Tag == TagMul && l.L.Tag == TagLit && l.R.Tag == TagX &&
			r.Tag == TagMul && r.L.Tag == TagLit && r.R.Tag == TagX {
			return mkMul(mkLit(l.L.N+r.L.N), exprX)
		}
		return mkAdd(l, r)
	case TagSub:
		l := simplifyOnce(e.L)
		r := simplifyOnce(e.R)
		if r.Tag == TagLit && r.N == 0 {
			return l
		}
		if l.Tag == TagLit && l.N == 0 {
			return mkNeg(r)
		}
		if l.Tag == TagX && r.Tag == TagX {
			return expr0
		}
		if l.Tag == TagLit && r.Tag == TagLit {
			return mkLit(l.N - r.N)
		}
		if l.Tag == TagCoef && r.Tag == TagCoef {
			return mkCoef(l.V - r.V)
		}
		return mkSub(l, r)
	case TagMul:
		l := simplifyOnce(e.L)
		r := simplifyOnce(e.R)
		if (l.Tag == TagLit && l.N == 0) || (r.Tag == TagLit && r.N == 0) {
			return expr0
		}
		if l.Tag == TagLit && l.N == 1 {
			return r
		}
		if r.Tag == TagLit && r.N == 1 {
			return l
		}
		if l.Tag == TagLit && l.N == -1 {
			return mkNeg(r)
		}
		if r.Tag == TagLit && r.N == -1 {
			return mkNeg(l)
		}
		if l.Tag == TagLit && r.Tag == TagLit {
			return mkLit(l.N * r.N)
		}
		if l.Tag == TagCoef && r.Tag == TagCoef {
			return mkCoef(l.V * r.V)
		}
		if l.Tag == TagLit && r.Tag == TagMul && r.L.Tag == TagLit {
			return mkMul(mkLit(l.N*r.L.N), r.R)
		}
		if l.Tag == TagMul && l.L.Tag == TagLit && r.Tag == TagLit {
			return mkMul(mkLit(l.L.N*r.N), l.R)
		}
		return mkMul(l, r)
	case TagSin:
		inner := simplifyOnce(e.L)
		if inner.Tag == TagLit && inner.N == 0 {
			return expr0
		}
		return mkSin(inner)
	case TagCos:
		inner := simplifyOnce(e.L)
		if inner.Tag == TagLit && inner.N == 0 {
			return expr1
		}
		return mkCos(inner)
	case TagExp:
		inner := simplifyOnce(e.L)
		if inner.Tag == TagLit && inner.N == 0 {
			return expr1
		}
		return mkExp(inner)
	}
	return e
}

func simplifyN(e *Expr, passes int) *Expr {
	cur := e
	for i := 0; i < passes; i++ {
		cur = simplifyOnce(cur)
	}
	return cur
}

func powX(deg int) *Expr {
	if deg <= 0 {
		return expr1
	}
	if deg == 1 {
		return exprX
	}
	return mkMul(exprX, powX(deg-1))
}

func buildDeepExpr(variant int64) *Expr {
	c2 := 2 + (variant % 3)
	c3 := 1 + (variant % 4)
	poly := mkAdd(
		mkSub(mkAdd(powX(5), mkMul(mkLit(c3), powX(3))), mkMul(mkLit(c2), powX(2))),
		mkAdd(mkMul(mkLit(5), exprX), mkLit(7+variant)),
	)
	trig := mkMul(mkSin(mkMul(expr2, exprX)), mkCos(mkAdd(exprX, mkCoef(0.1*float64(variant)))))
	expo := mkMul(mkExp(mkMul(mkCoef(0.35), exprX)), mkAdd(powX(2), expr1))
	return mkAdd(mkAdd(poly, trig), expo)
}

func newton(f, df *Expr, x0 float64, iters int) float64 {
	x := x0
	for i := 0; i <= iters; i++ {
		fx := evalExpr(f, x)
		if i == iters || math.Abs(fx) < 1e-12 {
			return x
		}
		dfx := evalExpr(df, x)
		x -= fx / dfx
	}
	return x
}

func main() {
	var deepSizeSum, deepPrintLenSum int64
	var deepEvalSum float64
	for v := int64(0); v < 120; v++ {
		deep := buildDeepExpr(v)
		d1 := simplifyN(diff(deep), 3)
		d2 := simplifyN(diff(d1), 3)
		d3 := simplifyN(diff(d2), 3)
		xPt := 0.4 + 0.015*float64(v)
		deepSizeSum += exprSize(deep) + exprSize(d1) + exprSize(d2) + exprSize(d3)
		deepEvalSum += evalExpr(deep, xPt) + evalExpr(d1, xPt) + evalExpr(d2, xPt) + evalExpr(d3, xPt)
		deepPrintLenSum += printExprLen(deep) + printExprLen(d1) + printExprLen(d2)
	}

	var rootSum, curvSum, maxRes float64
	var nodeSum, printLenSum int64
	for k := int64(0); k < 2000; k++ {
		a3 := 2 + (k % 4)
		a1 := 4 + (k % 5)
		b1 := 0.25 + 0.04*float64(k%7)
		b2 := 0.18 + 0.03*float64(k%5)
		cExp := 0.25 + 0.02*float64(k%11)
		target := -4.0 + 0.004*float64(k)

		halfX := mkMul(mkCoef(0.5), exprX)
		g := mkSub(
			mkAdd(
				mkAdd(powX(5), mkAdd(mkMul(mkLit(a3), powX(3)), mkMul(mkLit(a1), exprX))),
				mkAdd(
					mkAdd(mkMul(mkCoef(b1), mkSin(exprX)), mkMul(mkCoef(b2), mkMul(mkSin(halfX), mkCos(halfX)))),
					mkMul(mkCoef(cExp), mkExp(mkMul(mkCoef(0.1), exprX))),
				),
			),
			mkCoef(target),
		)
		dg := simplifyN(diff(g), 3)
		d2g := simplifyN(diff(dg), 2)
		root := newton(g, dg, 0.0, 12)
		res := math.Abs(evalExpr(g, root))
		curv := evalExpr(d2g, root)
		rootSum += root
		curvSum += curv
		if res > maxRes {
			maxRes = res
		}
		nodeSum += exprSize(dg) + exprSize(d2g)
		if k%40 == 0 {
			printLenSum += printExprLen(dg)
		}
	}

	fmt.Printf("deep_sz=%d deep_ev=%.6f deep_plen=%d roots=%.6f curv=%.6f res=%.6f nodes=%d psum=%d\n",
		deepSizeSum, deepEvalSum, deepPrintLenSum, rootSum, curvSum, maxRes, nodeSum, printLenSum)
}
