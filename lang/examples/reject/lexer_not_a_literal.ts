// expect: a rule's pattern is a literal
const p = "a";
const l = lexer({ name: p });
export const main: Main = print(match(l.tokens("a"), { ok: () => "ok", err: () => "no" }));
