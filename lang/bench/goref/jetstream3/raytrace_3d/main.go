package main

import (
	"fmt"
	"math"
)

type vec3 struct {
	x, y, z float64
}

type material struct {
	color      vec3
	reflection float64
}

type light struct {
	pos    vec3
	colour vec3
}

type triangle struct {
	axis       int
	normal     vec3
	nu, nv, nd float64
	eu, ev     float64
	nu1, nv1   float64
	nu2, nv2   float64
	material   material
	isFloor    bool
}

type scene struct {
	triangles  [14]triangle
	lights     [3]light
	ambient    vec3
	background vec3
}

type camera struct {
	origin vec3
	d0, d1 vec3
	d2, d3 vec3
}

func add(a, b vec3) vec3 {
	return vec3{a.x + b.x, a.y + b.y, a.z + b.z}
}

func sub(a, b vec3) vec3 {
	return vec3{a.x - b.x, a.y - b.y, a.z - b.z}
}

func scalev(a, b vec3) vec3 {
	return vec3{a.x * b.x, a.y * b.y, a.z * b.z}
}

func scale(a vec3, k float64) vec3 {
	return vec3{a.x * k, a.y * k, a.z * k}
}

func dot(a, b vec3) float64 {
	return a.x*b.x + a.y*b.y + a.z*b.z
}

func cross(a, b vec3) vec3 {
	return vec3{
		a.y*b.z - a.z*b.y,
		a.z*b.x - a.x*b.z,
		a.x*b.y - a.y*b.x,
	}
}

func lengthVec(a vec3) float64 {
	return math.Sqrt(a.x*a.x + a.y*a.y + a.z*a.z)
}

func normalise(a vec3) vec3 {
	l := lengthVec(a)
	return vec3{a.x / l, a.y / l, a.z / l}
}

func comp(a vec3, axis int) float64 {
	if axis == 0 {
		return a.x
	}
	if axis == 1 {
		return a.y
	}
	return a.z
}

func makeTriangle(p1, p2, p3 vec3, isFloor bool) triangle {
	edge1 := sub(p3, p1)
	edge2 := sub(p2, p1)
	normal := cross(edge1, edge2)
	ax, ay, az := math.Abs(normal.x), math.Abs(normal.y), math.Abs(normal.z)
	var axis int
	if ax > ay {
		if ax > az {
			axis = 0
		} else {
			axis = 2
		}
	} else if ay > az {
		axis = 1
	} else {
		axis = 2
	}
	u := (axis + 1) % 3
	v := (axis + 2) % 3
	u1, v1 := comp(edge1, u), comp(edge1, v)
	u2, v2 := comp(edge2, u), comp(edge2, v)
	nAxis := comp(normal, axis)
	det := u1*v2 - v1*u2
	return triangle{
		axis:     axis,
		normal:   normalise(normal),
		nu:       comp(normal, u) / nAxis,
		nv:       comp(normal, v) / nAxis,
		nd:       dot(normal, p1) / nAxis,
		eu:       comp(p1, u),
		ev:       comp(p1, v),
		nu1:      u1 / det,
		nv1:      -v1 / det,
		nu2:      v2 / det,
		nv2:      -u2 / det,
		material: material{color: vec3{0.7, 0.7, 0.7}, reflection: 0.0},
		isFloor:  isFloor,
	}
}

func rem2(a float64) float64 {
	return a - math.Trunc(a/2.0)*2.0
}

func posMod2(a float64) float64 {
	return rem2(rem2(a) + 2.0)
}

var (
	floorGreen = material{color: vec3{0.0, 0.4, 0.0}, reflection: 0.0}
	floorGrey  = material{color: vec3{0.4, 0.4, 0.4}, reflection: 1.0}
)

func floorShader(pos vec3) material {
	x := posMod2(pos.x / 32.0)
	z := posMod2(pos.z/32.0 + 0.3)
	if (x < 1.0) != (z < 1.0) {
		return floorGrey
	}
	return floorGreen
}

