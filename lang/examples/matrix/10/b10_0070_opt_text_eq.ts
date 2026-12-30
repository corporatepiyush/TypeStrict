const held_ = <T>(x: T): T => x;
const keep = (v: Option<string>): Option<string> => v;
const all = Do(function* () {
  const a = keep(some<string>("x y"));
  const b = keep(none<string>());
  const c = keep(some<string>("x y"));
  yield* print(show(list<Option<string>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(some<string>("x y")));
  yield* print(list<Option<string>>(a, b) === list<Option<string>>(a, c));
  yield* print(some<Option<string>>(a) === some<Option<string>>(b));
  yield* print(some<Option<string>>(c) === none<Option<string>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
