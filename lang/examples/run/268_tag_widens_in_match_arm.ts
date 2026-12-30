type E = { tag: "bad"; n: Int } | { tag: "other" };
const f = (o: Option<Int>): Result<Int, E> => match(o, { some: (s) => err({ tag: "bad", n: s.value }), none: () => ok(1) });
export const main: Main = print(show(f(some(2))), show(f(none())));
