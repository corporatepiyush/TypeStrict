type T = { left: Option<T>; key: Int };
const f = (o: Option<Int>): T => match(o, { some: (s) => ({ key: s.value, left: none() }), none: () => ({ key: 0, left: none() }) });
export const main: Main = print(show(f(some(2))), show(f(none())));
