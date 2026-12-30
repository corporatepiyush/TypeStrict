const all = Do(function* () {
  yield* writing("f.txt", (f) => f.write("a\n\n\nb"));
  const a = yield* reading("f.txt", (f) => f.readText());
  const size = yield* fileSize("f.txt");
  const ls = yield* foldLines("f.txt", list<string>(), (acc, l) => acc.concat(list(l)));
  const count = yield* foldLines("f.txt", 0, (acc, _) => acc + 1);
  yield* appending("f.txt", (f) => f.append("line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line line "));
  const b = yield* reading("f.txt", (f) => f.readText());
  const bytes = yield* reading("f.txt", (f) => f.readBytes());
  return yield* print(show(a), size, show(ls), count, show(b), bytes.length());
});
export const main: Main = all.recover((e) => print(e.tag));
