const all = Do(function* () {
  yield* makeDirectory("dir/sub");
  const l = yield* listFiles("dir");
  const n = yield* forEach(l.filter((x) => x !== "sub"), (x) => reading(`dir/${x}`, (f) => f.readText()));
  return yield* print(show(l), show(n));
});
export const main: Main = all.recover((e) => print(e.tag));
