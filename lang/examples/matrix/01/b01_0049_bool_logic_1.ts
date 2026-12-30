const f = (a: boolean, b: boolean, c: boolean): boolean => a && b || c;
const g = (a: boolean, b: boolean, c: boolean): boolean => !(a || b) && !c;
const h = (a: boolean, b: boolean, c: boolean): string => a ? (b ? "ab" : c ? "ac" : "a") : b ? "b" : "none";
export const main: Main = Do(function* () {
  yield* print(f(true, true, false));
  yield* print(g(true, true, false));
  yield* print(h(true, true, false));
  yield* print(f(true, true, false) === g(true, true, false));
  return yield* print(`${true}-${!true}`);
});
