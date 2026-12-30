// Arithmetic: split into tokens, parse by precedence (mutual recursion), evaluate.
type Token = { tag: "num"; value: Int } | { tag: "op"; symbol: string };
type Expr = { tag: "lit"; value: Int } | { tag: "bin"; symbol: string; left: Expr; right: Expr };
type Parsed = { expr: Expr; rest: List<Token> };

const lex = (source: string): List<Token> =>
  source.split(" ").map((word): Token =>
    match(word.parseInt(), { some: (n): Token => ({ tag: "num", value: n.value }), none: (): Token => ({ tag: "op", symbol: word }) }));

const isOp = (tokens: List<Token>, symbol: string): boolean =>
  match(tokens.get(0), {
    none: () => false,
    some: (t) => match(t.value, { num: () => false, op: (o) => o.symbol === symbol }),
  });

const atom = (tokens: List<Token>): Parsed => {
  const missing: Parsed = { expr: { tag: "lit", value: 0 }, rest: tokens };
  return match(tokens.get(0), {
    none: () => missing,
    some: (t) => match(t.value, {
      num: (n): Parsed => ({ expr: { tag: "lit", value: n.value }, rest: tokens.drop(1) }),
      op: (): Parsed => {
        const inner = sum_(tokens.drop(1));
        return { expr: inner.expr, rest: inner.rest.drop(1) };
      },
    }),
  });
};
const product = (tokens: List<Token>): Parsed => productTail(atom(tokens));
const productTail = (p: Parsed): Parsed => isOp(p.rest, "*") ? productTail(join_("*", p, atom(p.rest.drop(1)))) : p;
const sum_ = (tokens: List<Token>): Parsed => sumTail(product(tokens));
const sumTail = (p: Parsed): Parsed => isOp(p.rest, "+") ? sumTail(join_("+", p, product(p.rest.drop(1))))
  : isOp(p.rest, "-") ? sumTail(join_("-", p, product(p.rest.drop(1)))) : p;
const join_ = (symbol: string, a: Parsed, b: Parsed): Parsed => ({ expr: { tag: "bin", symbol: symbol, left: a.expr, right: b.expr }, rest: b.rest });

const evaluate = (e: Expr): Total<Int> => match(e, {
  lit: (l) => l.value,
  bin: (b) => b.symbol === "+" ? evaluate(b.left) + evaluate(b.right)
    : b.symbol === "-" ? evaluate(b.left) - evaluate(b.right) : evaluate(b.left) * evaluate(b.right),
});

const run = (source: string): string => `${source} = ${evaluate(sum_(lex(source)).expr).show()}`;
export const main: Main = forEach(list("1 + 2 * 3", "( 1 + 2 ) * 3", "10 - 4 - 3", "2 * ( 3 + 4 ) * 5"), (s) => print(run(s))).map(() => unit);
