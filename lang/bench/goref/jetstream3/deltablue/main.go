package main

import (
	"fmt"
	"strconv"
)

const (
	strengthRequired        int8 = 0
	strengthStrongPreferred int8 = 1
	strengthPreferred       int8 = 2
	strengthStrongDefault   int8 = 3
	strengthNormal          int8 = 4
	strengthWeakDefault     int8 = 5
	strengthWeakest         int8 = 6
)

const (
	dirNone     int8 = 0
	dirForward  int8 = 1
	dirBackward int8 = -1
)

const (
	ckStay uint8 = iota
	ckEdit
	ckEquality
	ckScale
)

const noID int32 = -1

func stronger(s1, s2 int8) bool { return s1 < s2 }
func weaker(s1, s2 int8) bool   { return s1 > s2 }

func weakestOf(s1, s2 int8) int8 {
	if s1 > s2 {
		return s1
	}
	return s2
}

// Matches Octane / JetStream 3.0 Strength.prototype.nextWeaker verbatim.
func nextWeaker(s int8) int8 {
	switch s {
	case 0:
		return strengthWeakest
	case 1:
		return strengthWeakDefault
	case 2:
		return strengthNormal
	case 3:
		return strengthStrongDefault
	case 4:
		return strengthPreferred
	case 5:
		return strengthRequired
	default:
		return strengthRequired
	}
}

// conList stores up to 4 constraint IDs inline to avoid heap allocations for
// typical variables, spilling cleanly to a slice for high-fanout variables
// like scale and offset in projectionTest.
type conList struct {
	inline [4]int32
	n      int32
	heap   []int32
}

func (l *conList) add(cid int32) {
	if l.heap != nil {
		l.heap = append(l.heap, cid)
		return
	}
	if l.n < 4 {
		l.inline[l.n] = cid
		l.n++
		return
	}
	s := make([]int32, 5, 16)
	copy(s, l.inline[:])
	s[4] = cid
	l.heap = s
}

func (l *conList) remove(cid int32) {
	if l.heap != nil {
		w := 0
		for _, v := range l.heap {
			if v != cid {
				l.heap[w] = v
				w++
			}
		}
		l.heap = l.heap[:w]
		return
	}
	w := int32(0)
	for i := int32(0); i < l.n; i++ {
		if l.inline[i] != cid {
			l.inline[w] = l.inline[i]
			w++
		}
	}
	l.n = w
}

func (l *conList) slice() []int32 {
	if l.heap != nil {
		return l.heap
	}
	return l.inline[:l.n]
}

type variable struct {
	name         string
	value        int
	determinedBy int32
	mark         int32
	walkStrength int8
	stay         bool
	constraints  conList
}

type constraint struct {
	v1        int32
	v2        int32
	scale     int32
	offset    int32
	strength  int8
	direction int8
	kind      uint8
	satisfied bool
}

type planner struct {
	vars        []variable
	cons        []constraint
	unsatStack  []int32
	currentMark int32
	errors      int
}

func (p *planner) reset(varCap, conCap int) {
	if cap(p.vars) < varCap {
		p.vars = make([]variable, 0, varCap)
	} else {
		p.vars = p.vars[:0]
	}
	if cap(p.cons) < conCap {
		p.cons = make([]constraint, 0, conCap)
	} else {
		p.cons = p.cons[:0]
	}
	p.unsatStack = p.unsatStack[:0]
	p.currentMark = 0
	p.errors = 0
}

func (p *planner) newVar(name string, initialValue int) int32 {
	id := int32(len(p.vars))
	p.vars = append(p.vars, variable{
		name:         name,
		value:        initialValue,
		determinedBy: noID,
		mark:         0,
		walkStrength: strengthWeakest,
		stay:         true,
	})
	return id
}

func (p *planner) varRemoveConstraint(vid, cid int32) {
	v := &p.vars[vid]
	v.constraints.remove(cid)
	if v.determinedBy == cid {
		v.determinedBy = noID
	}
}

func (c *constraint) isSatisfied() bool {
	if c.kind <= ckEdit {
		return c.satisfied
	}
	return c.direction != dirNone
}

func (c *constraint) isInput() bool {
	return c.kind == ckEdit
}

func (c *constraint) output() int32 {
	if c.kind <= ckEdit {
		return c.v1
	}
	if c.direction == dirForward {
		return c.v2
	}
	return c.v1
}

func (c *constraint) input() int32 {
	if c.kind <= ckEdit {
		return c.v1
	}
	if c.direction == dirForward {
		return c.v1
	}
	return c.v2
}

