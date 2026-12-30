type Flat = { n: Int; s: string };
const keep = (v: List<Flat>): List<Flat> => v;
const all = Do(function* () {
  const a = keep(list<Flat>({ n: 3, s: "tab\t!" }));
  const b = keep(list<Flat>({ n: 1, s: "tab\t!" }, { n: 1, s: "tab\t!" }, { n: -3, s: "back\\slash" }));
  const c = keep(list<Flat>({ n: 3, s: "日本" }, { n: 0, s: "{}" }));
  const dv = dict<Int, List<Flat>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<List<Flat>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<List<Flat>>(), (acc, _n, v) => acc.concat(list<List<Flat>>(v)))));
  return yield* print(dv === dict<Int, List<Flat>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
