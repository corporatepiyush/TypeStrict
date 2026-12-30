const keep = (v: Result<Int, string>): Result<Int, string> => v;
const rep = (n: Int, x: Result<Int, string>, acc: List<Result<Int, string>>): List<Result<Int, string>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Result<Int, string>>, d: Result<Int, string>): Result<Int, string> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(ok<Int, string>(6));
  const b = keep(err<string, Int>("{}"));
  const c = keep(ok<Int, string>(6));
  yield* print(show(list<Result<Int, string>>(a, b, c)));
  yield* print(show(rep(3, a, list<Result<Int, string>>())));
  yield* print(rep(20000, b, list<Result<Int, string>>()).len());
  yield* print(show(last_(list<Result<Int, string>>(a, b, c), a)));
  yield* print(show(last_(list<Result<Int, string>>(), b)));
  yield* print(show(rep(2000, c, list<Result<Int, string>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
