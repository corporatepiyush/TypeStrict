// expect: the rule `b` never matches: the rules before it take everything it could
const L = lexer({ a: "x", b: "x" });
export const main: Main = print(match(L.tokens("a"), { ok: (_) => "ok", err: (_) => "err" }));
