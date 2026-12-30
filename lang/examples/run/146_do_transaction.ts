// `transaction` is do-notation for STM: the whole block happens at once or not at all.
const move = (from: Ref<Int>, to: Ref<Int>, amount: Int): STM<Unit> => Do(function* () {
  const have = yield* from.read();
  yield* have < amount ? retry<Unit>() : done(unit);
  yield* from.write(have - amount);
  yield* to.update((n) => n + amount);
  return unit;
});
export const main: Main = Do(function* () {
  const a = yield* atomically(ref(1000));
  const b = yield* atomically(ref(0));
  ignore(yield* parallel(range(0, 100), (_) => atomically(move(a, b, 7))));
  const left = yield* atomically(a.read());
  const got = yield* atomically(b.read());
  yield* print(left.show(), got.show());
  return unit;
});
