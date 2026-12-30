// expect: the rule `if_` never matches
const l = lexer({ name: "[a-z]+", if_: "if" });
export const main: Main = print(match(l.tokens("a"), { ok: () => "ok", err: () => "no" }));