func (c *constraint) markUnsatisfied() {
	c.satisfied = false
	c.direction = dirNone
}

func (p *planner) addToGraph(cid int32) {
	c := &p.cons[cid]
	switch c.kind {
	case ckStay, ckEdit:
		p.vars[c.v1].constraints.add(cid)
		c.satisfied = false
	case ckEquality:
		p.vars[c.v1].constraints.add(cid)
		p.vars[c.v2].constraints.add(cid)
		c.direction = dirNone
	case ckScale:
		p.vars[c.v1].constraints.add(cid)
		p.vars[c.v2].constraints.add(cid)
		p.vars[c.scale].constraints.add(cid)
		p.vars[c.offset].constraints.add(cid)
		c.direction = dirNone
	}
}

func (p *planner) removeFromGraph(cid int32) {
	c := &p.cons[cid]
	switch c.kind {
	case ckStay, ckEdit:
		if c.v1 != noID {
			p.varRemoveConstraint(c.v1, cid)
		}
		c.satisfied = false
	case ckEquality:
		if c.v1 != noID {
			p.varRemoveConstraint(c.v1, cid)
		}
		if c.v2 != noID {
			p.varRemoveConstraint(c.v2, cid)
		}
		c.direction = dirNone
	case ckScale:
		if c.v1 != noID {
			p.varRemoveConstraint(c.v1, cid)
		}
		if c.v2 != noID {
			p.varRemoveConstraint(c.v2, cid)
		}
		if c.scale != noID {
			p.varRemoveConstraint(c.scale, cid)
		}
		if c.offset != noID {
			p.varRemoveConstraint(c.offset, cid)
		}
		c.direction = dirNone
	}
}

func (p *planner) chooseMethod(cid, mark int32) {
	c := &p.cons[cid]
	if c.kind <= ckEdit {
		out := &p.vars[c.v1]
		c.satisfied = out.mark != mark && stronger(c.strength, out.walkStrength)
		return
	}
	v1 := &p.vars[c.v1]
	v2 := &p.vars[c.v2]
	if v1.mark == mark {
		if v2.mark != mark && stronger(c.strength, v2.walkStrength) {
			c.direction = dirForward
		} else {
			c.direction = dirNone
		}
		return
	}
	if v2.mark == mark {
		if v1.mark != mark && stronger(c.strength, v1.walkStrength) {
			c.direction = dirBackward
		} else {
			c.direction = dirNone
		}
		return
	}
	if weaker(v1.walkStrength, v2.walkStrength) {
		if stronger(c.strength, v1.walkStrength) {
			c.direction = dirBackward
		} else {
			c.direction = dirNone
		}
	} else {
		if stronger(c.strength, v2.walkStrength) {
			c.direction = dirForward
		} else {
			c.direction = dirBackward
		}
	}
}

func (p *planner) markInputs(cid, mark int32) {
	c := &p.cons[cid]
	switch c.kind {
	case ckEquality:
		p.vars[c.input()].mark = mark
	case ckScale:
		p.vars[c.input()].mark = mark
		p.vars[c.scale].mark = mark
		p.vars[c.offset].mark = mark
	}
}

func (p *planner) executeConstraint(cid int32) {
	c := &p.cons[cid]
	switch c.kind {
	case ckEquality:
		if c.direction == dirForward {
			p.vars[c.v2].value = p.vars[c.v1].value
		} else {
			p.vars[c.v1].value = p.vars[c.v2].value
		}
	case ckScale:
		sv := p.vars[c.scale].value
		ov := p.vars[c.offset].value
		if c.direction == dirForward {
			p.vars[c.v2].value = p.vars[c.v1].value*sv + ov
		} else if sv != 0 {
			p.vars[c.v1].value = (p.vars[c.v2].value - ov) / sv
		} else {
			p.errors++
		}
	}
}

func (p *planner) recalculate(cid int32) {
	c := &p.cons[cid]
	switch c.kind {
	case ckStay:
		out := &p.vars[c.v1]
		out.walkStrength = c.strength
		out.stay = true
	case ckEdit:
		out := &p.vars[c.v1]
		out.walkStrength = c.strength
		out.stay = false
	case ckEquality:
		in := &p.vars[c.input()]
		out := &p.vars[c.output()]
		out.walkStrength = weakestOf(c.strength, in.walkStrength)
		out.stay = in.stay
		if out.stay {
			out.value = in.value
		}
	case ckScale:
		in := &p.vars[c.input()]
		out := &p.vars[c.output()]
		out.walkStrength = weakestOf(c.strength, in.walkStrength)
		out.stay = in.stay && p.vars[c.scale].stay && p.vars[c.offset].stay
		if out.stay {
			p.executeConstraint(cid)
		}
	}
}

