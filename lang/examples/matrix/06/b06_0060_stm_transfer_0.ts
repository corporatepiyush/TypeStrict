const move = (from: Ref<Int>, to: Ref<Int>, n: Int): STM<Unit> => Do(function* () {
  const have = yield* from.read();
  yield* have < n ? retry<Unit>() : done(unit);
  yield* from.write(have - n);
  yield* to.update((v) => v + n);
  return unit;
});
export const main: Main = Do(function* () {
const a = yield* atomically(ref(100));
const b = yield* atomically(ref(0));
yield* atomically(move(a, b, 30));
const x = yield* atomically(a.read());
const y = yield* atomically(b.read());
const z = yield* atomically(Do(function* () { const u = yield* a.read(); const v = yield* b.read(); return `${u},${v}`; }));
  yield* print(x);
  yield* print(y);
  return yield* print(z);
});
