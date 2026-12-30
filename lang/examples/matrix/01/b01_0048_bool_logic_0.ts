const f = (a: boolean, b: boolean, c: boolean): boolean => a && b || c;
const g = (a: boolean, b: boolean, c: boolean): boolean => !(a || b) && !c;
const h = (a: boolean, b: boolean, c: boolean): string => a ? (b ? "ab" : c ? "ac" : "a") : b ? "b" : "none";
export const main: Main = Do(function* () {
  yield* print(f(true, true, true));
  yield* print(g(true, true, true));
  yield* print(h(true, true, true));
  yield* print(f(true, true, true) === g(true, true, true));
  return yield* print(`${true}-${!true}`);
});
