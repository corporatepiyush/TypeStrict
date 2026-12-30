const keep = (v: Option<string>): Option<string> => v;
const all = Do(function* () {
  const a = keep(some<string>("q\"uote"));
  const b = keep(none<string>());
  const c = keep(none<string>());
  const dv = dict<Int, Option<string>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Option<string>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Option<string>>(), (acc, _n, v) => acc.concat(list<Option<string>>(v)))));
  return yield* print(dv === dict<Int, Option<string>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
