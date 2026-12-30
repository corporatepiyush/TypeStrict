const step = (i: Int, total: Int): IO<Int> => pure(total + i).andThen((t) => pure(t + 1)).map((t) => t - 1);
const loop = (i: Int, total: Int): IO<Int> => i === 0 ? pure(total) : step(i, total).andThen((t) => loop(i - 1, t));
export const main: Main = loop(200000, 0).andThen((t) => print(t.show()));
