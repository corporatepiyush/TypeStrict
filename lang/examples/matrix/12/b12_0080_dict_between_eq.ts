const held_ = <T>(x: T): T => x;
const keep = (v: Dict<Int, Between<0, 9>>): Dict<Int, Between<0, 9>> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Between<0, 9>>());
  const b = keep(dict<Int, Between<0, 9>>());
  const c = keep(dict<Int, Between<0, 9>>().set(13, 6).set(7, 2));
  yield* print(show(list<Dict<Int, Between<0, 9>>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(dict<Int, Between<0, 9>>()));
  yield* print(list<Dict<Int, Between<0, 9>>>(a, b) === list<Dict<Int, Between<0, 9>>>(a, c));
  yield* print(some<Dict<Int, Between<0, 9>>>(a) === some<Dict<Int, Between<0, 9>>>(b));
  yield* print(some<Dict<Int, Between<0, 9>>>(c) === none<Dict<Int, Between<0, 9>>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