func (p *planner) inputsKnown(cid, mark int32) bool {
	c := &p.cons[cid]
	if c.kind <= ckEdit {
		return true
	}
	in := &p.vars[c.input()]
	return in.mark == mark || in.stay || in.determinedBy == noID
}

func (p *planner) addConstraintsConsumingTo(vid int32, coll []int32) []int32 {
	v := &p.vars[vid]
	det := v.determinedBy
	for _, cid := range v.constraints.slice() {
		if cid != det && p.cons[cid].isSatisfied() {
			coll = append(coll, cid)
		}
	}
	return coll
}

func (p *planner) newMark() int32 {
	p.currentMark++
	return p.currentMark
}

func (p *planner) addPropagate(cid, mark int32) bool {
	var todoBuf [16]int32
	todo := append(todoBuf[:0], cid)
	for len(todo) > 0 {
		d := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		outID := p.cons[d].output()
		if p.vars[outID].mark == mark {
			p.incrementalRemove(cid)
			return false
		}
		p.recalculate(d)
		todo = p.addConstraintsConsumingTo(outID, todo)
	}
	return true
}

func (p *planner) removePropagateFrom(outID int32) int {
	out := &p.vars[outID]
	out.determinedBy = noID
	out.walkStrength = strengthWeakest
	out.stay = true

	base := len(p.unsatStack)
	var todoBuf [16]int32
	todo := append(todoBuf[:0], outID)

	for len(todo) > 0 {
		vid := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		v := &p.vars[vid]
		cs := v.constraints.slice()
		for _, c := range cs {
			if !p.cons[c].isSatisfied() {
				p.unsatStack = append(p.unsatStack, c)
			}
		}
		det := v.determinedBy
		for _, next := range cs {
			if next != det && p.cons[next].isSatisfied() {
				p.recalculate(next)
				todo = append(todo, p.cons[next].output())
			}
		}
	}
	return base
}

func (p *planner) satisfy(cid, mark int32) int32 {
	p.chooseMethod(cid, mark)
	c := &p.cons[cid]
	if !c.isSatisfied() {
		if c.strength == strengthRequired {
			p.errors++
		}
		return noID
	}
	p.markInputs(cid, mark)
	outID := c.output()
	out := &p.vars[outID]
	overridden := out.determinedBy
	if overridden != noID {
		p.cons[overridden].markUnsatisfied()
	}
	out.determinedBy = cid
	if !p.addPropagate(cid, mark) {
		p.errors++
	}
	p.vars[outID].mark = mark
	return overridden
}

func (p *planner) incrementalAdd(cid int32) {
	mark := p.newMark()
	overridden := p.satisfy(cid, mark)
	for overridden != noID {
		overridden = p.satisfy(overridden, mark)
	}
}

func (p *planner) incrementalRemove(cid int32) {
	outID := p.cons[cid].output()
	p.cons[cid].markUnsatisfied()
	p.removeFromGraph(cid)
	base := p.removePropagateFrom(outID)
	end := len(p.unsatStack)
	strength := strengthRequired
	for {
		for i := base; i < end; i++ {
			u := p.unsatStack[i]
			if p.cons[u].strength == strength {
				p.incrementalAdd(u)
			}
		}
		strength = nextWeaker(strength)
		if strength == strengthWeakest {
			break
		}
	}
	p.unsatStack = p.unsatStack[:base]
}

func (p *planner) addConstraint(c constraint) int32 {
	cid := int32(len(p.cons))
	p.cons = append(p.cons, c)
	p.addToGraph(cid)
	p.incrementalAdd(cid)
	return cid
}

func (p *planner) destroyConstraint(cid int32) {
	if p.cons[cid].isSatisfied() {
		p.incrementalRemove(cid)
	} else {
		p.removeFromGraph(cid)
	}
}

func (p *planner) makePlan(sources []int32, planBuf []int32) []int32 {
	mark := p.newMark()
	plan := planBuf[:0]
	todo := sources
	for len(todo) > 0 {
		cid := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		outID := p.cons[cid].output()
		if p.vars[outID].mark != mark && p.inputsKnown(cid, mark) {
			plan = append(plan, cid)
			p.vars[outID].mark = mark
			todo = p.addConstraintsConsumingTo(outID, todo)
		}
	}
	return plan
}

