const read = (l: Option<Untrusted>): string => match(l, { some: (_) => "line", none: () => "end" });
export const main: Main = Do(function* () {
const a = yield* readLine();
const b = yield* readLine();
const c = yield* readLine();
  yield* print(read(a));
  yield* print(read(b));
  return yield* print(read(c));
});
