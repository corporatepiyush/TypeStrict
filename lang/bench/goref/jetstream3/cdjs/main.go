package main

import (
	"fmt"
	"math"
	"strconv"
)

const (
	minX            = 0.0
	minY            = 0.0
	maxX            = 1000.0
	maxY            = 1000.0
	minZ            = 0.0
	maxZ            = 10.0
	proximityRadius = 1.0
	goodVoxelSize   = proximityRadius * 2.0
)

type vec2 struct {
	x, y float64
}

type vec3 struct {
	x, y, z float64
}

type aircraft struct {
	callsign string
	position vec3
}

type motion struct {
	callsign string
	posOne   vec3
	posTwo   vec3
}

type collision struct {
	aircraftA string
	aircraftB string
	position  vec3
}

type aircraftState struct {
	pos   vec3
	frame int
}

type voxelBucket struct {
	motions    []int32
	lastMotion int
}

func v3Plus(a, b vec3) vec3 {
	return vec3{a.x + b.x, a.y + b.y, a.z + b.z}
}

func v3Minus(a, b vec3) vec3 {
	return vec3{a.x - b.x, a.y - b.y, a.z - b.z}
}

func v3Dot(a, b vec3) float64 {
	return a.x*b.x + a.y*b.y + a.z*b.z
}

func v3SqMag(a vec3) float64 {
	return a.x*a.x + a.y*a.y + a.z*a.z
}

func v3Times(a vec3, k float64) vec3 {
	return vec3{a.x * k, a.y * k, a.z * k}
}

func findIntersection(m1, m2 *motion) (vec3, bool) {
	init1 := m1.posOne
	init2 := m2.posOne
	vec1 := v3Minus(m1.posTwo, init1)
	vec2 := v3Minus(m2.posTwo, init2)
	a := v3SqMag(v3Minus(vec2, vec1))
	if a != 0.0 {
		b := 2.0 * v3Dot(v3Minus(init1, init2), v3Minus(vec1, vec2))
		c := -proximityRadius*proximityRadius + v3SqMag(v3Minus(init2, init1))
		discr := b*b - 4.0*a*c
		if discr < 0.0 {
			return vec3{}, false
		}
		root := math.Sqrt(discr)
		v1 := (-b - root) / (2.0 * a)
		v2t := (-b + root) / (2.0 * a)
		if v1 <= v2t && ((v1 <= 1.0 && 1.0 <= v2t) || (v1 <= 0.0 && 0.0 <= v2t) || (0.0 <= v1 && v2t <= 1.0)) {
			t := v1
			if t <= 0.0 {
				t = 0.0
			}
			res1 := v3Plus(init1, v3Times(vec1, t))
			res2 := v3Plus(init2, v3Times(vec2, t))
			res := v3Times(v3Plus(res1, res2), 0.5)
			if res.x >= minX && res.x <= maxX &&
				res.y >= minY && res.y <= maxY &&
				res.z >= minZ && res.z <= maxZ {
				return res, true
			}
		}
		return vec3{}, false
	}
	dist := math.Sqrt(v3SqMag(v3Minus(init2, init1)))
	if dist <= proximityRadius {
		return v3Times(v3Plus(init1, init2), 0.5), true
	}
	return vec3{}, false
}

func voxelHash(position vec3) vec2 {
	xDiv := int(position.x / goodVoxelSize)
	yDiv := int(position.y / goodVoxelSize)
	rx := goodVoxelSize * float64(xDiv)
	ry := goodVoxelSize * float64(yDiv)
	if position.x < 0.0 {
		rx -= goodVoxelSize
	}
	if position.y < 0.0 {
		ry -= goodVoxelSize
	}
	return vec2{rx, ry}
}

func isInVoxel(voxel vec2, m *motion) bool {
	if voxel.x > maxX || voxel.x < minX || voxel.y > maxY || voxel.y < minY {
		return false
	}
	init := m.posOne
	fin := m.posTwo
	const vs = goodVoxelSize
	const r = proximityRadius / 2.0
	vx, x0, xv := voxel.x, init.x, fin.x-init.x
	vy, y0, yv := voxel.y, init.y, fin.y-init.y

	var lowX, highX float64
	if xv == 0.0 {
		if !(vx <= x0+r && x0-r <= vx+vs) {
			return false
		}
	} else {
		lowX = (vx - r - x0) / xv
		highX = (vx + vs + r - x0) / xv
		if xv < 0.0 {
			lowX, highX = highX, lowX
		}
		if !((lowX <= 1.0 && 1.0 <= highX) || (lowX <= 0.0 && 0.0 <= highX) || (0.0 <= lowX && highX <= 1.0)) {
			return false
		}
	}

	var lowY, highY float64
	if yv == 0.0 {
		if !(vy <= y0+r && y0-r <= vy+vs) {
			return false
		}
	} else {
		lowY = (vy - r - y0) / yv
		highY = (vy + vs + r - y0) / yv
		if yv < 0.0 {
			lowY, highY = highY, lowY
		}
		if !((lowY <= 1.0 && 1.0 <= highY) || (lowY <= 0.0 && 0.0 <= highY) || (0.0 <= lowY && highY <= 1.0)) {
			return false
		}
	}

	return xv == 0.0 || yv == 0.0 ||
		(lowY <= highX && highX <= highY) ||
		(lowY <= lowX && lowX <= highY) ||
		(lowX <= lowY && highY <= highX)
}

type collisionDetector struct {
	state      map[string]aircraftState
	frameGen   int
	motions    []motion
	voxelMap   map[uint64]int
	buckets    []voxelBucket
	collisions []collision
}

