// expect: this grammar can never finish
const L = lexer({ a: "a" });
const g: Grammar<string> = recursive((self) => L.token("a").then(self, (t, _) => t.text));
export const main: Main = print(match(g.parse("a"), { ok: () => "ok", err: () => "no" }));
