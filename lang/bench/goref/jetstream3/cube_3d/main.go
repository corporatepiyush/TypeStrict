package main

import (
	"fmt"
	"math"
)

const pi = 3.141592653589793

type vec4 struct {
	x, y, z, w float64
}

type mat4 struct {
	r0, r1, r2, r3 vec4
}

type drawState struct {
	line   [12]bool
	lastPx int
	pxAcc  float64
}

type cubeRun struct {
	sum     float64
	totalPx int
	pxAcc   float64
}

var identity = mat4{
	r0: vec4{1.0, 0.0, 0.0, 0.0},
	r1: vec4{0.0, 1.0, 0.0, 0.0},
	r2: vec4{0.0, 0.0, 1.0, 0.0},
	r3: vec4{0.0, 0.0, 0.0, 1.0},
}

func calcCross(a, b vec4) vec4 {
	return vec4{
		x: a.y*b.z - a.z*b.y,
		y: a.z*b.x - a.x*b.z,
		z: a.x*b.y - a.y*b.x,
		w: 0.0,
	}
}

func calcNormal(v0, v1, v2 vec4) vec4 {
	a := vec4{v0.x - v1.x, v0.y - v1.y, v0.z - v1.z, 0.0}
	b := vec4{v2.x - v1.x, v2.y - v1.y, v2.z - v1.z, 0.0}
	c := calcCross(a, b)
	length := math.Sqrt(c.x*c.x + c.y*c.y + c.z*c.z)
	return vec4{c.x / length, c.y / length, c.z / length, 1.0}
}

func mMultiRow(r vec4, m2 mat4) vec4 {
	return vec4{
		x: r.x*m2.r0.x + r.y*m2.r1.x + r.z*m2.r2.x + r.w*m2.r3.x,
		y: r.x*m2.r0.y + r.y*m2.r1.y + r.z*m2.r2.y + r.w*m2.r3.y,
		z: r.x*m2.r0.z + r.y*m2.r1.z + r.z*m2.r2.z + r.w*m2.r3.z,
		w: r.x*m2.r0.w + r.y*m2.r1.w + r.z*m2.r2.w + r.w*m2.r3.w,
	}
}

func mMulti(m1, m2 mat4) mat4 {
	return mat4{
		r0: mMultiRow(m1.r0, m2),
		r1: mMultiRow(m1.r1, m2),
		r2: mMultiRow(m1.r2, m2),
		r3: mMultiRow(m1.r3, m2),
	}
}

func vMulti(m mat4, v vec4) vec4 {
	return vec4{
		x: m.r0.x*v.x + m.r0.y*v.y + m.r0.z*v.z + m.r0.w*v.w,
		y: m.r1.x*v.x + m.r1.y*v.y + m.r1.z*v.z + m.r1.w*v.w,
		z: m.r2.x*v.x + m.r2.y*v.y + m.r2.z*v.z + m.r2.w*v.w,
		w: m.r3.x*v.x + m.r3.y*v.y + m.r3.z*v.z + m.r3.w*v.w,
	}
}

func vMulti2(m mat4, v vec4) vec4 {
	return vec4{
		x: m.r0.x*v.x + m.r0.y*v.y + m.r0.z*v.z,
		y: m.r1.x*v.x + m.r1.y*v.y + m.r1.z*v.z,
		z: m.r2.x*v.x + m.r2.y*v.y + m.r2.z*v.z,
		w: 0.0,
	}
}

func translate(m mat4, dx, dy, dz float64) mat4 {
	return mMulti(mat4{
		r0: vec4{1.0, 0.0, 0.0, dx},
		r1: vec4{0.0, 1.0, 0.0, dy},
		r2: vec4{0.0, 0.0, 1.0, dz},
		r3: vec4{0.0, 0.0, 0.0, 1.0},
	}, m)
}

func rotateX(m mat4, phi float64) mat4 {
	a := phi * pi / 180.0
	c := math.Cos(a)
	s := math.Sin(a)
	return mMulti(mat4{
		r0: vec4{1.0, 0.0, 0.0, 0.0},
		r1: vec4{0.0, c, -s, 0.0},
		r2: vec4{0.0, s, c, 0.0},
		r3: vec4{0.0, 0.0, 0.0, 1.0},
	}, m)
}

func rotateY(m mat4, phi float64) mat4 {
	a := phi * pi / 180.0
	c := math.Cos(a)
	s := math.Sin(a)
	return mMulti(mat4{
		r0: vec4{c, 0.0, s, 0.0},
		r1: vec4{0.0, 1.0, 0.0, 0.0},
		r2: vec4{-s, 0.0, c, 0.0},
		r3: vec4{0.0, 0.0, 0.0, 1.0},
	}, m)
}

func rotateZ(m mat4, phi float64) mat4 {
	a := phi * pi / 180.0
	c := math.Cos(a)
	s := math.Sin(a)
	return mMulti(mat4{
		r0: vec4{c, -s, 0.0, 0.0},
		r1: vec4{s, c, 0.0, 0.0},
		r2: vec4{0.0, 0.0, 1.0, 0.0},
		r3: vec4{0.0, 0.0, 0.0, 1.0},
	}, m)
}

