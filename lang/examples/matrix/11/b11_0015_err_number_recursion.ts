const keep = (v: Result<Int, number>): Result<Int, number> => v;
const rep = (n: Int, x: Result<Int, number>, acc: List<Result<Int, number>>): List<Result<Int, number>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Result<Int, number>>, d: Result<Int, number>): Result<Int, number> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(ok<Int, number>(4));
  const b = keep(err<number, Int>(1234567.5));
  const c = keep(ok<Int, number>(7));
  yield* print(show(list<Result<Int, number>>(a, b, c)));
  yield* print(show(rep(3, a, list<Result<Int, number>>())));
  yield* print(rep(20000, b, list<Result<Int, number>>()).len());
  yield* print(show(last_(list<Result<Int, number>>(a, b, c), a)));
  yield* print(show(last_(list<Result<Int, number>>(), b)));
  yield* print(show(rep(2000, c, list<Result<Int, number>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
