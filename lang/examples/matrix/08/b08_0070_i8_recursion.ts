const keep = (v: Integer<"i8">): Integer<"i8"> => v;
const rep = (n: Int, x: Integer<"i8">, acc: List<Integer<"i8">>): List<Integer<"i8">> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Integer<"i8">>, d: Integer<"i8">): Integer<"i8"> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(0);
  const b = keep(-1);
  const c = keep(0);
  yield* print(show(list<Integer<"i8">>(a, b, c)));
  yield* print(show(rep(3, a, list<Integer<"i8">>())));
  yield* print(rep(20000, b, list<Integer<"i8">>()).len());
  yield* print(show(last_(list<Integer<"i8">>(a, b, c), a)));
  yield* print(show(last_(list<Integer<"i8">>(), b)));
  yield* print(show(rep(2000, c, list<Integer<"i8">>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
