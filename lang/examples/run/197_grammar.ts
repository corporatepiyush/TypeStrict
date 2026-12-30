// An arithmetic evaluator: the compiler has checked that the grammar has one reading of every
// input, so it parses in linear time and says what it expected when the input is wrong.
const L = lexer({
  number: "\\d+", plus: "\\+", minus: "-", times: "\\*", open: "\\(", close: "\\)", space: skip("\\s+"),
});
const number_: Grammar<Int> = L.token("number").map((t) => t.text.parseInt().orElse(0));
const sum: Grammar<(a: Int, b: Int) => Int> = choice(
  L.token("plus").map((_) => (a: Int, b: Int): Int => a + b),
  L.token("minus").map((_) => (a: Int, b: Int): Int => a - b),
);
const product: Grammar<(a: Int, b: Int) => Int> = L.token("times").map((_) => (a: Int, b: Int): Int => a * b);
const expr: Grammar<Int> = recursive((expr) => chainLeft(
  chainLeft(choice(number_, enclosed(L.token("open"), expr, L.token("close"))), product),
  sum,
));
const show = (source: string): string => match(expr.parse(source), {
  ok: (o) => o.value.show(),
  err: (e) => `${e.error.line}:${e.error.column} expected ${join(e.error.expected, " or ")}, found ${e.error.found}`,
});
const deep = (n: Int, s: string): string => n === 0 ? s : deep(n - 1, `(${s})`);
export const main: Main = Do(function* () {
  yield* print(show("1 + 2 * 3 - 4"));
  yield* print(show("2 * (3 + 4) * 2"));
  yield* print(show("1 +"));
  yield* print(show("1 2"));
  yield* print(show("(1 + 2"));
  yield* print(show("1 + é"));
  yield* print(show(""));
  yield* print(show(deep(1000, "7")));
  return yield* print(show(deep(30000, "7")));
});
