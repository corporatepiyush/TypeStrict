const keep = (v: string): string => v;
const rep = (n: Int, x: string, acc: List<string>): List<string> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<string>, d: string): string => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep("a");
  const b = keep("{}");
  const c = keep("x y");
  yield* print(show(list<string>(a, b, c)));
  yield* print(show(rep(3, a, list<string>())));
  yield* print(rep(20000, b, list<string>()).len());
  yield* print(show(last_(list<string>(a, b, c), a)));
  yield* print(show(last_(list<string>(), b)));
  yield* print(show(rep(2000, c, list<string>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
