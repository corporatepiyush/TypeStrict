type Flat = { n: Int; s: string };
type RcRecord = { x: Flat; k: Int };
const keep = (v: RcRecord): RcRecord => v;
const all = Do(function* () {
  const a = keep({ x: { n: 0, s: "10" }, k: 3 });
  const b = keep({ x: { n: 1, s: "9" }, k: 1 });
  const c = keep({ x: { n: 0, s: "10" }, k: 3 });
  yield* print(show(list<RcRecord>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<RcRecord>(a, b, c)));
  yield* print(show(some<RcRecord>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
