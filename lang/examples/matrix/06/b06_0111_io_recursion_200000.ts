const count = (c: Ref<Int>, n: Int): IO<Unit, never, "task"> =>
  n === 0 ? pure(unit) : atomically(c.update((v) => v + n)).andThen((_) => count(c, n - 1));
const loop = (n: Int, acc: Int): IO<Int, never, never> => n === 0 ? pure(acc) : pure(acc + n).andThen((a) => loop(n - 1, a));
const gen = (n: Int, acc: Int): IO<Int, never, "clock"> => Do(function* () {
  const t = yield* now();
  return yield* (n === 0 ? pure(acc) : gen(n - 1, acc + (t > 0 ? 1 : 0)));
});
export const main: Main = Do(function* () {
const c = yield* atomically(ref(0));
yield* count(c, 200000);
const a = yield* atomically(c.read());
const b = yield* loop(200000, 0);
const d = yield* gen(200000, 0);
  yield* print(a);
  yield* print(b);
  return yield* print(d);
});
