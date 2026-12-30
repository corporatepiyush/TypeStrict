type Hold = { v: Bytes; w: List<Bytes>; t: [Bytes, Int]; in_: { q: Bytes } };
const keep = (v: Bytes): Bytes => v;
const all = Do(function* () {
  const a = keep(utf8("<a&b>"));
  const b = keep(utf8(""));
  const c = keep(utf8("<a&b>"));
  const hold: Hold = { v: a, w: list<Bytes>(b), t: [c, 1], in_: { q: a } };
  yield* print(show(list<Bytes>(a, b, c)));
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
