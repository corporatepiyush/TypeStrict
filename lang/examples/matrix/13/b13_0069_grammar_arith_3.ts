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
  yield* print(run("(6 - 3) + 7 - 3 / 6 - 1 - (7) - -10 / ((11))"));
  yield* print(run("-1 - -6 / 12 / 1 * 12 - 12"));
  yield* print(run("4 + 9 * 1 * 8 * 8 / 8 / (3) * (6 - 12) / (7)"));
  yield* print(run("1 - -2 + -11 - -1 * 12 * 9 + 2"));
  yield* print(run("7"));
  yield* print(run("8"));
  return yield* print(run("()"));
});
