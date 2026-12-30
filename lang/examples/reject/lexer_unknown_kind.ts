// expect: these two can never be equal
const l = lexer({ name: "a", space: skip(" ") });
export const main: Main = print(match(l.tokens("a"), { ok: (o) => text(o.value.count((t) => t.kind === "space") > 0), err: () => "no" }));
