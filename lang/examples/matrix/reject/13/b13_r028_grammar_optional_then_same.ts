// expect: the first part of this sequence may be empty, and both parts can start with `n`: which of them is reading it is not clear
const L = lexer({ n: "\\d+", c: ",", p: "\\+" });
const n: Grammar<Int> = L.token("n").map((t) => t.text.parseInt().orElse(0));
const g: Grammar<Int> = optional(n).then(n, (_, b) => b);
export const main: Main = print(match(g.parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(n.parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(L.token("c").parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(L.token("p").parse("1"), { ok: (_) => "ok", err: (_) => "err" }));
