type E = { tag: "neg"; n: Int } | { tag: "big" };
const check = (n: Int): Result<Int, E> => n < 0 ? err({ tag: "neg", n }) : n > 100 ? err({ tag: "big" }) : ok(n);
export const main: Main = Do(function* () {
  yield* print(show(check(0).andThen((x) => check(101).map((y) => x + y))));
  yield* print(show(check(0).map((n) => `v${n}`)));
  yield* print(show(check(0).mapError((e) => e.tag)));
  yield* print(show(collect(list(check(0), check(101)))));
  yield* print(show(validate({ first: check(0), second: check(101) })));
  yield* print(show(Do(function* () { const x = yield* check(0); const y = yield* check(101); return x * 1000 + y; })));
  return yield* print(check(0) === check(101));
});
