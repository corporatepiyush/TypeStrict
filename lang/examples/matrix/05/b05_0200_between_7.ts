export const main: Main = Do(function* () {
  yield* print(show(between<-1000000, 1000000>(-1000001)));
  yield* print(between<-1000000, 1000000>(-1000001).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<-1000000, 1000000>(-1000000)));
  yield* print(between<-1000000, 1000000>(-1000000).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<-1000000, 1000000>(0)));
  yield* print(between<-1000000, 1000000>(0).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<-1000000, 1000000>(1000000)));
  yield* print(between<-1000000, 1000000>(1000000).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<-1000000, 1000000>(1000001)));
  return yield* print(between<-1000000, 1000000>(1000001).map((n) => n * 2 + 1).orElse(-77));
});
