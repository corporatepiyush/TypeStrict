const held_ = <T>(x: T): T => x;
const keep = (v: boolean): boolean => v;
const all = Do(function* () {
  const a = keep(true);
  const b = keep(false);
  const c = keep(true);
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(true));
  yield* print(list<boolean>(a, b) === list<boolean>(a, c));
  yield* print(some<boolean>(a) === some<boolean>(b));
  yield* print(some<boolean>(c) === none<boolean>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
