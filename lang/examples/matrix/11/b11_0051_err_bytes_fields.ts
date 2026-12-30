type Hold = { v: Result<Int, Bytes>; w: List<Result<Int, Bytes>>; t: [Result<Int, Bytes>, Int]; in_: { q: Result<Int, Bytes> } };
const keep = (v: Result<Int, Bytes>): Result<Int, Bytes> => v;
const all = Do(function* () {
  const a = keep(err<Bytes, Int>(utf8("{}")));
  const b = keep(err<Bytes, Int>(utf8("日本")));
  const c = keep(err<Bytes, Int>(utf8("9")));
  const hold: Hold = { v: a, w: list<Result<Int, Bytes>>(b), t: [c, 1], in_: { q: a } };
  yield* print(show(list<Result<Int, Bytes>>(a, b, c)));
  yield* print(show(hold));
  yield* print(show(field(hold, (h) => h.v).set(c)));
  yield* print(show(field(hold, (h) => h.w).update((l) => l.concat(l))));
  yield* print(show(field(hold, (h) => h.t[0]).set(b)));
  yield* print(show(field(hold, (h) => h.in_.q).update((_) => keep(c))));
  yield* print(show({ ...hold, v: b }));
  yield* print(show(hold.in_.q));
  return yield* print(show(hold.t[0]));
});
export const main: Main = all;