func newCollisionDetector(numAircraft int) *collisionDetector {
	return &collisionDetector{
		state:      make(map[string]aircraftState, numAircraft),
		motions:    make([]motion, 0, numAircraft),
		voxelMap:   make(map[uint64]int, numAircraft*2),
		buckets:    make([]voxelBucket, 0, numAircraft*2),
		collisions: make([]collision, 0, 256),
	}
}

func (d *collisionDetector) reset() {
	clear(d.state)
}

func voxelKey(v vec2) uint64 {
	return uint64(uint32(int32(v.x)))<<32 | uint64(uint32(int32(v.y)))
}

func (d *collisionDetector) floodVoxel(m *motion, motionID int, nextVoxel vec2) {
	if !isInVoxel(nextVoxel, m) {
		return
	}
	key := voxelKey(nextVoxel)
	idx, ok := d.voxelMap[key]
	if !ok {
		idx = len(d.buckets)
		d.voxelMap[key] = idx
		if idx < cap(d.buckets) {
			d.buckets = d.buckets[:idx+1]
			d.buckets[idx].motions = d.buckets[idx].motions[:0]
			d.buckets[idx].lastMotion = -1
		} else {
			d.buckets = append(d.buckets, voxelBucket{
				motions:    make([]int32, 0, 4),
				lastMotion: -1,
			})
		}
	}
	b := &d.buckets[idx]
	if b.lastMotion == motionID {
		return
	}
	b.lastMotion = motionID
	b.motions = append(b.motions, int32(motionID))

	const h = goodVoxelSize
	d.floodVoxel(m, motionID, vec2{nextVoxel.x - h, nextVoxel.y})
	d.floodVoxel(m, motionID, vec2{nextVoxel.x + h, nextVoxel.y})
	d.floodVoxel(m, motionID, vec2{nextVoxel.x, nextVoxel.y - h})
	d.floodVoxel(m, motionID, vec2{nextVoxel.x, nextVoxel.y + h})
	d.floodVoxel(m, motionID, vec2{nextVoxel.x - h, nextVoxel.y - h})
	d.floodVoxel(m, motionID, vec2{nextVoxel.x - h, nextVoxel.y + h})
	d.floodVoxel(m, motionID, vec2{nextVoxel.x + h, nextVoxel.y - h})
	d.floodVoxel(m, motionID, vec2{nextVoxel.x + h, nextVoxel.y + h})
}

func (d *collisionDetector) handleNewFrame(frame []aircraft) []collision {
	d.frameGen++
	gen := d.frameGen
	d.motions = d.motions[:0]

	for i := range frame {
		ac := &frame[i]
		st, exists := d.state[ac.callsign]
		oldPos := ac.position
		if exists {
			oldPos = st.pos
		}
		d.state[ac.callsign] = aircraftState{pos: ac.position, frame: gen}
		d.motions = append(d.motions, motion{
			callsign: ac.callsign,
			posOne:   oldPos,
			posTwo:   ac.position,
		})
	}

	for cs, st := range d.state {
		if st.frame != gen {
			delete(d.state, cs)
		}
	}

	clear(d.voxelMap)
	d.buckets = d.buckets[:0]
	for i := range d.motions {
		m := &d.motions[i]
		d.floodVoxel(m, i, voxelHash(m.posOne))
	}

	d.collisions = d.collisions[:0]
	for b := range d.buckets {
		reduced := d.buckets[b].motions
		n := len(reduced)
		if n <= 1 {
			continue
		}
		for i := 0; i < n; i++ {
			m1 := &d.motions[reduced[i]]
			for j := i + 1; j < n; j++ {
				m2 := &d.motions[reduced[j]]
				if pos, ok := findIntersection(m1, m2); ok {
					d.collisions = append(d.collisions, collision{
						aircraftA: m1.callsign,
						aircraftB: m2.callsign,
						position:  pos,
					})
				}
			}
		}
	}
	return d.collisions
}

func simulateFrame(callsigns []string, time float64, frame []aircraft) []aircraft {
	cosT := math.Cos(time)
	sinT := math.Sin(time)
	frame = frame[:0]
	for i := 0; i < len(callsigns); i += 2 {
		baseY := float64(i) * 3.0
		frame = append(frame,
			aircraft{callsign: callsigns[i], position: vec3{time, cosT*2.0 + baseY, 10.0}},
			aircraft{callsign: callsigns[i+1], position: vec3{time, sinT*2.0 + baseY, 10.0}},
		)
	}
	return frame
}

func main() {
	const numAircraft = 1000
	const numFrames = 18
	const reps = 4

	callsigns := make([]string, numAircraft)
	for i := 0; i < numAircraft; i++ {
		callsigns[i] = "foo" + strconv.Itoa(i)
	}

	detector := newCollisionDetector(numAircraft)
	frame := make([]aircraft, 0, numAircraft)

	count := 0
	sumX, sumY, sumZ := 0.0, 0.0, 0.0
	for rep := 0; rep < reps; rep++ {
		detector.reset()
		for frameIdx := 0; frameIdx < numFrames; frameIdx++ {
			frame = simulateFrame(callsigns, float64(frameIdx)/10.0, frame)
			cols := detector.handleNewFrame(frame)
			for k := range cols {
				count++
				sumX += cols[k].position.x
				sumY += cols[k].position.y
				sumZ += cols[k].position.z
			}
		}
	}
	fmt.Printf("%d %.6f %.6f %.6f\n", count, sumX, sumY, sumZ)
}
