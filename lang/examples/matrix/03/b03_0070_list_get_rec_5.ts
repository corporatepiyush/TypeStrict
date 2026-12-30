type R = { k: Int; w: string };
export const main: Main = Do(function* () {
const xs = list<R>({ k: 1, w: "c" }, { k: 0, w: "a" }, { k: 3, w: "b" }, { k: 1, w: "a" }, { k: 3, w: "c" });
  yield* print(xs.len());
  yield* print(show(xs));
  yield* print(show(xs.get(-1)));
  yield* print(show(xs.get(0)));
  yield* print(show(xs.get(2)));
  yield* print(show(xs.get(4)));
  yield* print(show(xs.get(5)));
  yield* print(show(xs.get(10)));
  yield* print(show(xs.at(0)));
  return yield* print(show(xs.at(4)));
});
