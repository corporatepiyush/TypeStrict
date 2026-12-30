// expect: can be empty, so the repetition would never end
const L = lexer({ num: "[0-9]+", plus: "\\+", open: "\\(", close: "\\)" });
const num = L.token("num").map((t) => t.text);
const g = many(optional(num));
export const main: Main = print(match(g.parse("1"), { ok: () => "ok", err: () => "no" }));
