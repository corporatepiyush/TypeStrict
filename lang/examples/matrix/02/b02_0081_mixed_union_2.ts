type V = Int | string;
export const main: Main = Do(function* () {
const vs = list<V>("3", "b", "b", 5, 3);
  yield* print(show(vs));
  yield* print(show(vs.sorted()));
  yield* print(show(vs.unique()));
  yield* print(vs.count((v) => v === 3));
  yield* print(vs.count((v) => v === "3"));
  return yield* print(vs === vs.reverse());
});
