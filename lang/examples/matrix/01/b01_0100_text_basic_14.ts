const s: string = "abababababababababababababababababababababababababababababababababababababababababababababababababab";
export const main: Main = Do(function* () {
  yield* print(s.length());
  yield* print(s);
  yield* print(show(s));
  yield* print(s.toUpperCase());
  yield* print(s.toLowerCase());
  yield* print(s.trim());
  yield* print(s + "!" + s);
  yield* print(s === "");
  yield* print(s < "m");
  return yield* print(`<${s}>`);
});
