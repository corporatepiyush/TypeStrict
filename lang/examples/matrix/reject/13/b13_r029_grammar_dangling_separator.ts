// expect: it is not clear where the first part of this sequence ends: it could go on with `c`, or the second part could begin there
const L = lexer({ n: "\\d+", c: ",", p: "\\+" });
const n: Grammar<Int> = L.token("n").map((t) => t.text.parseInt().orElse(0));
const g: Grammar<Int> = sepBy(n, L.token("c")).then(L.token("c"), (a, _) => a.len());
export const main: Main = print(match(g.parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(n.parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(L.token("c").parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(L.token("p").parse("1"), { ok: (_) => "ok", err: (_) => "err" }));
