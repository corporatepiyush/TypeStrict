export const main: Main = Do(function* () {
  const a = yield* channel<string>(1);
  const b = yield* channel<string>(1);
  yield* b.send("from b");
  return yield* select(list(a, b), (v, i) => print(i.show(), v.orElse("closed")));
}).recover(() => print("closed"));
