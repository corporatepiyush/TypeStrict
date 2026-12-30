// A scope stopped while waiting for its tasks has not succeeded, whatever its body returned.
const wait = (flag: Ref<boolean>): STM<Int> => Do(function* () {
  const open = yield* flag.read();
  return yield* open ? done(1) : retry<Int>();
});
export const main: Main = Do(function* () {
  const flag = yield* atomically(ref<boolean>(false));
  const slept = yield* timeout(100, scoped((s) => Do(function* () {
    ignore(yield* s.fork(sleep(5000).andThen(() => print("sleeper finished"))));
    return unit;
  })));
  const waited = yield* timeout(100, scoped((s) => Do(function* () {
    ignore(yield* s.fork(atomically(wait(flag))));
    return 5;
  })));
  yield* print(slept.map((_) => "done").orElse("stopped"), waited.map((n) => n.show()).orElse("stopped"));
  return unit;
});
