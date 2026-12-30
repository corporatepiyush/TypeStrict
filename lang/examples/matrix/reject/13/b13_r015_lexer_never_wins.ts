// expect: the rule `kw` never matches: the rules before it take everything it could
const L = lexer({ name: "[a-z]+", kw: "let" });
export const main: Main = print(match(L.tokens("a"), { ok: (_) => "ok", err: (_) => "err" }));
