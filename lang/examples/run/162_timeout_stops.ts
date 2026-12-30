// `timeout` stops the work, not only the waiting: when it returns, nothing of that work is
// still running. It stops where it waits, and at each turn of a loop.
const forever = (ticks: Ref<Int>): IO<Unit, never, "task" | "clock"> => Do(function* () {
  yield* atomically(ticks.update((n) => n + 1));
  yield* sleep(1);
  return yield* forever(ticks);
});
// Waits for a value that never comes.
const starve = (box: Ref<Int>): IO<Unit, never, "task"> => atomically(Do(function* () {
  const n = yield* box.read();
  yield* n === 0 ? retry<Unit>() : done(unit);
  return unit;
}));
export const main: Main = Do(function* () {
  const ticks = yield* atomically(ref(0));
  const first = yield* timeout(40, forever(ticks));
  const seen = yield* atomically(ticks.read());
  yield* sleep(40);
  const later = yield* atomically(ticks.read());
  yield* print(first.map((_) => "finished").orElse("stopped"), seen === later ? "and stayed stopped" : "still running");
  const box = yield* atomically(ref(0));
  const waited = yield* timeout(20, starve(box));
  const jobs = yield* timeout(30, parallel(range(0, 3), (i) => sleep(60000).map((_) => i)));
  const nested = yield* timeout(30, timeout(60000, sleep(60000)));
  const queue = yield* channel<Int>(1);
  const got = yield* timeout(20, queue.receive());
  yield* print(waited.map((_) => "got").orElse("gave up"), jobs.map((_) => "all").orElse("stopped together"),
    nested.map((_) => "inner").orElse("outer won"), got.map((_) => "value").orElse("nothing came"));
  return unit;
});
