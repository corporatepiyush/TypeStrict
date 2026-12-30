// A lexer: the longest match wins, and keywords, written first, beat names of the same length.
const code = lexer({
  let_: "let", name: "[a-z_][a-z_0-9]*", number: "\\d+(\\.\\d+)?", arrow: "=>", equals: "=",
  plus: "\\+", text: "\"([^\"\\\\]|\\\\.)*\"", space: skip("\\s+"), comment: skip("//[^\\n]*"),
});
const show = (source: string): string => match(code.tokens(source), {
  ok: (o) => join(o.value.map((t) => `${t.kind}(${t.text})@${t.line}:${t.column}`), " "),
  err: (e) => `stopped at ${e.error.line}:${e.error.column} on ${e.error.found}`,
});
export const main: Main = Do(function* () {
  yield* print(show("let letter = 12.5 + x_1 => \"a\\\"b\" // done"));
  yield* print(show("a = 1\n  b = é"));
  yield* print(show("x = 1.\ny"));
  return yield* print(show(""));
});
