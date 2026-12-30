// expect: the compiler checks a grammar it can see
const L = lexer({ num: "[0-9]+", plus: "\\+", open: "\\(", close: "\\)" });
const num = L.token("num").map((t) => t.text);
const pick = (b: boolean): Grammar<string> => b ? num : num;
const g = pick(true);
export const main: Main = print(match(g.parse("1"), { ok: () => "ok", err: () => "no" }));
