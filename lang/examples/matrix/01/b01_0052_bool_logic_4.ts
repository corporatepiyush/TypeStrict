const f = (a: boolean, b: boolean, c: boolean): boolean => a && b || c;
const g = (a: boolean, b: boolean, c: boolean): boolean => !(a || b) && !c;
const h = (a: boolean, b: boolean, c: boolean): string => a ? (b ? "ab" : c ? "ac" : "a") : b ? "b" : "none";
export const main: Main = Do(function* () {
  yield* print(f(false, true, true));
  yield* print(g(false, true, true));
  yield* print(h(false, true, true));
  yield* print(f(false, true, true) === g(false, true, true));
  return yield* print(`${false}-${!true}`);
});
