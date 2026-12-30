// JetStream 3.0 RexBench/UniPoker: 52-card Unicode playing-card deck,
// exact JetStream deterministic Jenkins 32-bit PRNG Fisher-Yates shuffle,
// 5-card hand sorting & bit-packed scoring (Royal Flush .. High Card),
// 4-player rounds, and exact win / hand-type counts validated against expected.js.

type U32 = Integer<"u32">;

type PlayerState = {
  readonly wins: Int;
  readonly counts: List<Int>;
};

type ShuffleOut = {
  readonly cards: List<string>;
  readonly seed: U32;
};

type GameState = {
  readonly players: List<PlayerState>;
  readonly seed: U32;
};

const initialSeed: U32 = 49734321;
const handsPerIteration = 2000;
const iterations = 15;

// Official 52-card Unicode deck in exact CardDeck._newDeck order:
// Spades (1F0A*), Hearts (1F0B*), Clubs (1F0D*), Diamonds (1F0C*).
const newDeck: List<string> = list(
  // Spades
  "\u{1f0a1}", "\u{1f0a2}", "\u{1f0a3}", "\u{1f0a4}", "\u{1f0a5}",
  "\u{1f0a6}", "\u{1f0a7}", "\u{1f0a8}", "\u{1f0a9}", "\u{1f0aa}",
  "\u{1f0ab}", "\u{1f0ad}", "\u{1f0ae}",
  // Hearts
  "\u{1f0b1}", "\u{1f0b2}", "\u{1f0b3}", "\u{1f0b4}", "\u{1f0b5}",
  "\u{1f0b6}", "\u{1f0b7}", "\u{1f0b8}", "\u{1f0b9}", "\u{1f0ba}",
  "\u{1f0bb}", "\u{1f0bd}", "\u{1f0be}",
  // Clubs
  "\u{1f0d1}", "\u{1f0d2}", "\u{1f0d3}", "\u{1f0d4}", "\u{1f0d5}",
  "\u{1f0d6}", "\u{1f0d7}", "\u{1f0d8}", "\u{1f0d9}", "\u{1f0da}",
  "\u{1f0db}", "\u{1f0dd}", "\u{1f0de}",
  // Diamonds
  "\u{1f0c1}", "\u{1f0c2}", "\u{1f0c3}", "\u{1f0c4}", "\u{1f0c5}",
  "\u{1f0c6}", "\u{1f0c7}", "\u{1f0c8}", "\u{1f0c9}", "\u{1f0ca}",
  "\u{1f0cb}", "\u{1f0cd}", "\u{1f0ce}",
);

const royalFlushRank = 0x900000;
const straightFlushRank = 0x800000;
const fourOfAKindRank = 0x700000;
const fullHouseRank = 0x600000;
const flushRank = 0x500000;
const straightRank = 0x400000;
const threeOfAKindRank = 0x300000;
const twoPairRank = 0x200000;
const pairRank = 0x100000;

// Exact Robert Jenkins 32-bit PRNG from JetStreamDriver.js.
const nextSeed = (seed: U32): U32 => {
  const s1 = seed.addWrapping(0x7ed55d16).addWrapping(seed.shiftLeft(12));
  const s2 = s1.xor(0xc761c23c).xor(s1.shiftRight(19));
  const s3 = s2.addWrapping(0x165667b1).addWrapping(s2.shiftLeft(5));
  const s4 = s3.addWrapping(0xd3a2646c).xor(s3.shiftLeft(9));
  const s5 = s4.addWrapping(0xfd7046c5).addWrapping(s4.shiftLeft(3));
  return s5.xor(0xb55a4f09).xor(s5.shiftRight(16));
};

const shuffleLoop = (cards: List<string>, index: Int, seed: U32): ShuffleOut => {
  const s = nextSeed(seed);
  const randomIndex = (s.widen() * index).shiftRight(32);
  const nextIndex = index - 1;
  return index === 0
    ? { cards: cards, seed: seed }
    : shuffleLoop(cards.swap(nextIndex, randomIndex), nextIndex, s);
};

// Decode low 12 bits of U+1F0A1..U+1F0DE directly from its 4-byte UTF-8 representation.
const cardCodeLow = (card: string): Int => {
  const bs = utf8(card);
  const b2 = bs.at(2).orElse(0);
  const b3 = bs.at(3).orElse(0);
  return b2.and(0x3f).shiftLeft(6).or(b3.and(0x3f));
};

