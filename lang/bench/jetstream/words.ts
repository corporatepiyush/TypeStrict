// Word frequencies with the built-in ordered Dict (in the spirit of tag clouds).
const syllables = list("ka", "ro", "mi", "ta", "nu", "shi", "lo", "ve", "da", "zu");
const syllable = (n: Int): string => syllables.get(n % 10).orElse("");
const word = (i: Int): string => {
  const k = i * 7919 % 3001;
  return `${syllable(k)}${syllable(k / 10)}${syllable(k / 100)}`;
};
const count = (seen: Dict<string, Int>, i: Int): Dict<string, Int> => {
  const w = word(i);
  return i < 400000 ? count(seen.set(w, seen.get(w).orElse(0) + 1), i + 1) : seen;
};
const run = (): string => {
  const seen = count(dict<string, Int>(), 0);
  const top = seen.fold({ word: "", n: 0 }, (best, w, n) => best.n < n ? { word: w, n: n } : best);
  return `${seen.size().show()} ${top.word} ${top.n.show()} ${join(seen.keys().take(5), " ")}`;
};
export const main: Main = run();
