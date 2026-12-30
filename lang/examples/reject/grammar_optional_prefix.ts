// expect: both parts can start with `num`
const L = lexer({ num: "[0-9]+", plus: "\\+", open: "\\(", close: "\\)" });
const num = L.token("num").map((t) => t.text);
const g = optional(num).then(num, (_, b) => b);
export const main: Main = print(match(g.parse("1"), { ok: () => "ok", err: () => "no" }));
