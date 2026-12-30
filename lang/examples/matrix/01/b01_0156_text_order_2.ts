const lt = (a: string, b: string): boolean => a < b;
const le = (a: string, b: string): boolean => a <= b;
const gt = (a: string, b: string): boolean => a > b;
export const main: Main = Do(function* () {
  yield* print(lt("ab", "é"));
  yield* print(le("ab", "ab"));
  yield* print(gt("ab", "é"));
  yield* print(show(list("", "a", "A", "b", "ab", "abc", "Z", "é", "e", "f", "10", "9", "a b", "日", "😀").sorted()));
  yield* print(text(false));
  yield* print(text(12.5));
  return yield* print(text(-3));
});
