// expect: it is not clear where the first part of this sequence ends
const L = lexer({ num: "[0-9]+", plus: "\\+", open: "\\(", close: "\\)" });
const num = L.token("num").map((t) => t.text);
const g = many(num).then(num, (a, _) => a);
export const main: Main = print(match(g.parse("1"), { ok: () => "ok", err: () => "no" }));
