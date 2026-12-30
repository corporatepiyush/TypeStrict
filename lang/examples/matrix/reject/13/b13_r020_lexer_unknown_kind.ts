// expect: expected `"a"`, but this is `"b"`
const L = lexer({ a: "a" });
const g: Grammar<Lexeme<"a">> = L.token("b");
export const main: Main = print(match(g.parse("a"), { ok: (_) => "ok", err: (_) => "err" }));
