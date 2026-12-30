package main

import (
	"fmt"
	"math"
)

func isFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

func finiteOr(x, fallback float64) float64 {
	if isFinite(x) {
		return x
	}
	return fallback
}

func keplerEnergy(x, y, vx, vy, m, mu float64) float64 {
	r := math.Sqrt(x*x + y*y)
	return 0.5*m*(vx*vx+vy*vy) - m*mu/r
}

func keplerAngMom(x, y, vx, vy, m float64) float64 {
	return m * (x*vy - y*vx)
}

func runKepler(x, y, vx, vy, mu, dt float64, steps int) (float64, float64, float64, float64) {
	half := 0.5 * dt
	sixth := dt / 6.0
	for s := 0; s < steps; s++ {
		r2 := x*x + y*y
		invR3 := -mu / (r2 * math.Sqrt(r2))
		ax1, ay1 := invR3*x, invR3*y

		x2, y2 := x+vx*half, y+vy*half
		vx2, vy2 := vx+ax1*half, vy+ay1*half
		r2 = x2*x2 + y2*y2
		invR3 = -mu / (r2 * math.Sqrt(r2))
		ax2, ay2 := invR3*x2, invR3*y2

		x3, y3 := x+vx2*half, y+vy2*half
		vx3, vy3 := vx+ax2*half, vy+ay2*half
		r2 = x3*x3 + y3*y3
		invR3 = -mu / (r2 * math.Sqrt(r2))
		ax3, ay3 := invR3*x3, invR3*y3

		x4, y4 := x+vx3*dt, y+vy3*dt
		vx4, vy4 := vx+ax3*dt, vy+ay3*dt
		r2 = x4*x4 + y4*y4
		invR3 = -mu / (r2 * math.Sqrt(r2))
		ax4, ay4 := invR3*x4, invR3*y4

		x += sixth * (vx + 2.0*vx2 + 2.0*vx3 + vx4)
		y += sixth * (vy + 2.0*vy2 + 2.0*vy3 + vy4)
		vx += sixth * (ax1 + 2.0*ax2 + 2.0*ax3 + ax4)
		vy += sixth * (ay1 + 2.0*ay2 + 2.0*ay3 + ay4)
	}
	return x, y, vx, vy
}

func oscEnergy(x1, v1, x2, v2, m1, m2, k1, k2, kc float64) float64 {
	dx := x2 - x1
	return 0.5*m1*v1*v1 + 0.5*m2*v2*v2 + 0.5*k1*x1*x1 + 0.5*k2*x2*x2 + 0.5*kc*dx*dx
}

func runOsc(x1, v1, x2, v2, m1, m2, k1, k2, kc, c1, c2, dt float64, steps int) (float64, float64, float64, float64) {
	half := 0.5 * dt
	sixth := dt / 6.0
	invM1 := 1.0 / m1
	invM2 := 1.0 / m2
	for s := 0; s < steps; s++ {
		diff := x2 - x1
		a1_1 := (kc*diff - k1*x1 - c1*v1) * invM1
		a2_1 := (-k2*x2 - kc*diff - c2*v2) * invM2

		x1_2, v1_2 := x1+v1*half, v1+a1_1*half
		x2_2, v2_2 := x2+v2*half, v2+a2_1*half
		diff = x2_2 - x1_2
		a1_2 := (kc*diff - k1*x1_2 - c1*v1_2) * invM1
		a2_2 := (-k2*x2_2 - kc*diff - c2*v2_2) * invM2

		x1_3, v1_3 := x1+v1_2*half, v1+a1_2*half
		x2_3, v2_3 := x2+v2_2*half, v2+a2_2*half
		diff = x2_3 - x1_3
		a1_3 := (kc*diff - k1*x1_3 - c1*v1_3) * invM1
		a2_3 := (-k2*x2_3 - kc*diff - c2*v2_3) * invM2

		x1_4, v1_4 := x1+v1_3*dt, v1+a1_3*dt
		x2_4, v2_4 := x2+v2_3*dt, v2+a2_3*dt
		diff = x2_4 - x1_4
		a1_4 := (kc*diff - k1*x1_4 - c1*v1_4) * invM1
		a2_4 := (-k2*x2_4 - kc*diff - c2*v2_4) * invM2

		x1 += sixth * (v1 + 2.0*v1_2 + 2.0*v1_3 + v1_4)
		v1 += sixth * (a1_1 + 2.0*a1_2 + 2.0*a1_3 + a1_4)
		x2 += sixth * (v2 + 2.0*v2_2 + 2.0*v2_3 + v2_4)
		v2 += sixth * (a2_1 + 2.0*a2_2 + 2.0*a2_3 + a2_4)
	}
	return x1, v1, x2, v2
}

func lvInvariant(u, v, alpha, beta, delta, gamma float64) float64 {
	return delta*u - gamma*math.Log(u) + beta*v - alpha*math.Log(v)
}

