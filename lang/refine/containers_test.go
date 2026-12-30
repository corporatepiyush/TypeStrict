package refine

import (
	"strings"
	"testing"
)

func TestCSEUnlocksInPlace(t *testing.T) {
	code, counts := refineSource(t, `
func cut(m rt.Dict[rt.Int, rt.Int], k rt.Int) rt.Dict[rt.Int, rt.Int] {
	return m.Set(k, k)
}

func assign(m rt.Dict[rt.Int, rt.Int], a rt.Int, b rt.Int) rt.Dict[rt.Int, rt.Int] {
	ks := cut(cut(m, a), b).Keys()
	t := cut(cut(m, a), b)
	for _, k := range ks.Items {
		t = t.Remove(k)
	}
	return t.Set(a, b)
}

func run() rt.Dict[rt.Int, rt.Int] {
	return assign(rt.NewDict[rt.Int, rt.Int](rt.IntOrd), rt.Int(1), rt.Int(2))
}
`)
	if counts["cse"] == 0 {
		t.Fatalf("expected cse to hoist duplicate cut(cut(m, a), b), got counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "m.SetOwned(k, k)") || !strings.Contains(code, "t.RemoveOwned(k)") || !strings.Contains(code, "t.SetOwned(a, b)") {
		t.Fatalf("expected cse to unlock all Dict SetOwned/RemoveOwned:\n%s", code)
	}
}

func TestSinkDefsSingleBranch(t *testing.T) {
	code, counts := refineSource(t, `
type Pair struct {
	Items rt.List[rt.Int]
	B     rt.Int
}

func choose(cond bool, xs rt.List[rt.Int]) Pair {
	p := Pair{Items: xs, B: rt.Int(1)}
	_ = p
	if cond {
		return Pair{Items: rt.ListOf[rt.Int](), B: rt.Int(0)}
	} else {
		return p
	}
}
`)
	if counts["sunk-defs"] == 0 {
		t.Fatalf("expected sinkDefs to sink p into else branch, got counts=%v\n%s", counts, code)
	}
}

func TestExhaustiveSwitchDefaultLiveness(t *testing.T) {
	code, _ := refineSource(t, `
type Ev interface { isEv() }
type EvA struct { N rt.Int }
func (EvA) isEv() {}
type EvB struct { N rt.Int }
func (EvB) isEv() {}

type St struct {
	M rt.Dict[rt.Int, rt.Int]
}

func step(st__ St, evs__ rt.List[Ev], i__ rt.Int) St {
	for {
		st := st__
		evs := evs__
		i := i__
		if i >= evs.Len() {
			return st
		}
		switch e := evs.At(i).(type) {
		case EvA:
			st__, evs__, i__ = St{M: st.M.Set(e.N, e.N)}, evs, i.Add(rt.Int(1))
			continue
		case EvB:
			st__, evs__, i__ = st, evs, i.Add(rt.Int(1))
			continue
		default:
			_ = e
			rt.Unreachable()
			panic(0)
		}
	}
}

func run() St {
	return step(St{M: rt.NewDict[rt.Int, rt.Int](rt.IntOrd)}, rt.ListOf[Ev](EvA{N: rt.Int(1)}, EvB{N: rt.Int(2)}), rt.Int(0))
}
`)
	if !strings.Contains(code, ".M.SetOwned(e.N, e.N)") {
		t.Fatalf("expected exhaustive default switch in TCO loop to allow M.SetOwned:\n%s", code)
	}
}

func TestStructUpdateLeafInlining(t *testing.T) {
	code, counts := refineSource(t, `
type State struct {
	Values  rt.Dict[string, rt.Int]
	Strings rt.Dict[string, string]
	Count   rt.Int
}

func setValues(ctx__ rt.Env, st State, values rt.Dict[string, rt.Int]) State {
	return State{Values: values, Strings: st.Strings, Count: st.Count}
}

func update(ctx__ rt.Env, st State, k string, v rt.Int) State {
	return setValues(ctx__, st, st.Values.Set(k, v))
}

func run(ctx__ rt.Env) State {
	s := State{Values: rt.NewDict[string, rt.Int](rt.TextOrd), Strings: rt.NewDict[string, string](rt.TextOrd), Count: rt.Int(0)}
	return update(ctx__, s, "x", rt.Int(42))
}
`)
	if counts["inlined-leaves"] == 0 {
		t.Fatalf("expected setValues struct-update leaf to be inlined, got counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "st.Values.SetOwned(k, v)") {
		t.Fatalf("expected inlined setValues to expose field-level ownership for SetOwned:\n%s", code)
	}
}

func TestRotateLeftPrefixAndFirstCopyDict(t *testing.T) {
	code, counts := refineSource(t, `
func rot(p__ rt.List[rt.Int], k rt.Int) rt.List[rt.Int] {
	return p__.Take(k).Drop(rt.Int(1)).Concat(rt.ListOf[rt.Int](p__.At(rt.Int(0)))).Concat(p__.Drop(k))
}

var globalBase = rt.NewDict[string, rt.Int](rt.TextOrd)

func bind(m__ rt.Dict[string, rt.Int], ks rt.List[string], i__ rt.Int) rt.Dict[string, rt.Int] {
	for {
		m := m__
		if i__ >= ks.Len() {
			return m
		}
		m__, i__ = m.Set(ks.At(i__), i__), i__.Add(rt.Int(1))
		continue
	}
}

func run() (rt.List[rt.Int], rt.Dict[string, rt.Int], rt.Dict[string, rt.Int], rt.Dict[string, rt.Int]) {
	xs := rt.ListOf[rt.Int](rt.Int(1), rt.Int(2), rt.Int(3))
	base := rt.NewDict[string, rt.Int](rt.TextOrd)
	// Passing bind as a function value prevents boundary-cloning in inPlace, exercising firstCopy O(1) Dict.Clone().
	fn := bind
	a := fn(base, rt.ListOf[string]("a", "b"), rt.Int(0))
	g := bind(globalBase, rt.ListOf[string]("x"), rt.Int(0))
	b := base.Set("c", rt.Int(9))
	return rot(xs, rt.Int(2)), a, g, b
}
`)
	if counts["prefix-rotated"] == 0 || !strings.Contains(code, "RotateLeftPrefixOwned(k)") {
		t.Fatalf("expected RotateLeftPrefixOwned in rot:\n%s", code)
	}
	if !strings.Contains(code, "cur__m__ := m__.Clone()") || !strings.Contains(code, "cur__m__.SetOwned(") {
		t.Fatalf("expected firstCopy O(1) Dict.Clone() in bind:\n%s", code)
	}
}

func TestLinearContainersDictUnionSafe(t *testing.T) {
	code, counts := refineSource(t, `
type Box interface { isBox() }
type BoxList struct { Data rt.List[rt.Int] }
func (BoxList) isBox() {}
type BoxEmpty struct{}
func (BoxEmpty) isBox() {}

func push(xs rt.List[rt.Int], v rt.Int) Box {
	return BoxList{Data: xs.InsertAt(rt.Int(0), v)}
}

func put(d rt.Dict[rt.Int, Box], k rt.Int, v rt.Int) rt.Dict[rt.Int, Box] {
	block := d.Get(k).OrElse(BoxEmpty{})
	return d.Set(k, func() Box {
		switch b := block.(type) {
		case BoxList:
			return push(b.Data, v)
		default:
			return BoxList{Data: rt.ListOf[rt.Int](v)}
		}
	}())
}

func run() rt.Int {
	d := rt.NewDict[rt.Int, Box](rt.IntOrd)
	d = put(d, rt.Int(1), rt.Int(10))
	d = put(d, rt.Int(1), rt.Int(20))
	return d.Size()
}
`)
	if counts["linear-containers"] == 0 || !strings.Contains(code, "xs.InsertAtOwned(rt.Int(0), v)") {
		t.Fatalf("expected linearContainers to promote xs.InsertAtOwned:\n%s", code)
	}
}

func TestLinearContainersDictUnionSnapshotRejected(t *testing.T) {
	code, counts := refineSource(t, `
type Box interface { isBox() }
type BoxList struct { Data rt.List[rt.Int] }
func (BoxList) isBox() {}

func push(xs rt.List[rt.Int], v rt.Int) Box {
	return BoxList{Data: xs.Set(rt.Int(0), v)}
}

func put(d rt.Dict[rt.Int, Box], k rt.Int, v rt.Int) rt.Dict[rt.Int, Box] {
	return d.Set(k, func() Box {
		if g := d.Get(k); g.Some {
			switch b := g.Value.(type) {
			case BoxList:
				return push(b.Data, v)
			}
		}
		return BoxList{Data: rt.ListOf[rt.Int](v)}
	}())
}

func run() (rt.Dict[rt.Int, Box], rt.Dict[rt.Int, Box]) {
	d1 := put(rt.NewDict[rt.Int, Box](rt.IntOrd), rt.Int(1), rt.Int(10))
	// Snapshot d1 is kept alive while d2 mutates key 1!
	d2 := put(d1, rt.Int(1), rt.Int(20))
	return d1, d2
}
`)
	if counts["linear-containers"] != 0 || strings.Contains(code, "xs.SetOwned(") {
		t.Fatalf("snapshotted Dict MUST NOT mutate inner List in place:\n%s", code)
	}
}

func TestLinearContainersTreeSafeAndSnapshotRejected(t *testing.T) {
	safeCode, safeCounts := refineSource(t, `
type Node struct {
	Kids rt.List[Node]
	Val  rt.Int
}

func replace(ctx__ rt.Env, xs rt.List[Node], i rt.Int, n Node) rt.List[Node] {
	return xs.Set(i, n)
}

func set(ctx__ rt.Env, n Node, depth rt.Int, i rt.Int, v rt.Int) Node {
	if depth <= rt.Int(0) {
		return Node{Kids: n.Kids, Val: v}
	} else {
		if n.Kids.Len() == rt.Int(0) {
			return Node{Kids: rt.ListOf[Node](Node{Kids: rt.ListOf[Node](), Val: v}), Val: n.Val}
		} else {
			ch := n.Kids.At(i)
			return Node{Kids: replace(ctx__, n.Kids, i, set(ctx__, ch, depth.Sub(rt.Int(1)), i, v)), Val: n.Val}
		}
	}
}

func run(ctx__ rt.Env) rt.Int {
	empty := Node{Kids: rt.ListOf[Node](), Val: rt.Int(0)}
	t := set(ctx__, empty, rt.Int(1), rt.Int(0), rt.Int(1))
	t = set(ctx__, t, rt.Int(1), rt.Int(0), rt.Int(2))
	return t.Val
}
`)
	if safeCounts["linear-containers"] == 0 || !strings.Contains(safeCode, "xs.SetOwned(i, n)") {
		t.Fatalf("expected linear tree to promote xs.SetOwned:\n%s", safeCode)
	}

	// Snapshot test: caller retains `old` while updating `t2`!
	unsafeCode, unsafeCounts := refineSource(t, `
type Node struct {
	Kids rt.List[Node]
	Val  rt.Int
}

func replace(ctx__ rt.Env, xs rt.List[Node], i rt.Int, n Node) rt.List[Node] {
	return xs.Set(i, n)
}

func set(ctx__ rt.Env, n Node, depth rt.Int, i rt.Int, v rt.Int) Node {
	if depth <= rt.Int(0) {
		return Node{Kids: n.Kids, Val: v}
	} else {
		if n.Kids.Len() == rt.Int(0) {
			return Node{Kids: rt.ListOf[Node](Node{Kids: rt.ListOf[Node](), Val: v}), Val: n.Val}
		} else {
			ch := n.Kids.At(i)
			return Node{Kids: replace(ctx__, n.Kids, i, set(ctx__, ch, depth.Sub(rt.Int(1)), i, v)), Val: n.Val}
		}
	}
}

func run(ctx__ rt.Env) (Node, Node) {
	empty := Node{Kids: rt.ListOf[Node](), Val: rt.Int(0)}
	old := set(ctx__, empty, rt.Int(1), rt.Int(0), rt.Int(1))
	// Snapshot old is retained alongside updated t2!
	t2 := set(ctx__, old, rt.Int(1), rt.Int(0), rt.Int(2))
	return old, t2
}
`)
	if unsafeCounts["linear-containers"] != 0 || strings.Contains(unsafeCode, "xs.SetOwned(") {
		t.Fatalf("snapshotted recursive tree MUST NOT promote xs.SetOwned:\n%s", unsafeCode)
	}
}
