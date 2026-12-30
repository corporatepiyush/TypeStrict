// expect: anchors and word boundaries
const l = lexer({ name: "^a" });
export const main: Main = print(match(l.tokens("a"), { ok: () => "ok", err: () => "no" }));
