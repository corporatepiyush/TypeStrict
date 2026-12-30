package refine

import (
	"strings"
	"testing"
)

func TestAppendOwnedAndShared(t *testing.T) {
	code, counts := refineSource(t, `
func buildOwned(n rt.Int) rt.List[rt.Int] {
	out := rt.ListOf[rt.Int]()
	for i := rt.Int(0); i < n; i++ {
		out = out.Append(i).Append(i)
	}
	return out
}

func keepShared() (rt.List[rt.Int], rt.List[rt.Int]) {
	a := rt.ListOf[rt.Int](rt.Int(1), rt.Int(2))
	b := a.Append(rt.Int(3))
	return a, b
}
`)
	if counts["in-place"] < 2 {
		t.Fatalf("expected AppendOwned rewrites on owned list, got counts=%v\n%s", counts, code)
	}
	if !strings.Contains(code, "out.AppendOwned(i).AppendOwned(i)") {
		t.Fatalf("expected chained AppendOwned in buildOwned:\n%s", code)
	}
	if !strings.Contains(code, "b := a.Append(rt.Int(3))") {
		t.Fatalf("shared list a MUST stay persistent Append:\n%s", code)
	}
}

func TestLentWrapperPropagationAndBadWrapperRejected(t *testing.T) {
	code, _ := refineSource(t, `
type World struct {
	Vars rt.List[rt.Int]
	Cons rt.List[rt.Int]
}

func updateCon(w World, cid rt.Int, f func(rt.Int) rt.Int) World {
	return World{Vars: w.Vars, Cons: w.Cons.Update(cid, f)}
}

func chooseMethod(w World, cid rt.Int) World {
	return updateCon(w, cid, func(c rt.Int) rt.Int {
		return c.Add(w.Vars.At(rt.Int(0)))
	})
}

func badWrapper(w World, f func() rt.Int) World {
	w2 := World{Vars: w.Vars.Set(rt.Int(0), rt.Int(99)), Cons: w.Cons}
	_ = f()
	return w2
}

func useBad(w World) World {
	return badWrapper(w, func() rt.Int { return w.Vars.At(rt.Int(0)) })
}

func run() (World, World) {
	w1 := World{Vars: rt.ListOf[rt.Int](rt.Int(1)), Cons: rt.ListOf[rt.Int](rt.Int(2))}
	w2 := World{Vars: rt.ListOf[rt.Int](rt.Int(1)), Cons: rt.ListOf[rt.Int](rt.Int(2))}
	return chooseMethod(w1, rt.Int(0)), useBad(w2)
}
`)
	if !strings.Contains(code, "w.Cons.UpdateOwned(cid, f)") {
		t.Fatalf("expected safe lent wrapper updateCon to become UpdateOwned:\n%s", code)
	}
	if strings.Contains(code, "w.Vars.SetOwned(rt.Int(0), rt.Int(99))") {
		t.Fatalf("badWrapper mutates before invoking f; MUST NOT become SetOwned:\n%s", code)
	}
}

func TestCallResultSelectorFreshness(t *testing.T) {
	code, _ := refineSource(t, `
type Pair struct {
	Items rt.List[rt.Int]
	N     rt.Int
}

func makePair(xs rt.List[rt.Int]) Pair {
	return Pair{Items: xs.Append(rt.Int(1)), N: rt.Int(1)}
}

func run() rt.List[rt.Int] {
	xs := makePair(rt.ListOf[rt.Int]()).Items
	return xs.Set(rt.Int(0), rt.Int(99))
}
`)
	if !strings.Contains(code, "xs.SetOwned(rt.Int(0), rt.Int(99))") {
		t.Fatalf("expected makePair(...).Items to preserve freshness for SetOwned:\n%s", code)
	}
}

func TestFirstCopyReturnedStruct(t *testing.T) {
	code, counts := refineSource(t, `
type Out struct {
	Cards rt.List[rt.Int]
	N     rt.Int
}

var deck = rt.ListOf[rt.Int](rt.Int(1), rt.Int(2), rt.Int(3))

func shuffle(cards__ rt.List[rt.Int], i__ rt.Int) Out {
	for {
		cards := cards__
		if i__ == rt.Int(0) {
			return Out{Cards: cards, N: i__}
		}
		cards__, i__ = cards.Swap(rt.Int(0), i__), i__.Sub(rt.Int(1))
		continue
	}
}

func run(n rt.Int) Out {
	var out Out
	for k := rt.Int(0); k < n; k++ {
		out = shuffle(deck, rt.Int(2))
	}
	return out
}
`)
	if counts["copied-once-inside"] == 0 {
		t.Fatalf("expected copyOnce on shuffle returning Out{Cards: cards}:\n%s", code)
	}
	if !strings.Contains(code, "cards__.SwapOwned(") && !strings.Contains(code, "cards__.Items[") {
		t.Fatalf("expected in-place swap targeting cloned cards__:\n%s", code)
	}
}
