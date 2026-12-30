const held_ = <T>(x: T): T => x;
const keep = (v: Integer<"i8">): Integer<"i8"> => v;
const all = Do(function* () {
  const a = keep(127);
  const b = keep(0);
  const c = keep(127);
  yield* print(show(list<Integer<"i8">>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(127));
  yield* print(list<Integer<"i8">>(a, b) === list<Integer<"i8">>(a, c));
  yield* print(some<Integer<"i8">>(a) === some<Integer<"i8">>(b));
  yield* print(some<Integer<"i8">>(c) === none<Integer<"i8">>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