const cardRank = (card: string): Int => {
  const raw = cardCodeLow(card).and(0x0f);
  return raw === 1 ? 0x0f : raw;
};

const cardSuit = (card: string): Int => cardCodeLow(card).shiftRight(4);

const seqRank = (r: Int): Int => r >= 13 ? r - 1 : r;

const cardDescOrd: Ord<string> = {
  equals: (a, b) => cardRank(a) === cardRank(b),
  compare: (a, b) => {
    const ra = cardRank(a);
    const rb = cardRank(b);
    return ra > rb ? { tag: "less" } : ra < rb ? { tag: "greater" } : { tag: "equal" };
  },
};

const scoreSorted = (cards: List<string>): Int => {
  const c0 = cards.at(0);
  const c1 = cards.at(1);
  const c2 = cards.at(2);
  const c3 = cards.at(3);
  const c4 = cards.at(4);

  const r0 = cardRank(c0);
  const r1 = cardRank(c1);
  const r2 = cardRank(c2);
  const r3 = cardRank(c3);
  const r4 = cardRank(c4);

  const s0 = cardSuit(c0);
  const s1 = cardSuit(c1);
  const s2 = cardSuit(c2);
  const s3 = cardSuit(c3);
  const s4 = cardSuit(c4);

  const isFlush = s0 === s1 && s1 === s2 && s2 === s3 && s3 === s4;
  const q0 = seqRank(r0);
  const q1 = seqRank(r1);
  const q2 = seqRank(r2);
  const q3 = seqRank(r3);
  const q4 = seqRank(r4);
  const isNormalStraight = q0 - 1 === q1 && q1 - 1 === q2 && q2 - 1 === q3 && q3 - 1 === q4;
  const isWheel = r0 === 15 && r1 === 5 && r2 === 4 && r3 === 3 && r4 === 2;
  const isStraight = isNormalStraight || isWheel;
  const isRoyal = r0 === 15 && r1 === 14 && r2 === 13 && r3 === 11 && r4 === 10;

  const topTwo = r0.shiftLeft(16).or(r1.shiftLeft(12));

  return isFlush
    ? (isStraight
        ? (isRoyal ? royalFlushRank : straightFlushRank)
        : flushRank).or(topTwo)
    : isStraight
      ? straightRank.or(topTwo)
    : (r0 === r3 || r1 === r4)
      ? fourOfAKindRank.or(r0)
    : (r0 === r2 && r3 === r4)
      ? fullHouseRank.or(r0.shiftLeft(16)).or(r0.shiftLeft(12)).or(r0.shiftLeft(8)).or(r3.shiftLeft(4)).or(r3)
    : (r0 === r1 && r2 === r4)
      ? fullHouseRank.or(r2.shiftLeft(16)).or(r2.shiftLeft(12)).or(r2.shiftLeft(8)).or(r0.shiftLeft(4)).or(r0)
    : (r0 === r2)
      ? threeOfAKindRank.or(r0.shiftLeft(16)).or(r0.shiftLeft(12)).or(r0.shiftLeft(8)).or(r3.shiftLeft(4)).or(r4)
    : (r1 === r3)
      ? threeOfAKindRank.or(r1.shiftLeft(16)).or(r1.shiftLeft(12)).or(r1.shiftLeft(8)).or(r0.shiftLeft(4)).or(r4)
    : (r2 === r4)
      ? threeOfAKindRank.or(r2.shiftLeft(16)).or(r2.shiftLeft(12)).or(r2.shiftLeft(8)).or(r0.shiftLeft(4)).or(r1)
    : (r0 === r1 && r2 === r3)
      ? twoPairRank.or(r0.shiftLeft(16)).or(r0.shiftLeft(12)).or(r2.shiftLeft(8)).or(r2.shiftLeft(4)).or(r4)
    : (r0 === r1 && r3 === r4)
      ? twoPairRank.or(r0.shiftLeft(16)).or(r0.shiftLeft(12)).or(r3.shiftLeft(8)).or(r3.shiftLeft(4)).or(r2)
    : (r1 === r2 && r3 === r4)
      ? twoPairRank.or(r1.shiftLeft(16)).or(r1.shiftLeft(12)).or(r3.shiftLeft(8)).or(r3.shiftLeft(4)).or(r0)
    : (r0 === r1)
      ? pairRank.or(r0.shiftLeft(16)).or(r0.shiftLeft(12)).or(r2.shiftLeft(8)).or(r3.shiftLeft(4)).or(r4)
    : (r1 === r2)
      ? pairRank.or(r1.shiftLeft(16)).or(r1.shiftLeft(12)).or(r0.shiftLeft(8)).or(r3.shiftLeft(4)).or(r4)
    : (r2 === r3)
      ? pairRank.or(r2.shiftLeft(16)).or(r2.shiftLeft(12)).or(r0.shiftLeft(8)).or(r1.shiftLeft(4)).or(r4)
    : (r3 === r4)
      ? pairRank.or(r3.shiftLeft(16)).or(r3.shiftLeft(12)).or(r0.shiftLeft(8)).or(r1.shiftLeft(4)).or(r2)
    : r0.shiftLeft(16).or(r1.shiftLeft(12)).or(r2.shiftLeft(8)).or(r3.shiftLeft(4)).or(r4);
};

