// expect: Service<"d", NonZero
const divisor = service<NonZero, "d">("d");
const work = divisor.use.andThen((d) => print((100 / d).show()));
const loose: Service<"d", Int> = divisor;
export const main: Main = loose.provide(0, work);
