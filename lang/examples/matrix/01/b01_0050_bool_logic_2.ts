const f = (a: boolean, b: boolean, c: boolean): boolean => a && b || c;
const g = (a: boolean, b: boolean, c: boolean): boolean => !(a || b) && !c;
const h = (a: boolean, b: boolean, c: boolean): string => a ? (b ? "ab" : c ? "ac" : "a") : b ? "b" : "none";
export const main: Main = Do(function* () {
  yield* print(f(true, false, true));
  yield* print(g(true, false, true));
  yield* print(h(true, false, true));
  yield* print(f(true, false, true) === g(true, false, true));
  return yield* print(`${true}-${!false}`);
});
