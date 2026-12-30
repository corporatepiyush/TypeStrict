// A task that waits for ever is stopped when its scope fails, and `both` and `parallel` stop
// the others when one fails.
const wait = (flag: Ref<boolean>): STM<Int> => Do(function* () {
  const open = yield* flag.read();
  return yield* open ? done(1) : retry<Int>();
});
const stuck = Do(function* () {
  const flag = yield* atomically(ref<boolean>(false));
  return yield* scoped((s) => Do(function* () {
    ignore(yield* s.fork(atomically(wait(flag))));
    yield* sleep(50);
    yield* fail("a scope with a waiting task");
    return unit;
  }));
});
const pair = Do(function* () {
  ignore(yield* both(
    sleep(10).andThen(() => fail("one of two")),
    sleep(30000).andThen(() => print("the other finished"))));
  return unit;
});
const many = parallel(list(0, 1, 2), (i) => i === 0 ? sleep(10).andThen(() => fail("one of many")) : sleep(30000).map(() => 1));
export const main: Main = stuck.recover((e) => print(e))
  .andThen(() => pair.recover((e) => print(e)))
  .andThen(() => many.andThen(() => print("done")).recover((e) => print(e)));
