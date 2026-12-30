// expect: error:
export const main: Main = Do(function* () {
const c = yield* atomically(ref(1));
yield* atomically(Do(function* () {
  const v = yield* c.read();
  yield* print(v);
  return unit;
}));
return unit;
});
