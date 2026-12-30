// Words made from syllables: the same list in every program that needs one.
const syllables = list("ka", "ro", "mi", "ta", "nu", "shi", "lo", "ve", "da", "zu", "pre", "an", "ter", "ing", "o", "s");
const syllable = (n: Int): string => syllables.get(n.and(15)).orElse("");
const spell = (n: Int): string => n < 16 ? syllable(n) : `${spell(n.shiftRight(4) - 1)}${syllable(n)}`;
export const word = (i: Int): string => spell(i * 7919 % 60013);
