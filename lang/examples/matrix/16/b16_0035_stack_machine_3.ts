type Op = { tag: "push"; n: Int } | { tag: "add" } | { tag: "mul" } | { tag: "sub" } | { tag: "div" } | { tag: "dup" } | { tag: "swap" };
type Stop = { tag: "underflow"; at: Int } | { tag: "byZero"; at: Int } | { tag: "overflow"; at: Int };
const under_ = (at: Int): Result<List<Int>, Stop> => err({ tag: "underflow", at });
const over_ = (at: Int): Result<List<Int>, Stop> => err({ tag: "overflow", at });
const zero_ = (at: Int): Result<List<Int>, Stop> => err({ tag: "byZero", at });
const good_ = (l: List<Int>): Result<List<Int>, Stop> => ok(l);
const binary = (at: Int, stack: List<Int>, f: (a: Int, b: Int) => Option<Int>): Result<List<Int>, Stop> =>
  match(view(stack), {
    nil: () => under_(at),
    cons: (top) => match(view(top.tail), {
      nil: () => under_(at),
      cons: (under) => match(f(under.head, top.head), {
        some: (v) => good_(list(v.value).concat(under.tail)),
        none: () => over_(at),
      }),
    }),
  });
const step = (stack: List<Int>, op: Op, at: Int): Result<List<Int>, Stop> => match(op, {
  push: (p) => ok(list(p.n).concat(stack)),
  add: () => binary(at, stack, (a, b) => a.addChecked(b)),
  sub: () => binary(at, stack, (a, b) => a.subChecked(b)),
  mul: () => binary(at, stack, (a, b) => a.mulChecked(b)),
  div: () => match(view(stack), {
    nil: () => under_(at),
    cons: (top) => match(view(top.tail), {
      nil: () => under_(at),
      cons: (under) => match(top.head.nonZero(), { some: (d) => good_(list(under.head / d.value).concat(under.tail)), none: () => zero_(at) }),
    }),
  }),
  dup: () => match(view(stack), { nil: () => under_(at), cons: (top) => good_(list(top.head).concat(stack)) }),
  swap: () => match(view(stack), {
    nil: () => under_(at),
    cons: (top) => match(view(top.tail), { nil: () => under_(at), cons: (under) => good_(list(under.head, top.head).concat(under.tail)) }),
  }),
});
const failed_ = (e: Stop): Result<List<Int>, Stop> => err(e);
const run = (ops: List<Op>, at: Int, stack: List<Int>): Result<List<Int>, Stop> => match(view(ops), {
  nil: () => good_(stack),
  cons: (c) => match(step(stack, c.head, at), { ok: (s) => run(c.tail, at + 1, s.value), err: (e) => failed_(e.error) }),
});
const all = Do(function* () {
  yield* print(show(run(list<Op>({ tag: "dup" }, { tag: "dup" }, { tag: "push", n: 0 }, { tag: "swap" }, { tag: "mul" }, { tag: "dup" }, { tag: "sub" }, { tag: "sub" }, { tag: "div" }, { tag: "sub" }, { tag: "dup" }), 0, list<Int>())));
  yield* print(show(run(list<Op>({ tag: "mul" }, { tag: "push", n: 7 }, { tag: "push", n: 8 }, { tag: "push", n: -1 }, { tag: "sub" }, { tag: "swap" }, { tag: "dup" }, { tag: "push", n: 1 }, { tag: "div" }, { tag: "add" }), 0, list<Int>())));
  yield* print(show(run(list<Op>({ tag: "push", n: -2 }, { tag: "add" }, { tag: "dup" }, { tag: "swap" }, { tag: "sub" }, { tag: "push", n: -2 }, { tag: "push", n: 7 }, { tag: "swap" }, { tag: "push", n: -2 }, { tag: "add" }), 0, list<Int>())));
  yield* print(show(run(list<Op>({ tag: "swap" }, { tag: "push", n: 0 }, { tag: "div" }, { tag: "push", n: 3 }, { tag: "dup" }, { tag: "sub" }, { tag: "push", n: 7 }, { tag: "add" }, { tag: "swap" }), 0, list<Int>())));
  yield* print(show(run(list<Op>({ tag: "add" }, { tag: "push", n: -4 }), 0, list<Int>())));
  yield* print(show(run(list<Op>({ tag: "swap" }, { tag: "push", n: 2 }, { tag: "add" }, { tag: "div" }, { tag: "push", n: -5 }), 0, list<Int>())));
  return unit;
});
export const main: Main = all;
