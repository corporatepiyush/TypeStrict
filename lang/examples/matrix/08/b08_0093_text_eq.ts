const held_ = <T>(x: T): T => x;
const keep = (v: string): string => v;
const all = Do(function* () {
  const a = keep("x y");
  const b = keep("日本");
  const c = keep("bee");
  yield* print(show(list<string>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep("x y"));
  yield* print(list<string>(a, b) === list<string>(a, c));
  yield* print(some<string>(a) === some<string>(b));
  yield* print(some<string>(c) === none<string>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