const scoreHand = (hand: List<string>): Int => scoreSorted(hand.sortBy(cardDescOrd));

const dealPlayerHand = (deck: List<string>, p: Int): List<string> =>
  list(deck.at(p), deck.at(p + 4), deck.at(p + 8), deck.at(p + 12), deck.at(p + 16));

const updatePlayer = (p: PlayerState, rank: Int, highest: Int): PlayerState => {
  const handType = rank.shiftRight(20);
  const nextCounts = p.counts.update(handType, (c) => c + 1);
  return { wins: rank === highest ? p.wins + 1 : p.wins, counts: nextCounts };
};

const max2 = (a: Int, b: Int): Int => a > b ? a : b;

const playOneHand = (st: GameState): GameState => {
  const shuffled = shuffleLoop(newDeck, 52, st.seed);
  const deck = shuffled.cards;
  const rank0 = scoreHand(dealPlayerHand(deck, 0));
  const rank1 = scoreHand(dealPlayerHand(deck, 1));
  const rank2 = scoreHand(dealPlayerHand(deck, 2));
  const rank3 = scoreHand(dealPlayerHand(deck, 3));
  const highest = max2(max2(rank0, rank1), max2(rank2, rank3));
  const nextPlayers = list(
    updatePlayer(st.players.at(0), rank0, highest),
    updatePlayer(st.players.at(1), rank1, highest),
    updatePlayer(st.players.at(2), rank2, highest),
    updatePlayer(st.players.at(3), rank3, highest),
  );
  return { players: nextPlayers, seed: shuffled.seed };
};

const playHandsLoop = (left: Int, st: GameState): GameState =>
  left <= 0 ? st : playHandsLoop(left - 1, playOneHand(st));

// JetStreamDriver resets Math.random seed before each iteration.
const runIterations = (left: Int, players: List<PlayerState>): List<PlayerState> =>
  left <= 0
    ? players
    : runIterations(left - 1, playHandsLoop(handsPerIteration, { players: players, seed: initialSeed }).players);

const emptyPlayer = (): PlayerState => ({ wins: 0, counts: filled(10, 0) });

// Official per-iteration expectations from JetStream 3.0 RexBench/UniPoker/expected.js (scaled by iterations).
const expectedWins = list(501, 504, 512, 483);
const expectedCounts: List<List<Int>> = list(
  list(1005, 850, 84, 42, 12, 3, 4, 0, 0, 0),
  list(1003, 830, 98, 51, 10, 3, 4, 1, 0, 0),
  list(1010, 831, 92, 51, 9, 4, 3, 0, 0, 0),
  list(1011, 837, 92, 48, 7, 4, 1, 0, 0, 0),
);

const validatePlayer = (p: PlayerState, idx: Int): boolean => {
  const expW = expectedWins.at(idx) * iterations;
  const expC = expectedCounts.at(idx);
  const countsOk = range(0, 10).all((k) => p.counts.at(k) === expC.at(k) * iterations);
  return p.wins === expW && countsOk;
};

const formatPlayer = (p: PlayerState, idx: Int): string =>
  `P${(idx + 1).show()}:${p.wins.show()}[${join(p.counts.map((c) => c.show()), ",")}]`;

const finalPlayers = runIterations(
  iterations,
  list(emptyPlayer(), emptyPlayer(), emptyPlayer(), emptyPlayer()),
);
const allValid = range(0, 4).all((idx) => validatePlayer(finalPlayers.at(idx), idx));
const summary = join(range(0, 4).map((idx) => formatPlayer(finalPlayers.at(idx), idx)), " ");

export const main: Main = print(`${summary} valid=${text(allValid)}`);
