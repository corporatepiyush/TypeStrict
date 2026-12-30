// expect: the rule `a` can match nothing, so the lexer would never fail
const L = lexer({ a: "a*" });
export const main: Main = print(match(L.tokens("a"), { ok: (_) => "ok", err: (_) => "err" }));
