type L0 = { v: Int; w: string };
type L1 = { inner: L0; k: Int };
type L2 = { inner: L1; k: Int };
type L3 = { inner: L2; k: Int };
type L4 = { inner: L3; k: Int };
type L5 = { inner: L4; k: Int };
type L6 = { inner: L5; k: Int };
type L7 = { inner: L6; k: Int };
const base: L7 = { inner: { inner: { inner: { inner: { inner: { inner: { inner: { v: 1, w: "deep" }, k: 1 }, k: 2 }, k: 3 }, k: 4 }, k: 5 }, k: 6 }, k: 7 };
export const main: Main = Do(function* () {
  yield* print(show(base));
  yield* print(show(field(base, (x) => x.inner.inner.inner.inner.inner.inner.inner.v).set(42)));
  yield* print(show(field(base, (x) => x.inner.inner.inner.inner.inner.inner.inner.v).update((n) => n * 10 + 5)));
  yield* print(field(base, (x) => x.inner.inner.inner.inner.inner.inner.inner.v).set(1) === base);
  yield* print(base.inner.inner.inner.inner.inner.inner.inner.v);
  return yield* print(show(base));
});
