const words = "the cat sat on the mat the end".split(" ");
const counts = words.fold(dict<string, Int>(), (d, w) => d.set(w, d.get(w).orElse(0) + 1));
export const main: Main = print(join(counts.keys().map((k) => k + "=" + counts.get(k).orElse(0).show()), " "), counts.size().show());
