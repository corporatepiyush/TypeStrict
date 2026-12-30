const keep = (v: [Int, string]): [Int, string] => v;
const rep = (n: Int, x: [Int, string], acc: List<[Int, string]>): List<[Int, string]> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<[Int, string]>, d: [Int, string]): [Int, string] => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep([0, "new\nline"]);
  const b = keep([3, ""]);
  const c = keep([0, "new\nline"]);
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(show(rep(3, a, list<[Int, string]>())));
  yield* print(rep(20000, b, list<[Int, string]>()).len());
  yield* print(show(last_(list<[Int, string]>(a, b, c), a)));
  yield* print(show(last_(list<[Int, string]>(), b)));
  yield* print(show(rep(2000, c, list<[Int, string]>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
