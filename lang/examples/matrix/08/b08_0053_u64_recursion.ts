const keep = (v: Integer<"u64">): Integer<"u64"> => v;
const rep = (n: Int, x: Integer<"u64">, acc: List<Integer<"u64">>): List<Integer<"u64">> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Integer<"u64">>, d: Integer<"u64">): Integer<"u64"> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(1);
  const b = keep(0);
  const c = keep(45);
  yield* print(show(list<Integer<"u64">>(a, b, c)));
  yield* print(show(rep(3, a, list<Integer<"u64">>())));
  yield* print(rep(20000, b, list<Integer<"u64">>()).len());
  yield* print(show(last_(list<Integer<"u64">>(a, b, c), a)));
  yield* print(show(last_(list<Integer<"u64">>(), b)));
  yield* print(show(rep(2000, c, list<Integer<"u64">>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
