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
  yield* print(run("-4 - 0 + 10 - 10 / 1 / 12 / (-6 + 11)"));
  yield* print(run("-0 * 10 * 8 / (3 + 2) * 4"));
  yield* print(run("(3 - 7 / 4) - 5 / 3 / 10 - 5 / -11 + 8 - 8"));
  yield* print(run("(5) / 11 * 0 / -12 / 11 - 1 * -3 * 5 - 9"));
  yield* print(run("10 + 11"));
  yield* print(run("8"));
  return yield* print(run("1 2"));
});
