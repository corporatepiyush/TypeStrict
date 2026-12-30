const keep = (v: Result<boolean, string>): Result<boolean, string> => v;
const rep = (n: Int, x: Result<boolean, string>, acc: List<Result<boolean, string>>): List<Result<boolean, string>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Result<boolean, string>>, d: Result<boolean, string>): Result<boolean, string> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(ok<boolean, string>(true));
  const b = keep(ok<boolean, string>(true));
  const c = keep(ok<boolean, string>(true));
  yield* print(show(list<Result<boolean, string>>(a, b, c)));
  yield* print(show(rep(3, a, list<Result<boolean, string>>())));
  yield* print(rep(20000, b, list<Result<boolean, string>>()).len());
  yield* print(show(last_(list<Result<boolean, string>>(a, b, c), a)));
  yield* print(show(last_(list<Result<boolean, string>>(), b)));
  yield* print(show(rep(2000, c, list<Result<boolean, string>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
