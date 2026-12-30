export const main: Main = Do(function* () {
  yield* print(show(between<-5, 5>(-6)));
  yield* print(between<-5, 5>(-6).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<-5, 5>(-5)));
  yield* print(between<-5, 5>(-5).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<-5, 5>(0)));
  yield* print(between<-5, 5>(0).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<-5, 5>(5)));
  yield* print(between<-5, 5>(5).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<-5, 5>(6)));
  return yield* print(between<-5, 5>(6).map((n) => n * 2 + 1).orElse(-77));
});
