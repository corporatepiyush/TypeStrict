const xs: List<string> = list<string>("x", "y", "z", "é", "");
export const main: Main = Do(function* () {
  yield* print(show(join(xs, " - ")));
  yield* print(join(xs.reverse(), " - "));
  return yield* print(join(xs, " - ").length());
});
