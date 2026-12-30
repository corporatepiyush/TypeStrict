// expect: what is repeated here can be empty, so the repetition would never end
const L = lexer({ n: "\\d+", c: ",", p: "\\+" });
const n: Grammar<Int> = L.token("n").map((t) => t.text.parseInt().orElse(0));
const g: Grammar<Int> = many(optional(n)).map((l) => l.len());
export const main: Main = print(match(g.parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(n.parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(L.token("c").parse("1"), { ok: (_) => "ok", err: (_) => "err" }), match(L.token("p").parse("1"), { ok: (_) => "ok", err: (_) => "err" }));
