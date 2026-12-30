// expect: 11 is outside 1 to 10
export const main: Main = Do(function* () {
  const c = yield* atomically(ref<Between<1, 10>>(11));
  return yield* print(yield* atomically(c.read()));
});
