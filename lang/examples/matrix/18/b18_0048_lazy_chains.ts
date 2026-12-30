export const main: Main = Do(function* () {
  yield* print(list(1, 2, 3).map((i) => list(9).at(i - 1)).take(1).sum());
  yield* print(list(1, 0, 2).map((i) => list(7, 8).at(i)).take(2).sum());
  yield* print(show(list(1, 5).map((i) => list(3).at(i - 1)).find((_) => true)));
  yield* print(list(1, 5).map((i) => list(3).at(i - 1)).any((x) => x === 3));
  yield* print(list(1, 5).map((i) => list(3).at(i - 1)).all((x) => x === 0));
  yield* print(list(1, 2, 9).map((i) => list(3, 4).at(i - 1)).takeWhile((x) => x < 4).sum());
  yield* print(range(0, 9000000000000000).map((i) => i * 2).filter((i) => i % 3 === 0).take(4).sum());
  yield* print(range(0, 1000000).any((i) => i > 100));
  yield* print(range(0, 9000000000000000).map((i) => i * i).find((i) => i > 1000).orElse(0));
  return yield* print(range(0, 9000000000000000).takeWhile((i) => i < 5).map((i) => i + 1).sum());
});
