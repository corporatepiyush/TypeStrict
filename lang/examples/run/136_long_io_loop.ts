const loop = (i: Int, total: Int): IO<Int> => i === 0 ? pure(total) : pure(total + i).andThen((t) => loop(i - 1, t));
export const main: Main = loop(20000000, 0).andThen((t) => print(t.show()));
