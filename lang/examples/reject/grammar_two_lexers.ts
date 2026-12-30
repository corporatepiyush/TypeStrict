// expect: the tokens of one grammar come from one lexer
const L = lexer({ num: "[0-9]+", plus: "\\+", open: "\\(", close: "\\)" });
const num = L.token("num").map((t) => t.text);
const M = lexer({ x: "x" });
const g = num.then(M.token("x"), (a, _) => a);
export const main: Main = print(match(g.parse("1"), { ok: () => "ok", err: () => "no" }));
