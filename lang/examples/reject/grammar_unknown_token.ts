// expect: expected `KindsOf
const L = lexer({ num: "[0-9]+", plus: "\\+", open: "\\(", close: "\\)" });
const num = L.token("num").map((t) => t.text);
const g = L.token("minus");
export const main: Main = print(match(g.parse("1"), { ok: () => "ok", err: () => "no" }));
