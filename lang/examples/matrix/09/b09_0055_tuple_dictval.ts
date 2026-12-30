const keep = (v: [Int, string]): [Int, string] => v;
const all = Do(function* () {
  const a = keep([-1, "tab\t!"]);
  const b = keep([-3, "9"]);
  const c = keep([0, "{}"]);
  const dv = dict<Int, [Int, string]>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<[Int, string]>(), (acc, _n, v) => acc.concat(list<[Int, string]>(v)))));
  return yield* print(dv === dict<Int, [Int, string]>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
