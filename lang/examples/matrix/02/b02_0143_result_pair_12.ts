type E = { tag: "neg"; n: Int } | { tag: "big" };
const check = (n: Int): Result<Int, E> => n < 0 ? err({ tag: "neg", n }) : n > 100 ? err({ tag: "big" }) : ok(n);
export const main: Main = Do(function* () {
  yield* print(show(check(101).andThen((x) => check(-1).map((y) => x + y))));
  yield* print(show(check(101).map((n) => `v${n}`)));
  yield* print(show(check(101).mapError((e) => e.tag)));
  yield* print(show(collect(list(check(101), check(-1)))));
  yield* print(show(validate({ first: check(101), second: check(-1) })));
  yield* print(show(Do(function* () { const x = yield* check(101); const y = yield* check(-1); return x * 1000 + y; })));
  return yield* print(check(101) === check(-1));
});