func runLv(u, v, alpha, beta, delta, gamma, dt float64, steps int) (float64, float64) {
	half := 0.5 * dt
	sixth := dt / 6.0
	for s := 0; s < steps; s++ {
		du1 := alpha*u - beta*u*v
		dv1 := delta*u*v - gamma*v

		u2, v2 := u+half*du1, v+half*dv1
		du2 := alpha*u2 - beta*u2*v2
		dv2 := delta*u2*v2 - gamma*v2

		u3, v3 := u+half*du2, v+half*dv2
		du3 := alpha*u3 - beta*u3*v3
		dv3 := delta*u3*v3 - gamma*v3

		u4, v4 := u+dt*du3, v+dt*dv3
		du4 := alpha*u4 - beta*u4*v4
		dv4 := delta*u4*v4 - gamma*v4

		u += sixth * (du1 + 2.0*du2 + 2.0*du3 + du4)
		v += sixth * (dv1 + 2.0*dv2 + 2.0*dv3 + dv4)
	}
	return u, v
}

func main() {
	var kXSum, kYSum, kEDriftMax, kLDriftMax float64
	var oX1Sum, oX2Sum, oERatioSum float64
	var lvUSum, lvVSum, lvInvDriftMax float64
	finiteCount := 0

	const dt = 0.002
	for idx := 0; idx < 50; idx++ {
		fi := float64(idx)

		mPlanet := 2.5 + 0.1*fi
		mu := 1.0 + 0.02*fi
		vy0 := 1.15 + 0.015*fi
		kE0 := keplerEnergy(1.0, 0.0, 0.0, vy0, mPlanet, mu)
		kL0 := keplerAngMom(1.0, 0.0, 0.0, vy0, mPlanet)
		kx, ky, kvx, kvy := runKepler(1.0, 0.0, 0.0, vy0, mu, dt, 20000)
		kEf := keplerEnergy(kx, ky, kvx, kvy, mPlanet, mu)
		kLf := keplerAngMom(kx, ky, kvx, kvy, mPlanet)
		kEDrift := math.Abs((kEf - kE0) / kE0)
		kLDrift := math.Abs((kLf - kL0) / kL0)

		m1, m2 := 1.5+0.05*fi, 2.0+0.04*fi
		k1, k2, kc := 4.0+0.1*fi, 3.0+0.08*fi, 1.2
		c1, c2 := 0.03, 0.02
		v20 := 0.4 + 0.02*fi
		oE0 := oscEnergy(1.0, 0.0, -0.5, v20, m1, m2, k1, k2, kc)
		ox1, ov1, ox2, ov2 := runOsc(1.0, 0.0, -0.5, v20, m1, m2, k1, k2, kc, c1, c2, dt, 20000)
		oEf := oscEnergy(ox1, ov1, ox2, ov2, m1, m2, k1, k2, kc)
		oERatio := oEf / oE0

		alpha, beta, delta, gamma := 1.1+0.01*fi, 0.4, 0.1, 0.4+0.005*fi
		u0, v0 := 10.0+0.2*fi, 5.0
		inv0 := lvInvariant(u0, v0, alpha, beta, delta, gamma)
		lu, lv := runLv(u0, v0, alpha, beta, delta, gamma, dt, 10000)
		invf := lvInvariant(lu, lv, alpha, beta, delta, gamma)
		lvDrift := math.Abs((invf - inv0) / inv0)

		checks := [10]float64{kx, ky, kEDrift, kLDrift, ox1, ox2, oERatio, lu, lv, lvDrift}
		for _, val := range checks {
			if isFinite(val) {
				finiteCount++
			}
		}

		kXSum += finiteOr(kx, 0.0)
		kYSum += finiteOr(ky, 0.0)
		if kEDrift > kEDriftMax {
			kEDriftMax = kEDrift
		}
		if kLDrift > kLDriftMax {
			kLDriftMax = kLDrift
		}
		oX1Sum += finiteOr(ox1, 0.0)
		oX2Sum += finiteOr(ox2, 0.0)
		oERatioSum += finiteOr(oERatio, 0.0)
		lvUSum += finiteOr(lu, 0.0)
		lvVSum += finiteOr(lv, 0.0)
		if lvDrift > lvInvDriftMax {
			lvInvDriftMax = lvDrift
		}
	}

	fmt.Printf("kepler_x=%.6f kepler_y=%.6f kepler_edrift=%.6f kepler_ldrift=%.6f osc_x1=%.6f osc_x2=%.6f osc_eratio=%.6f lv_u=%.6f lv_v=%.6f lv_drift=%.6f finite=%d\n",
		kXSum, kYSum, kEDriftMax, kLDriftMax, oX1Sum, oX2Sum, oERatioSum, lvUSum, lvVSum, lvInvDriftMax, finiteCount)
}
