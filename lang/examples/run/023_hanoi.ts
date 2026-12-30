const moves = (n: Int, from: string, to: string, via: string): List<string> =>
  n === 0 ? list<string>() : moves(n - 1, from, via, to).append(from + to).concat(moves(n - 1, via, to, from));
const all = moves(4, "A", "C", "B");
export const main: Main = print(all.len().show(), join(all, " "));
