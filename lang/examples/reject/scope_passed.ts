// expect: can only be used as `s.fork(work)`
export const main: Main = scoped((s) => pure(list(s).len())).andThen((n) => print(n.show()));
