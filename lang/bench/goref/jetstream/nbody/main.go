package main

import (
	"fmt"
	"math"
)

const (
	solarMass = 4 * 3.141592653589793 * 3.141592653589793
	year      = 365.24
)

type body struct {
	x, y, z    float64
	vx, vy, vz float64
	mass       float64
}

func makeBody(x, y, z, vx, vy, vz, mass float64) body {
	return body{
		x:    x,
		y:    y,
		z:    z,
		vx:   vx * year,
		vy:   vy * year,
		vz:   vz * year,
		mass: mass * solarMass,
	}
}

func start() [5]body {
	bs := [5]body{
		{mass: solarMass},
		makeBody(
			4.84143144246472090230e0, -1.16032004402742838500e0, -1.03622044471123090180e-1,
			1.66007664274403694446e-3, 7.69901118419740425324e-3, -6.90460016972063023000e-5,
			9.54791938424326608983e-4,
		),
		makeBody(
			8.34336671824457987170e0, 4.12479856412430479406e0, -4.03523417114321381049e-1,
			-2.76742510726862411505e-3, 4.99852801234917238300e-3, 2.30417297573763929095e-5,
			2.85885980666130812415e-4,
		),
		makeBody(
			1.28943695621391309931e1, -1.51111514016986304500e1, -2.23307578892655732680e-1,
			2.96460137564761618235e-3, 2.37847173959480950905e-3, -2.96589568540237561777e-5,
			4.36624404335156298864e-5,
		),
		makeBody(
			1.53796971148509165061e1, -2.59193146099879640000e1, 1.79258772950371181309e-1,
			2.68067772490322322440e-3, 1.62824170038242295273e-3, -9.51592254519715870000e-5,
			5.15138902046611451319e-5,
		),
	}
	var px, py, pz float64
	for i := 1; i < len(bs); i++ {
		b := &bs[i]
		px += b.vx * b.mass
		py += b.vy * b.mass
		pz += b.vz * b.mass
	}
	bs[0].vx = -px / solarMass
	bs[0].vy = -py / solarMass
	bs[0].vz = -pz / solarMass
	return bs
}

func advance(bs *[5]body, dt float64) {
	for i := 0; i < len(bs); i++ {
		a := &bs[i]
		ax, ay, az := a.x, a.y, a.z
		avx, avy, avz := a.vx, a.vy, a.vz
		amass := a.mass
		for j := i + 1; j < len(bs); j++ {
			b := &bs[j]
			dx := ax - b.x
			dy := ay - b.y
			dz := az - b.z
			d2 := dx*dx + dy*dy + dz*dz
			mag := dt / (d2 * math.Sqrt(d2))
			avx -= dx * b.mass * mag
			avy -= dy * b.mass * mag
			avz -= dz * b.mass * mag
			b.vx += dx * amass * mag
			b.vy += dy * amass * mag
			b.vz += dz * amass * mag
		}
		a.vx, a.vy, a.vz = avx, avy, avz
	}
	for i := 0; i < len(bs); i++ {
		b := &bs[i]
		b.x += dt * b.vx
		b.y += dt * b.vy
		b.z += dt * b.vz
	}
}

func energy(bs *[5]body) float64 {
	var e float64
	for i := 0; i < len(bs); i++ {
		b := &bs[i]
		e += 0.5 * b.mass * (b.vx*b.vx + b.vy*b.vy + b.vz*b.vz)
		for j := i + 1; j < len(bs); j++ {
			o := &bs[j]
			dx := b.x - o.x
			dy := b.y - o.y
			dz := b.z - o.z
			e -= b.mass * o.mass / math.Sqrt(dx*dx+dy*dy+dz*dz)
		}
	}
	return e
}

func main() {
	bs := start()
	e0 := energy(&bs)
	for i := 0; i < 1000000; i++ {
		advance(&bs, 0.01)
	}
	fmt.Printf("%.9f %.9f\n", e0, energy(&bs))
}
