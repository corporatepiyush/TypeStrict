const keep = (v: Bytes): Bytes => v;
const rep = (n: Int, x: Bytes, acc: List<Bytes>): List<Bytes> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Bytes>, d: Bytes): Bytes => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(utf8("q\"uote"));
  const b = keep(utf8("é😀"));
  const c = keep(utf8("q\"uote"));
  yield* print(show(list<Bytes>(a, b, c)));
  yield* print(show(rep(3, a, list<Bytes>())));
  yield* print(rep(20000, b, list<Bytes>()).len());
  yield* print(show(last_(list<Bytes>(a, b, c), a)));
  yield* print(show(last_(list<Bytes>(), b)));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
