const save = (dir: string, name: string): IO<Unit, FileError, "fs"> => writing(`${dir}/${name}`, (f) => f.write(name));
const all = Do(function* () {
  yield* makeDirectory("dir/sub");
  yield* save("dir", "é");
  yield* save("dir", "e");
  const l = yield* listFiles("dir");
  const n = yield* forEach(l.filter((x) => x !== "sub"), (x) => reading(`dir/${x}`, (f) => f.readText()));
  return yield* print(show(l), show(n));
});
export const main: Main = all.recover((e) => print(e.tag));
