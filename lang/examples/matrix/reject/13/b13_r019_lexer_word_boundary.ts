// expect: anchors and word boundaries (`^`, `$`, `\b`) have no meaning in a lexer rule
const L = lexer({ a: "\\bx" });
export const main: Main = print(match(L.tokens("a"), { ok: (_) => "ok", err: (_) => "err" }));
