// expect: only plain data may leave a scope
export const main: Main = scoped((s) => pure(some(s))).map((_) => unit);
