// expect: `self` is used here before any token
const L = lexer({ num: "[0-9]+", plus: "\\+", open: "\\(", close: "\\)" });
const num = L.token("num").map((t) => t.text);
const g: Grammar<string> = recursive((self) => choice(self.then(L.token("plus"), (a, _) => a), num));
export const main: Main = print(match(g.parse("1"), { ok: () => "ok", err: () => "no" }));
