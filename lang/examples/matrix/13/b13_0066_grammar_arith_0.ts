const L = lexer({ number: "\\d+", plus: "\\+", minus: "-", star: "\\*", slash: "/", open: "\\(", close: "\\)", space: skip(" +") });
const num: Grammar<Int> = L.token("number").map((t) => t.text.parseInt().orElse(0));
const addOp: Grammar<(a: Int, b: Int) => Int> = choice(
  L.token("plus").map((_) => (a: Int, b: Int): Int => a + b),
  L.token("minus").map((_) => (a: Int, b: Int): Int => a - b));
const mulOp: Grammar<(a: Int, b: Int) => Int> = choice(
  L.token("star").map((_) => (a: Int, b: Int): Int => a * b),
  L.token("slash").map((_) => (a: Int, b: Int): Int => b.nonZero().map((n) => a / n).orElse(0)));
const expr: Grammar<Int> = recursive((expr) => chainLeft(chainLeft(
  recursive((atom) => choice(num, enclosed(L.token("open"), expr, L.token("close")), L.token("minus").then(atom, (_, v) => -v))),
  mulOp), addOp));
const run = (s: string): string => match(expr.parse(s), { ok: (v) => `${v.value}`, err: (e) => `at ${e.error.line}.${e.error.column}` });
export const main: Main = Do(function* () {
  yield* print(run("9"));
  yield* print(run("8 / 3 + 10 / 5 / 5 + 0 - -3"));
  yield* print(run("(5 / 5 / 1 * 7 * -1)"));
  yield* print(run("9 / 1 + 8 / (6 + 9) + 6 / -9 / 2"));
  yield* print(run("-5 * 11 - 2 / 11 - 8 / 11 * 8"));
  yield* print(run("7 - -10 * -11 * -10 - 12"));
  return yield* print(run("4 $"));
});