func (p *planner) extractPlanFromConstraint(editID int32, planBuf []int32) []int32 {
	var srcBuf [16]int32
	sources := srcBuf[:0]
	c := &p.cons[editID]
	if c.isInput() && c.isSatisfied() {
		sources = append(sources, editID)
	}
	return p.makePlan(sources, planBuf)
}

func (p *planner) executePlan(plan []int32) {
	for _, cid := range plan {
		p.executeConstraint(cid)
	}
}

func chainTest(p *planner, n int, planBuf []int32) (checksum, marks, planLen, errors int) {
	p.reset(n+1, n+4)
	prev := noID
	first := noID
	last := noID
	for i := 0; i <= n; i++ {
		v := p.newVar("v"+strconv.Itoa(i), 0)
		if prev != noID {
			p.addConstraint(constraint{
				v1:        prev,
				v2:        v,
				strength:  strengthRequired,
				direction: dirNone,
				kind:      ckEquality,
			})
		}
		if i == 0 {
			first = v
		}
		if i == n {
			last = v
		}
		prev = v
	}
	p.addConstraint(constraint{
		v1:       last,
		strength: strengthStrongDefault,
		kind:     ckStay,
	})
	edit := p.addConstraint(constraint{
		v1:       first,
		strength: strengthPreferred,
		kind:     ckEdit,
	})
	plan := p.extractPlanFromConstraint(edit, planBuf)
	for i := 0; i < 100; i++ {
		p.vars[first].value = i
		p.executePlan(plan)
		got := p.vars[last].value
		if got != i {
			p.errors++
		}
		checksum += got
	}
	return checksum, int(p.currentMark), len(plan), p.errors
}

func change(p *planner, vid int32, newValue int, planBuf []int32) int {
	edit := p.addConstraint(constraint{
		v1:       vid,
		strength: strengthPreferred,
		kind:     ckEdit,
	})
	plan := p.extractPlanFromConstraint(edit, planBuf)
	for i := 0; i < 10; i++ {
		p.vars[vid].value = newValue
		p.executePlan(plan)
	}
	p.destroyConstraint(edit)
	return len(plan)
}

func projectionTest(p *planner, n int, destsBuf []int32, planBuf []int32) (checksum, marks, planLens, errors int) {
	p.reset(2*n+2, 2*n+8)
	scale := p.newVar("scale", 10)
	offset := p.newVar("offset", 1000)
	src := noID
	dst := noID
	dests := destsBuf[:0]
	for i := 0; i < n; i++ {
		src = p.newVar("src"+strconv.Itoa(i), i)
		dst = p.newVar("dst"+strconv.Itoa(i), i)
		dests = append(dests, dst)
		p.addConstraint(constraint{
			v1:       src,
			strength: strengthNormal,
			kind:     ckStay,
		})
		p.addConstraint(constraint{
			v1:        src,
			v2:        dst,
			scale:     scale,
			offset:    offset,
			strength:  strengthRequired,
			direction: dirNone,
			kind:      ckScale,
		})
	}
	planLens += change(p, src, 17, planBuf)
	v1 := p.vars[dst].value
	if v1 != 1170 {
		p.errors++
	}
	planLens += change(p, dst, 1050, planBuf)
	v2 := p.vars[src].value
	if v2 != 5 {
		p.errors++
	}
	planLens += change(p, scale, 5, planBuf)
	sum3 := 0
	for i := 0; i < n-1; i++ {
		val := p.vars[dests[i]].value
		if val != i*5+1000 {
			p.errors++
		}
		sum3 += val
	}
	planLens += change(p, offset, 2000, planBuf)
	sum4 := 0
	for i := 0; i < n-1; i++ {
		val := p.vars[dests[i]].value
		if val != i*5+2000 {
			p.errors++
		}
		sum4 += val
	}
	checksum = v1 + v2 + sum3 + sum4 + p.vars[dst].value
	return checksum, int(p.currentMark), planLens, p.errors
}

func main() {
	var p planner
	destsBuf := make([]int32, 0, 128)
	planBuf := make([]int32, 0, 128)

	chainSum := 0
	projSum := 0
	markSum := 0
	planSum := 0
	errSum := 0
	for i := 0; i < 20; i++ {
		cCheck, cMarks, cPlan, cErrs := chainTest(&p, 100, planBuf)
		pCheck, pMarks, pPlan, pErrs := projectionTest(&p, 100, destsBuf, planBuf)
		chainSum += cCheck
		projSum += pCheck
		markSum += cMarks + pMarks
		planSum += cPlan + pPlan
		errSum += cErrs + pErrs
	}
	fmt.Printf("%d %d %d %d %d\n", chainSum, projSum, markSum, planSum, errSum)
}
