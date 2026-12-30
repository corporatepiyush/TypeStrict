type L0 = { v: Int; w: string };
type L1 = { inner: L0; k: Int };
const base: L1 = { inner: { v: 1, w: "deep" }, k: 1 };
export const main: Main = Do(function* () {
  yield* print(show(base));
  yield* print(show(field(base, (x) => x.inner.v).set(42)));
  yield* print(show(field(base, (x) => x.inner.v).update((n) => n * 10 + 5)));
  yield* print(field(base, (x) => x.inner.v).set(1) === base);
  yield* print(base.inner.v);
  return yield* print(show(base));
});
