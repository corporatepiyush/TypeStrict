type Flat = { n: Int; s: string };
const keep = (v: [Flat, Int]): [Flat, Int] => v;
const all = Do(function* () {
  const a = keep([{ n: -3, s: "é😀" }, 0]);
  const b = keep([{ n: -1, s: "{}" }, 1]);
  const c = keep([{ n: 3, s: "9" }, 1]);
  const dv = dict<Int, [Flat, Int]>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<[Flat, Int]>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<[Flat, Int]>(), (acc, _n, v) => acc.concat(list<[Flat, Int]>(v)))));
  return yield* print(dv === dict<Int, [Flat, Int]>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
