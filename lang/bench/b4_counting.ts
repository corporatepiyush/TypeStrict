const keys = range(0, 40000).map((i) => i * 31 % 1009);
const counts = keys.fold(dict<Int, Int>(), (d, k) => d.set(k, d.get(k).orElse(0) + 1));
export const main: Main = print(counts.size().show(), counts.get(7).orElse(0).show());
