type R = { k: Int; w: string };
export const main: Main = Do(function* () {
const xs = list<R>({ k: 3, w: "a" });
  yield* print(xs.len());
  yield* print(show(xs));
  yield* print(show(xs.get(-1)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(1)));
  yield* print(show(xs.get(6)));
  yield* print(show(xs.at(0)));
  return yield* print(show(xs.at(0)));
});
