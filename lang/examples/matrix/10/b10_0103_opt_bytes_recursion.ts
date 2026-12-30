const keep = (v: Option<Bytes>): Option<Bytes> => v;
const rep = (n: Int, x: Option<Bytes>, acc: List<Option<Bytes>>): List<Option<Bytes>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Option<Bytes>>, d: Option<Bytes>): Option<Bytes> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(none<Bytes>());
  const b = keep(none<Bytes>());
  const c = keep(none<Bytes>());
  yield* print(show(list<Option<Bytes>>(a, b, c)));
  yield* print(show(rep(3, a, list<Option<Bytes>>())));
  yield* print(rep(20000, b, list<Option<Bytes>>()).len());
  yield* print(show(last_(list<Option<Bytes>>(a, b, c), a)));
  yield* print(show(last_(list<Option<Bytes>>(), b)));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
