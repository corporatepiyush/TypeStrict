export const main: Main = Do(function* () {
const xs = list<Option<Int>>(none(), some(2), none(), none(), none(), some(0), some(2), some(3), some(1), none(), none(), none(), none());
  yield* print(xs.len());
  yield* print(show(xs));
  yield* print(show(xs.get(-1)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(6)));
  yield* print(show(xs.get(12)));
  yield* print(show(xs.get(13)));
  yield* print(show(xs.get(18)));
  yield* print(show(xs.at(0)));
  return yield* print(show(xs.at(12)));
});
