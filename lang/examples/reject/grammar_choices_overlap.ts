// expect: two choices here can both start with `num`
const L = lexer({ num: "[0-9]+", plus: "\\+", open: "\\(", close: "\\)" });
const num = L.token("num").map((t) => t.text);
const g = choice(num, num.then(L.token("plus"), (a, _) => a));
export const main: Main = print(match(g.parse("1"), { ok: () => "ok", err: () => "no" }));
