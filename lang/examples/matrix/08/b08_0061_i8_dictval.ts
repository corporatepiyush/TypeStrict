const keep = (v: Integer<"i8">): Integer<"i8"> => v;
const all = Do(function* () {
  const a = keep(127);
  const b = keep(-1);
  const c = keep(2);
  const dv = dict<Int, Integer<"i8">>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Integer<"i8">>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Integer<"i8">>(), (acc, _n, v) => acc.concat(list<Integer<"i8">>(v)))));
  return yield* print(dv === dict<Int, Integer<"i8">>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
