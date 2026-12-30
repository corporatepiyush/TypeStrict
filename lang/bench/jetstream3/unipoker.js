// JetStream 3.0 RexBench/UniPoker twin in standalone JavaScript.
"use strict";

const INITIAL_SEED = 49734321;
const HANDS_PER_ITERATION = 2000;
const ITERATIONS = 15;

let seed = INITIAL_SEED;
function nextRandom() {
  seed = ((seed + 0x7ed55d16) + (seed << 12)) & 0xffffffff;
  seed = ((seed ^ 0xc761c23c) ^ (seed >>> 19)) & 0xffffffff;
  seed = ((seed + 0x165667b1) + (seed << 5)) & 0xffffffff;
  seed = ((seed + 0xd3a2646c) ^ (seed << 9)) & 0xffffffff;
  seed = ((seed + 0xfd7046c5) + (seed << 3)) & 0xffffffff;
  seed = ((seed ^ 0xb55a4f09) ^ (seed >>> 16)) & 0xffffffff;
  return (seed >>> 0) / 0x100000000;
}

const NEW_DECK = [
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
];

const ROYAL_FLUSH = 0x900000;
const STRAIGHT_FLUSH = 0x800000;
const FOUR_OF_A_KIND = 0x700000;
const FULL_HOUSE = 0x600000;
const FLUSH = 0x500000;
const STRAIGHT = 0x400000;
const THREE_OF_A_KIND = 0x300000;
const TWO_PAIR = 0x200000;
const PAIR = 0x100000;

function cardRank(card) {
  const raw = card.codePointAt(0) & 0x0f;
  return raw === 1 ? 0x0f : raw;
}

function cardSuit(card) {
  return (card.codePointAt(0) >> 4) & 0x0f;
}

function seqRank(r) {
  return r >= 13 ? r - 1 : r;
}

function shuffleDeck() {
  const cards = NEW_DECK.slice(0);
  for (let index = 52; index !== 0;) {
    const randomIndex = Math.floor(nextRandom() * index);
    index--;
    const tmp = cards[index];
    cards[index] = cards[randomIndex];
    cards[randomIndex] = tmp;
  }
  return cards;
}

function scoreHand(cards) {
  cards.sort((a, b) => cardRank(b) - cardRank(a));
  const r0 = cardRank(cards[0]);
  const r1 = cardRank(cards[1]);
  const r2 = cardRank(cards[2]);
  const r3 = cardRank(cards[3]);
  const r4 = cardRank(cards[4]);

  const s0 = cardSuit(cards[0]);
  const s1 = cardSuit(cards[1]);
  const s2 = cardSuit(cards[2]);
  const s3 = cardSuit(cards[3]);
  const s4 = cardSuit(cards[4]);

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

  const topTwo = (r0 << 16) | (r1 << 12);

  if (isFlush) {
    return (isStraight ? (isRoyal ? ROYAL_FLUSH : STRAIGHT_FLUSH) : FLUSH) | topTwo;
  }
  if (isStraight) {
    return STRAIGHT | topTwo;
  }
  if (r0 === r3 || r1 === r4) {
    return FOUR_OF_A_KIND | r0;
  }
  if (r0 === r2 && r3 === r4) {
    return FULL_HOUSE | (r0 << 16) | (r0 << 12) | (r0 << 8) | (r3 << 4) | r3;
  }
  if (r0 === r1 && r2 === r4) {
    return FULL_HOUSE | (r2 << 16) | (r2 << 12) | (r2 << 8) | (r0 << 4) | r0;
  }
  if (r0 === r2) {
    return THREE_OF_A_KIND | (r0 << 16) | (r0 << 12) | (r0 << 8) | (r3 << 4) | r4;
  }
  if (r1 === r3) {
    return THREE_OF_A_KIND | (r1 << 16) | (r1 << 12) | (r1 << 8) | (r0 << 4) | r4;
  }
  if (r2 === r4) {
    return THREE_OF_A_KIND | (r2 << 16) | (r2 << 12) | (r2 << 8) | (r0 << 4) | r1;
  }
  if (r0 === r1 && r2 === r3) {
    return TWO_PAIR | (r0 << 16) | (r0 << 12) | (r2 << 8) | (r2 << 4) | r4;
  }
  if (r0 === r1 && r3 === r4) {
    return TWO_PAIR | (r0 << 16) | (r0 << 12) | (r3 << 8) | (r3 << 4) | r2;
  }
  if (r1 === r2 && r3 === r4) {
    return TWO_PAIR | (r1 << 16) | (r1 << 12) | (r3 << 8) | (r3 << 4) | r0;
  }
  if (r0 === r1) {
    return PAIR | (r0 << 16) | (r0 << 12) | (r2 << 8) | (r3 << 4) | r4;
  }
  if (r1 === r2) {
    return PAIR | (r1 << 16) | (r1 << 12) | (r0 << 8) | (r3 << 4) | r4;
  }
  if (r2 === r3) {
    return PAIR | (r2 << 16) | (r2 << 12) | (r0 << 8) | (r1 << 4) | r4;
  }
  if (r3 === r4) {
    return PAIR | (r3 << 16) | (r3 << 12) | (r0 << 8) | (r1 << 4) | r2;
  }
  return (r0 << 16) | (r1 << 12) | (r2 << 8) | (r3 << 4) | r4;
}

const players = [
  { wins: 0, counts: new Array(10).fill(0) },
  { wins: 0, counts: new Array(10).fill(0) },
  { wins: 0, counts: new Array(10).fill(0) },
  { wins: 0, counts: new Array(10).fill(0) },
];

for (let iter = 0; iter < ITERATIONS; iter++) {
  seed = INITIAL_SEED;
  for (let h = 0; h < HANDS_PER_ITERATION; h++) {
    const deck = shuffleDeck();
    const ranks = [0, 0, 0, 0];
    let highest = 0;
    for (let p = 0; p < 4; p++) {
      const hand = [deck[p], deck[p + 4], deck[p + 8], deck[p + 12], deck[p + 16]];
      const r = scoreHand(hand);
      ranks[p] = r;
      players[p].counts[r >> 20]++;
      if (r > highest) highest = r;
    }
    for (let p = 0; p < 4; p++) {
      if (ranks[p] === highest) players[p].wins++;
    }
  }
}

const EXPECTED_WINS = [501, 504, 512, 483];
const EXPECTED_COUNTS = [
  [1005, 850, 84, 42, 12, 3, 4, 0, 0, 0],
  [1003, 830, 98, 51, 10, 3, 4, 1, 0, 0],
  [1010, 831, 92, 51, 9, 4, 3, 0, 0, 0],
  [1011, 837, 92, 48, 7, 4, 1, 0, 0, 0],
];

let valid = true;
for (let p = 0; p < 4; p++) {
  if (players[p].wins !== EXPECTED_WINS[p] * ITERATIONS) valid = false;
  for (let k = 0; k < 10; k++) {
    if (players[p].counts[k] !== EXPECTED_COUNTS[p][k] * ITERATIONS) valid = false;
  }
}

const summary = players
  .map((p, idx) => `P${idx + 1}:${p.wins}[${p.counts.join(",")}]`)
  .join(" ");
console.log(`${summary} valid=${valid}`);
