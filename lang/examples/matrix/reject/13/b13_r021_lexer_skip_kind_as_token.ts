// expect: expected `"a"`, but this is `"s"`
const L = lexer({ a: "a", s: skip(" ") });
const g: Grammar<Lexeme> = L.token("s");
export const main: Main = print(match(g.parse("a"), { ok: (_) => "ok", err: (_) => "err" }));
