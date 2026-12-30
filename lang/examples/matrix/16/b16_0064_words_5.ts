type Count = { word: string; n: Int };
const tally = (d: Dict<string, Int>, line: string): Dict<string, Int> =>
  line.split(" ").filter((w) => w !== "").fold(d, (acc, w) => acc.set(w, acc.get(w).orElse(0) + 1));
const common: Ord<Count> = {
  equals: (a, b) => a.word === b.word,
  compare: (a, b) => a.n > b.n ? { tag: "less" } : a.n < b.n ? { tag: "greater" } : textOrd.compare(a.word, b.word),
};
const all = Do(function* () {
  yield* writing("in.txt", (f) => f.write("delta beta beta alpha beta alpha\ndelta é beta\nbeta alpha delta é\nalpha beta alpha\né delta\nGamma é\n"));
  const d = yield* foldLines("in.txt", dict<string, Int>(), tally);
  const top = d.keys().map((word) => ({ word, n: d.get(word).orElse(0) })).sortBy(common);
  const report = join(top.map((c) => `${c.word}=${c.n}`), ",");
  yield* writing("out.txt", (f) => f.write(report));
  const back = yield* reading("out.txt", (f) => f.readText());
  yield* print(back);
  return yield* print(d.fold(0, (t, _k, n) => t + n), d.size(), show(top.take(1).map((c) => c.word.toUpperCase())));
});
export const main: Main = all.recover((e) => print(e.tag));
