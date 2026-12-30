type Level = 1 | 2 | 3;
const name = (l: Level): string => match(l).case(1, (_) => "low").case(2, (_) => "mid").case(3, (_) => "high").end();
export const main: Main = Do(function* () {
const ls = list<Level>(1, 2, 3, 2, 1);
  yield* print(show(ls.map(name)));
  yield* print(show(ls));
  yield* print(show(ls.sorted()));
  return yield* print(ls.count((l) => l === 2));
});
