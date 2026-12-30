// expect: a lexer takes the longest match: lazy repetition (`*?`) has no meaning here
const L = lexer({ a: "x+?" });
export const main: Main = print(match(L.tokens("a"), { ok: (_) => "ok", err: (_) => "err" }));
