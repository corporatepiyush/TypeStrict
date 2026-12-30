const f = (a: boolean, b: boolean, c: boolean): boolean => a && b || c;
const g = (a: boolean, b: boolean, c: boolean): boolean => !(a || b) && !c;
const h = (a: boolean, b: boolean, c: boolean): string => a ? (b ? "ab" : c ? "ac" : "a") : b ? "b" : "none";
export const main: Main = Do(function* () {
  yield* print(f(false, false, false));
  yield* print(g(false, false, false));
  yield* print(h(false, false, false));
  yield* print(f(false, false, false) === g(false, false, false));
  return yield* print(`${false}-${!false}`);
});
