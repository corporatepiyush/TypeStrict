// expect: a `Ref<Int>` comes from the library; a record written by hand cannot stand in for it
const fake: Ref<Int> = { read: () => done(1), write: (v) => done(unit), update: (f) => done(unit) };
export const main: Main = atomically(fake.read()).andThen((v) => print(v.show()));
