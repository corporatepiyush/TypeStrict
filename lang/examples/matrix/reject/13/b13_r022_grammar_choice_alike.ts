// expect: two choices here can both start with `n`, so the next token cannot tell which to take
const L = lexer({ n: "\\d+", c: ",", p: "\\+" });
const n: Grammar<Int> = L.token("n").map((t) => t.text.parseInt().orElse(0));
const g: Grammar<Int> = choice(n, n);
export const main: Main = print(match(g.parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(n.parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(L.token("c").parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(L.token("p").parse("1"), { ok: (_) => "ok", err: (_) => "err" }));
