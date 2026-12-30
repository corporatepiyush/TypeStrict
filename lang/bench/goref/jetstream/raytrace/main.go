package main

import (
	"fmt"
	"math"
)

type vec3 struct {
	x, y, z float64
}

type sphere struct {
	centre vec3
	r2     float64
	shade  float64
	mirror float64
}

func add(a, b vec3) vec3 {
	return vec3{a.x + b.x, a.y + b.y, a.z + b.z}
}

func sub(a, b vec3) vec3 {
	return vec3{a.x - b.x, a.y - b.y, a.z - b.z}
}

func scale(a vec3, k float64) vec3 {
	return vec3{a.x * k, a.y * k, a.z * k}
}

func dot(a, b vec3) float64 {
	return a.x*b.x + a.y*b.y + a.z*b.z
}

func unit(a vec3) vec3 {
	return scale(a, 1/math.Sqrt(dot(a, a)))
}

const (
	far    = 1e9
	width  = 480
	height = 360
)

var (
	scene = [5]sphere{
		{centre: vec3{0, -1004, 20}, r2: 1000 * 1000, shade: 0.6, mirror: 0.2},
		{centre: vec3{-3, 0, 18}, r2: 2 * 2, shade: 0.9, mirror: 0.3},
		{centre: vec3{2, 1, 22}, r2: 3 * 3, shade: 0.4, mirror: 0.6},
		{centre: vec3{0, -2, 14}, r2: 1 * 1, shade: 0.8, mirror: 0},
		{centre: vec3{5, -2, 16}, r2: 1.5 * 1.5, shade: 0.7, mirror: 0.4},
	}
	light = unit(vec3{-1, 1, -1})
)

func nearest(origin, dir vec3) (float64, int) {
	best := far
	which := -1
	for i := 0; i < len(scene); i++ {
		s := &scene[i]
		ox := origin.x - s.centre.x
		oy := origin.y - s.centre.y
		oz := origin.z - s.centre.z
		b := ox*dir.x + oy*dir.y + oz*dir.z
		c := ox*ox + oy*oy + oz*oz - s.r2
		under := b*b - c
		if under >= 0 {
			t := -b - math.Sqrt(under)
			if t > 0.001 && t < best {
				best = t
				which = i
			}
		}
	}
	return best, which
}

func trace(origin, dir vec3, depth int) float64 {
	dist, which := nearest(origin, dir)
	if which < 0 {
		return 0.1
	}
	s := &scene[which]
	point := add(origin, scale(dir, dist))
	normal := unit(sub(point, s.centre))
	facing := dot(normal, light)
	if facing < 0 {
		facing = 0
	}
	_, sw := nearest(point, light)
	lit := 0.0
	if sw < 0 {
		lit = 0.8 * facing
	}
	local := s.shade * (0.2 + lit)
	if depth <= 0 || s.mirror == 0 {
		return local
	}
	bounce := sub(dir, scale(normal, 2*dot(dir, normal)))
	return local*(1-s.mirror) + s.mirror*trace(point, bounce, depth-1)
}

func main() {
	var total float64
	origin := vec3{}
	for y := 0; y < height; y++ {
		dy := float64(180-y) / 360.0
		for x := 0; x < width; x++ {
			dir := unit(vec3{float64(x-240) / 360.0, dy, 1})
			total += trace(origin, dir, 3)
		}
	}
	fmt.Printf("%.6f\n", total)
}