func drawLine(ds *drawState, from, to vec4) {
	x1, x2 := from.x, to.x
	y1, y2 := from.y, to.y
	dx := math.Abs(x2 - x1)
	dy := math.Abs(y2 - y1)
	sx := -1.0
	if x2 >= x1 {
		sx = 1.0
	}
	sy := -1.0
	if y2 >= y1 {
		sy = 1.0
	}
	x, y := x1, y1
	var numPix int
	if dx >= dy {
		den := dx
		num := den * 0.5
		numPix = int(math.Round(float64(ds.lastPx) + den))
		for i := ds.lastPx; i < numPix; i++ {
			num += dy
			if num >= den {
				num -= den
				y += sy
			}
			x += sx
		}
	} else {
		den := dy
		num := den * 0.5
		numPix = int(math.Round(float64(ds.lastPx) + den))
		for i := ds.lastPx; i < numPix; i++ {
			num += dx
			if num >= den {
				num -= den
				x += sx
			}
			y += sy
		}
	}
	ds.lastPx = numPix
	ds.pxAcc += x + y
}

func drawEdge(ds *drawState, q *[9]vec4, edgeIdx, a, b int) {
	if !ds.line[edgeIdx] {
		drawLine(ds, q[a], q[b])
		ds.line[edgeIdx] = true
	}
}

func drawQube(q *[9]vec4, normals *[6]vec4, mQube mat4) (int, float64) {
	n0 := vMulti2(mQube, normals[0])
	n1 := vMulti2(mQube, normals[1])
	n2 := vMulti2(mQube, normals[2])
	n3 := vMulti2(mQube, normals[3])
	n4 := vMulti2(mQube, normals[4])
	n5 := vMulti2(mQube, normals[5])
	var ds drawState
	if n0.z < 0.0 {
		drawEdge(&ds, q, 0, 0, 1)
		drawEdge(&ds, q, 1, 1, 2)
		drawEdge(&ds, q, 2, 2, 3)
		drawEdge(&ds, q, 3, 3, 0)
	}
	if n1.z < 0.0 {
		drawEdge(&ds, q, 2, 3, 2)
		drawEdge(&ds, q, 9, 2, 6)
		drawEdge(&ds, q, 6, 6, 7)
		drawEdge(&ds, q, 10, 7, 3)
	}
	if n2.z < 0.0 {
		drawEdge(&ds, q, 4, 4, 5)
		drawEdge(&ds, q, 5, 5, 6)
		drawEdge(&ds, q, 6, 6, 7)
		drawEdge(&ds, q, 7, 7, 4)
	}
	if n3.z < 0.0 {
		drawEdge(&ds, q, 4, 4, 5)
		drawEdge(&ds, q, 8, 5, 1)
		drawEdge(&ds, q, 0, 1, 0)
		drawEdge(&ds, q, 11, 0, 4)
	}
	if n4.z < 0.0 {
		drawEdge(&ds, q, 11, 4, 0)
		drawEdge(&ds, q, 3, 0, 3)
		drawEdge(&ds, q, 10, 3, 7)
		drawEdge(&ds, q, 7, 7, 4)
	}
	if n5.z < 0.0 {
		drawEdge(&ds, q, 8, 1, 5)
		drawEdge(&ds, q, 5, 5, 6)
		drawEdge(&ds, q, 9, 6, 2)
		drawEdge(&ds, q, 1, 2, 1)
	}
	return ds.lastPx, ds.pxAcc
}

func initCube(cubeSize int) cubeRun {
	s := float64(cubeSize)
	ns := -s
	q := [9]vec4{
		{ns, ns, s, 1.0},
		{ns, s, s, 1.0},
		{s, s, s, 1.0},
		{s, ns, s, 1.0},
		{ns, ns, ns, 1.0},
		{ns, s, ns, 1.0},
		{s, s, ns, 1.0},
		{s, ns, ns, 1.0},
		{0.0, 0.0, 0.0, 1.0},
	}
	normals := [6]vec4{
		calcNormal(q[0], q[1], q[2]),
		calcNormal(q[3], q[2], q[6]),
		calcNormal(q[7], q[6], q[5]),
		calcNormal(q[4], q[5], q[1]),
		calcNormal(q[4], q[0], q[3]),
		calcNormal(q[1], q[5], q[6]),
	}
	mTrans := translate(identity, 150.0, 150.0, 20.0)
	mQube := mMulti(mTrans, identity)
	for i := 8; i >= 0; i-- {
		q[i] = vMulti(mTrans, q[i])
	}
	totalPx, pxAcc := drawQube(&q, &normals, mQube)
	for loopCount := 0; loopCount <= 50; loopCount++ {
		c := q[8]
		mTrans = translate(identity, -c.x, -c.y, -c.z)
		mTrans = rotateX(mTrans, 1.0)
		mTrans = rotateY(mTrans, 3.0)
		mTrans = rotateZ(mTrans, 5.0)
		mTrans = translate(mTrans, c.x, c.y, c.z)
		mQube = mMulti(mTrans, mQube)
		for i := 8; i >= 0; i-- {
			q[i] = vMulti(mTrans, q[i])
		}
		px, acc := drawQube(&q, &normals, mQube)
		totalPx += px
		pxAcc += acc
	}
	sum := 0.0
	for i := 0; i < 9; i++ {
		sum += q[i].x + q[i].y + q[i].z + q[i].w
	}
	return cubeRun{sum: sum, totalPx: totalPx, pxAcc: pxAcc}
}

func main() {
	sumAcc := 0.0
	pxTotal := 0
	lineAcc := 0.0
	for iter := 0; iter < 120; iter++ {
		for size := 20; size <= 160; size *= 2 {
			r := initCube(size)
			sumAcc += r.sum
			pxTotal += r.totalPx
			lineAcc += r.pxAcc
		}
	}
	fmt.Printf("%.6f %d %.4f\n", sumAcc, pxTotal, lineAcc)
}
