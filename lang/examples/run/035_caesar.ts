const alphabet = "abcdefghijklmnopqrstuvwxyz".split("");
const index = alphabet.zip(range(0, 26)).fold(dict<string, Int>(), (d, p) => d.set(p.first, p.second));
const shift = (word: string, by: Int): string =>
  join(word.split("").map((ch) => index.get(ch).andThen((i) => alphabet.get((i + by) % 26)).orElse(ch)), "");
export const main: Main = print(shift("hello, world", 3), shift(shift("hello, world", 3), 23));
