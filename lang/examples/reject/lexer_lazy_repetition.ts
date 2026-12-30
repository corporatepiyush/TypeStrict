// expect: a lexer takes the longest match
const l = lexer({ name: "a+?" });
export const main: Main = print(match(l.tokens("a"), { ok: () => "ok", err: () => "no" }));