func isBlocked(tris *[14]triangle, orig, dir vec3, far float64) bool {
	ox, oy, oz := orig.x, orig.y, orig.z
	dx, dy, dz := dir.x, dir.y, dir.z
	for i := range tris {
		tri := &tris[i]
		var da, du, dv, oa, ou, ov float64
		switch tri.axis {
		case 0:
			da, du, dv = dx, dy, dz
			oa, ou, ov = ox, oy, oz
		case 1:
			da, du, dv = dy, dz, dx
			oa, ou, ov = oy, oz, ox
		default:
			da, du, dv = dz, dx, dy
			oa, ou, ov = oz, ox, oy
		}
		d := da + tri.nu*du + tri.nv*dv
		if d == 0.0 {
			continue
		}
		t := (tri.nd - oa - tri.nu*ou - tri.nv*ov) / d
		if !(t >= 0.0001 && t <= far) {
			continue
		}
		pu := ou + t*du - tri.eu
		pv := ov + t*dv - tri.ev
		a2 := pv*tri.nu1 + pu*tri.nv1
		if a2 < -1e-9 {
			continue
		}
		a3 := pu*tri.nu2 + pv*tri.nv2
		if a3 < -1e-9 || a2+a3 > 1.0+1e-9 {
			continue
		}
		return true
	}
	return false
}

func sceneIntersect(sc *scene, orig, dir vec3, near, far float64, depth int) vec3 {
	closest := -1
	bestT := far
	ox, oy, oz := orig.x, orig.y, orig.z
	dx, dy, dz := dir.x, dir.y, dir.z
	for i := range sc.triangles {
		tri := &sc.triangles[i]
		var da, du, dv, oa, ou, ov float64
		switch tri.axis {
		case 0:
			da, du, dv = dx, dy, dz
			oa, ou, ov = ox, oy, oz
		case 1:
			da, du, dv = dy, dz, dx
			oa, ou, ov = oy, oz, ox
		default:
			da, du, dv = dz, dx, dy
			oa, ou, ov = oz, ox, oy
		}
		d := da + tri.nu*du + tri.nv*dv
		if d == 0.0 {
			continue
		}
		t := (tri.nd - oa - tri.nu*ou - tri.nv*ov) / d
		if !(t >= near && t <= bestT) {
			continue
		}
		pu := ou + t*du - tri.eu
		pv := ov + t*dv - tri.ev
		a2 := pv*tri.nu1 + pu*tri.nv1
		if a2 < -1e-9 {
			continue
		}
		a3 := pu*tri.nu2 + pv*tri.nv2
		if a3 < -1e-9 || a2+a3 > 1.0+1e-9 {
			continue
		}
		bestT = t
		closest = i
	}
	if closest < 0 {
		return sc.background
	}
	tri := &sc.triangles[closest]
	hit := add(orig, scale(dir, bestT))
	normal := tri.normal
	if dot(dir, normal) > 0.0 {
		normal = vec3{-normal.x, -normal.y, -normal.z}
	}
	mat := tri.material
	if tri.isFloor {
		mat = floorShader(hit)
	}
	doReflect := mat.reflection > 0.001 && depth > 0
	var reflected vec3
	if doReflect {
		reflDir := add(scale(normal, -2.0*dot(dir, normal)), dir)
		reflected = sceneIntersect(sc, hit, reflDir, 0.0001, 1000000.0, depth-1)
		if mat.reflection >= 0.999999 {
			return reflected
		}
	}
	l := sc.ambient
	for i := range sc.lights {
		lt := &sc.lights[i]
		toLight := sub(lt.pos, hit)
		dist := lengthVec(toLight)
		ldir := scale(toLight, 1.0/dist)
		if !isBlocked(&sc.triangles, hit, ldir, dist-0.0001) {
			nl := dot(normal, ldir)
			if nl > 0.0 {
				l = add(l, scale(lt.colour, nl))
			}
		}
	}
	lit := scalev(l, mat.color)
	if doReflect {
		return add(scale(lit, 1.0-mat.reflection), scale(reflected, mat.reflection))
	}
	return lit
}

func transformMat(m *[16]float64, v vec3) vec3 {
	return vec3{
		m[0]*v.x + m[1]*v.y + m[2]*v.z + m[3],
		m[4]*v.x + m[5]*v.y + m[6]*v.z + m[7],
		m[8]*v.x + m[9]*v.y + m[10]*v.z + m[11],
	}
}

