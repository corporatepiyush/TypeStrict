const keep = (v: Dict<Int, Integer<"i8">>): Dict<Int, Integer<"i8">> => v;
const rep = (n: Int, x: Dict<Int, Integer<"i8">>, acc: List<Dict<Int, Integer<"i8">>>): List<Dict<Int, Integer<"i8">>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Dict<Int, Integer<"i8">>>, d: Dict<Int, Integer<"i8">>): Dict<Int, Integer<"i8">> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(dict<Int, Integer<"i8">>().set(16, 127).set(7, -1));
  const b = keep(dict<Int, Integer<"i8">>().set(16, -128).set(3, -1));
  const c = keep(dict<Int, Integer<"i8">>().set(16, 127).set(7, -1));
  yield* print(show(list<Dict<Int, Integer<"i8">>>(a, b, c)));
  yield* print(show(rep(3, a, list<Dict<Int, Integer<"i8">>>())));
  yield* print(rep(20000, b, list<Dict<Int, Integer<"i8">>>()).len());
  yield* print(show(last_(list<Dict<Int, Integer<"i8">>>(a, b, c), a)));
  yield* print(show(last_(list<Dict<Int, Integer<"i8">>>(), b)));
  yield* print(show(rep(2000, c, list<Dict<Int, Integer<"i8">>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
