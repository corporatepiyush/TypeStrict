export const main: Main = Do(function* () {
const ne = nonEmpty(-3, -1, -5, -8, 1, -4, 4, -7, -2, -9, -8);
  yield* print(ne.head());
  yield* print(ne.reduce((t, x) => t * 2 - x));
  yield* print(ne.max(intOrd));
  yield* print(ne.min(intOrd));
  yield* print(show(ne));
  yield* print(ne.len());
  yield* print(show(ne.map((x) => x + 1)));
  yield* print(show(ne.reverse()));
  yield* print(show(ne.filter((x) => x > 0)));
  yield* print(show(ne.append(4)));
  yield* print(ne.append(4).head());
  yield* print(show(list<Int>().append(1).head()));
  yield* print(show(list<Int>().nonEmpty().map((n) => n.head())));
  yield* print(show(ne.drop(1).nonEmpty().map((n) => n.head())));
  return yield* print(show(ne.concat(ne)));
});
