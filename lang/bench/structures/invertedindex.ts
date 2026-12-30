// An inverted index: for each word, the documents that hold it; queries intersect them.
import { word } from "./lib/words";
import { next, pick, mix } from "./lib/drive";
type Index = Dict<string, List<Int>>;
const post = (index: Index, term: string, doc: Int): Index => {
  const docs = index.get(term).orElse(list<Int>());
  const seen = docs.last().map((d) => d === doc).orElse(false);
  return seen ? index : index.set(term, docs.append(doc));
};
type Built = { index: Index; seed: Int };
const document = (b: Built, doc: Int, left: Int): Built => {
  const seed = next(b.seed);
  // small word numbers are far more common than large ones
  const n = (pick(seed, 2000) * pick(next(seed), 100)).shiftRight(5);
  return left > 0 ? document({ index: post(b.index, word(n), doc), seed: next(seed) }, doc, left - 1) : b;
};
const all = (b: Built, doc: Int): Built => doc < 3000 ? all(document(b, doc, 40), doc + 1) : b;
const intersect = (a: List<Int>, b: List<Int>, i: Int, j: Int, out: List<Int>): List<Int> => match(a.get(i), {
  none: () => out,
  some: (x) => match(b.get(j), {
    none: () => out,
    some: (y) => x.value < y.value ? intersect(a, b, i + 1, j, out)
      : y.value < x.value ? intersect(a, b, i, j + 1, out)
      : intersect(a, b, i + 1, j + 1, out.append(x.value)),
  }),
});
const query = (index: Index, one: string, two: string): List<Int> =>
  intersect(index.get(one).orElse(list<Int>()), index.get(two).orElse(list<Int>()), 0, 0, list<Int>());
const ask = (index: Index, q: Int, hash: Int): Int => {
  const found = query(index, word(q % 300), word(q * 7 % 900));
  return q < 3000 ? ask(index, q + 1, mix(mix(hash, found.len()), found.fold(0, mix))) : hash;
};
const run = (): string => {
  const built = all({ index: dict<string, List<Int>>(), seed: 13 }, 0);
  const postings = built.index.fold(0, (t, _, docs) => t + docs.len());
  return `${built.index.size().show()} ${postings.show()} ${ask(built.index, 0, 0).show()}`;
};
export const main: Main = run();
