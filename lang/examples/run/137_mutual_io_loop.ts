const ping = (i: Int, seen: List<Int>): IO<Int> => i <= 0 ? pure(seen.len()) : pure(i).andThen((x) => pong(x - 1, seen.append(x)));
const pong = (i: Int, seen: List<Int>): IO<Int> => i <= 0 ? pure(seen.len()) : pure(i).andThen((x) => ping(x - 1, seen));
const job = ping(2001, list<Int>());
export const main: Main = job.andThen((a) => job.andThen((b) => print(a.show(), b.show())));
