const collect_ = (i: Int, acc: List<Int>, log: string): IO<string> => i <= 0
  ? pure(`${acc.len().show()} ${log}`)
  : pure(i).andThen((x) => collect_(x - 1, acc.append(x), log + "."));
const job = collect_(5, list<Int>(), "");
export const main: Main = job.andThen((a) => job.andThen((b) => print(a, "|", b)));
