const f = (a: boolean, b: boolean, c: boolean): boolean => a && b || c;
const g = (a: boolean, b: boolean, c: boolean): boolean => !(a || b) && !c;
const h = (a: boolean, b: boolean, c: boolean): string => a ? (b ? "ab" : c ? "ac" : "a") : b ? "b" : "none";
export const main: Main = Do(function* () {
  yield* print(f(false, true, false));
  yield* print(g(false, true, false));
  yield* print(h(false, true, false));
  yield* print(f(false, true, false) === g(false, true, false));
  return yield* print(`${false}-${!true}`);
});
