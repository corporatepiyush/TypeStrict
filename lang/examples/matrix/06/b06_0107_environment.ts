export const main: Main = Do(function* () {
const a = yield* environmentText("TS_SURELY_UNSET_VARIABLE");
const b = yield* environment("TS_SURELY_UNSET_VARIABLE").map((v) => match(v, { some: (_) => true, none: () => false }));
const c = yield* environmentText("PATH").map((v) => match(v, { some: (_) => true, none: () => false }));
  yield* print(show(a));
  yield* print(show(b));
  return yield* print(show(c));
});
