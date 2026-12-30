// expect: the rule `space` can match nothing
const l = lexer({ name: "a", space: skip(" *") });
export const main: Main = print(match(l.tokens("a"), { ok: () => "ok", err: () => "no" }));
