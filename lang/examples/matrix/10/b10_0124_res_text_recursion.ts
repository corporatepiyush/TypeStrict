const keep = (v: Result<string, string>): Result<string, string> => v;
const rep = (n: Int, x: Result<string, string>, acc: List<Result<string, string>>): List<Result<string, string>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Result<string, string>>, d: Result<string, string>): Result<string, string> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(err<string, string>("10"));
  const b = keep(ok<string, string>(""));
  const c = keep(err<string, string>("tab\t!"));
  yield* print(show(list<Result<string, string>>(a, b, c)));
  yield* print(show(rep(3, a, list<Result<string, string>>())));
  yield* print(rep(20000, b, list<Result<string, string>>()).len());
  yield* print(show(last_(list<Result<string, string>>(a, b, c), a)));
  yield* print(show(last_(list<Result<string, string>>(), b)));
  yield* print(show(rep(2000, c, list<Result<string, string>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
