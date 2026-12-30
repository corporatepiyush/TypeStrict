type R = { k: Int; w: string };
export const main: Main = Do(function* () {
const xs = list<R>({ k: 2, w: "c" }, { k: 3, w: "b" }, { k: 0, w: "b" }, { k: 3, w: "b" }, { k: 0, w: "c" }, { k: 2, w: "b" }, { k: 3, w: "a" }, { k: 1, w: "b" }, { k: 1, w: "b" }, { k: 3, w: "c" }, { k: 0, w: "b" }, { k: 1, w: "a" }, { k: 2, w: "b" });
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
