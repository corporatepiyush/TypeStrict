type IntOrText = Int | string;
const keep = (v: IntOrText): IntOrText => v;
const all = Do(function* () {
  const a = keep("a");
  const b = keep("B");
  const c = keep("a");
  yield* print(show(list<IntOrText>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<IntOrText>(a, b, c)));
  yield* print(show(some<IntOrText>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