func makeCamera(origin, lookat, up vec3) camera {
	zaxis := normalise(sub(lookat, origin))
	xaxis := normalise(cross(up, zaxis))
	yaxis := normalise(cross(xaxis, vec3{-zaxis.x, -zaxis.y, -zaxis.z}))
	m := [16]float64{
		xaxis.x, yaxis.x, zaxis.x, 0.0,
		xaxis.y, yaxis.y, zaxis.y, 0.0,
		xaxis.z, yaxis.z, zaxis.z, 0.0,
		0.0, 0.0, 0.0, 0.0,
	}
	return camera{
		origin: origin,
		d0:     transformMat(&m, normalise(vec3{-0.7, 0.7, 1.0})),
		d1:     transformMat(&m, normalise(vec3{0.7, 0.7, 1.0})),
		d2:     transformMat(&m, normalise(vec3{0.7, -0.7, 1.0})),
		d3:     transformMat(&m, normalise(vec3{-0.7, -0.7, 1.0})),
	}
}

func buildScene() scene {
	tfl := vec3{-10.0, 10.0, -10.0}
	tfr := vec3{10.0, 10.0, -10.0}
	tbl := vec3{-10.0, 10.0, 10.0}
	tbr := vec3{10.0, 10.0, 10.0}
	bfl := vec3{-10.0, -10.0, -10.0}
	bfr := vec3{10.0, -10.0, -10.0}
	bbl := vec3{-10.0, -10.0, 10.0}
	bbr := vec3{10.0, -10.0, 10.0}
	ffl := vec3{-1000.0, -30.0, -1000.0}
	ffr := vec3{1000.0, -30.0, -1000.0}
	fbl := vec3{-1000.0, -30.0, 1000.0}
	fbr := vec3{1000.0, -30.0, 1000.0}
	return scene{
		triangles: [14]triangle{
			makeTriangle(tfl, tfr, bfr, false),
			makeTriangle(tfl, bfr, bfl, false),
			makeTriangle(tbl, tbr, bbr, false),
			makeTriangle(tbl, bbr, bbl, false),
			makeTriangle(tbl, tfl, bbl, false),
			makeTriangle(tfl, bfl, bbl, false),
			makeTriangle(tbr, tfr, bbr, false),
			makeTriangle(tfr, bfr, bbr, false),
			makeTriangle(tbl, tbr, tfr, false),
			makeTriangle(tbl, tfr, tfl, false),
			makeTriangle(bbl, bbr, bfr, false),
			makeTriangle(bbl, bfr, bfl, false),
			makeTriangle(fbl, fbr, ffr, true),
			makeTriangle(fbl, ffr, ffl, true),
		},
		lights: [3]light{
			{pos: vec3{20.0, 38.0, -22.0}, colour: vec3{0.7, 0.3, 0.3}},
			{pos: vec3{-23.0, 40.0, 17.0}, colour: vec3{0.7, 0.3, 0.3}},
			{pos: vec3{23.0, 20.0, 17.0}, colour: vec3{0.7, 0.7, 0.7}},
		},
		ambient:    vec3{0.1, 0.1, 0.1},
		background: vec3{0.8, 0.8, 1.0},
	}
}

func main() {
	const size = 30
	rSum, gSum, bSum := 0.0, 0.0, 0.0
	rgbInt := 0

	for iter := 0; iter < 100; iter++ {
		sc := buildScene()
		cam := makeCamera(vec3{-40.0, 40.0, 40.0}, vec3{0.0, 0.0, 0.0}, vec3{0.0, 1.0, 0.0})
		for y := 0; y < size; y++ {
			yf := float64(y) / float64(size)
			dir0 := add(scale(cam.d0, yf), scale(cam.d3, 1.0-yf))
			dir1 := add(scale(cam.d1, yf), scale(cam.d2, 1.0-yf))
			for x := 0; x < size; x++ {
				xp := float64(x) / float64(size)
				origin := add(scale(cam.origin, xp), scale(cam.origin, 1.0-xp))
				dir := normalise(add(scale(dir0, xp), scale(dir1, 1.0-xp)))
				c := sceneIntersect(&sc, origin, dir, 0.0, 1000000000.0, 4)
				rSum += c.x
				gSum += c.y
				bSum += c.z
				rgbInt += int(math.Floor(c.x*255.0)) + int(math.Floor(c.y*255.0)) + int(math.Floor(c.z*255.0))
			}
		}
	}
	fmt.Printf("%.6f %.6f %.6f %d\n", rSum, gSum, bSum, rgbInt)
}
