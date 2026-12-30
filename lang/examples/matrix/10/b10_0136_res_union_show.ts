type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Result<Un, string>): Result<Un, string> => v;
const all = Do(function* () {
  const a = keep(ok<Un, string>({ tag: "num", n: 2 }));
  const b = keep(err<string, Un>("new\nline"));
  const c = keep(ok<Un, string>({ tag: "num", n: 0 }));
  yield* print(show(list<Result<Un, string>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Result<Un, string>>(a, b, c)));
  yield* print(show(some<Result<Un, string>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
