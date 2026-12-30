package main

import (
	"fmt"
	"math"
)

const (
	n          = 128
	row        = n + 2
	size       = row * row
	iterations = 20
)

type grid [size]float64

func boundary(x *grid, b int) {
	fx := 1.0
	if b == 1 {
		fx = -1.0
	}
	fy := 1.0
	if b == 2 {
		fy = -1.0
	}
	const m = n + 1
	for i := 1; i <= n; i++ {
		x[i*row] = fx * x[1+i*row]
		x[m+i*row] = fx * x[n+i*row]
		x[i] = fy * x[i+row]
		x[i+m*row] = fy * x[i+n*row]
	}
	x[0] = 0.5 * (x[1] + x[row])
	x[m*row] = 0.5 * (x[1+m*row] + x[n*row])
	x[m] = 0.5 * (x[n] + x[m+row])
	x[m+m*row] = 0.5 * (x[n+m*row] + x[m+n*row])
}

func solve(x, x0 *grid, a, c float64, b int) {
	inv := 1.0 / c
	aInv := a * inv
	for k := 0; k < iterations; k++ {
		for j := 1; j <= n; j++ {
			base := j * row
			xr := x[base : base+row]
			xPrev := x[base-row : base]
			xNext := x[base+row : base+2*row]
			x0r := x0[base : base+row]
			last := xr[0]
			for i := 1; i <= n; i++ {
				rhs := (x0r[i] + a*(xr[i+1]+xPrev[i]+xNext[i])) * inv
				last = rhs + aInv*last
				xr[i] = last
			}
		}
		boundary(x, b)
	}
}

func diffuse(x, x0 *grid, b int) {
	solve(x, x0, 0, 1, b)
}

func project(u, v, p, div *grid) {
	const h = -0.5 / 128.0
	for j := 1; j <= n; j++ {
		base := j * row
		ur := u[base : base+row]
		vPrev := v[base-row : base]
		vNext := v[base+row : base+2*row]
		pr := p[base : base+row]
		dr := div[base : base+row]
		for i := 1; i <= n; i++ {
			pr[i] = 0
			dr[i] = h * (ur[i+1] - ur[i-1] + vNext[i] - vPrev[i])
		}
	}
	boundary(div, 0)
	boundary(p, 0)
	solve(p, div, 1, 4, 0)

	const scale = 0.5 * 128.0
	for j := 1; j <= n; j++ {
		base := j * row
		ur := u[base : base+row]
		vr := v[base : base+row]
		pr := p[base : base+row]
		pPrev := p[base-row : base]
		pNext := p[base+row : base+2*row]
		for i := 1; i <= n; i++ {
			ur[i] -= scale * (pr[i+1] - pr[i-1])
			vr[i] -= scale * (pNext[i] - pPrev[i])
		}
	}
	boundary(u, 1)
	boundary(v, 2)
}

func advect(d, d0, u, v *grid, b int, dt float64) {
	dt0 := dt * 128.0
	for j := 1; j <= n; j++ {
		base := j * row
		dr := d[base : base+row]
		ur := u[base : base+row]
		vr := v[base : base+row]
		fj := float64(j)
		for i := 1; i <= n; i++ {
			x := float64(i) - dt0*ur[i]
			if x < 0.5 {
				x = 0.5
			} else if x > 128.5 {
				x = 128.5
			}
			y := fj - dt0*vr[i]
			if y < 0.5 {
				y = 0.5
			} else if y > 128.5 {
				y = 128.5
			}
			i0 := int(x)
			j0 := int(y)
			s1 := x - float64(i0)
			t1 := y - float64(j0)
			s0 := 1.0 - s1
			t0 := 1.0 - t1
			idx := i0 + j0*row
			dr[i] = s0*(t0*d0[idx]+t1*d0[idx+row]) + s1*(t0*d0[idx+1]+t1*d0[idx+1+row])
		}
	}
	boundary(d, b)
}

func main() {
	var dens, dens0, u, u0, v, v0 grid

	const dt = 0.1
	for f := 0; f < 15; f++ {
		for k := 20; k > 0; k-- {
			i := (k*17)%127 + 1
			j := (k*31)%127 + 1
			dens[i+j*row] += 5
			u[i+j*row] += 0.3
			v[j+i*row] += 0.2
		}
		diffuse(&u0, &u, 1)
		diffuse(&v0, &v, 2)
		project(&u0, &v0, &u, &v)
		advect(&u, &u0, &u0, &v0, 1, dt)
		advect(&v, &v0, &u0, &v0, 2, dt)
		project(&u, &v, &u0, &v0)
		diffuse(&dens0, &dens, 0)
		advect(&dens, &dens0, &u, &v, 0, dt)
	}

	var sumDens, sumAbsU float64
	for i := 0; i < size; i++ {
		sumDens += dens[i]
		sumAbsU += math.Abs(u[i])
	}
	fmt.Printf("%.6f %.6f\n", sumDens, sumAbsU)
}
