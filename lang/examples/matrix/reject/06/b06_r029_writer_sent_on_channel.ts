// expect: only plain data can be stored: no handles and no unrun work
const all = Do(function* () {
  const c = yield* channel<Writer>(1);
  yield* writing("a", (f) => c.send(f).recover((_) => pure(unit)));
  const got = yield* c.receive();
  return yield* match(got, { some: (s) => s.value.write("x"), none: () => pure(unit) });
});
export const main: Main = all.recover((e) => print(e.tag));
