const f = (a: boolean, b: boolean, c: boolean): boolean => a && b || c;
const g = (a: boolean, b: boolean, c: boolean): boolean => !(a || b) && !c;
const h = (a: boolean, b: boolean, c: boolean): string => a ? (b ? "ab" : c ? "ac" : "a") : b ? "b" : "none";
export const main: Main = Do(function* () {
  yield* print(f(false, false, true));
  yield* print(g(false, false, true));
  yield* print(h(false, false, true));
  yield* print(f(false, false, true) === g(false, false, true));
  return yield* print(`${false}-${!false}`);
});
