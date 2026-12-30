// JetStream 3.0: combined nsieve benchmarks (access-nsieve & bitops-nsieve-bits).
type U32 = Integer<"u32">;

const zeroU32: U32 = 0;
const oneU32: U32 = 1;
const allOnesU32: U32 = 0xffffffff;

// ---- access-nsieve (boolean array Sieve of Eratosthenes) ----
const clearBool = (flags: List<boolean>, m: Int, step: Int, k: Int): List<boolean> =>
  k <= m ? clearBool(flags.set(k, false), m, step, k + step) : flags;

const sieveBoolLoop = (flags: List<boolean>, m: Int, i: Int, count: Int): Int =>
  i <= m
    ? (flags.at(i)
        ? sieveBoolLoop(clearBool(flags, m, i, i + i), m, i + 1, count + 1)
        : sieveBoolLoop(flags, m, i + 1, count))
    : count;

const nsieveBool = (m: Int): Int =>
  sieveBoolLoop(filled((m + 1).natural().orElse(0), true), m, 2, 0);

const runAccessNsieve = (): Int =>
  nsieveBool(20000) + nsieveBool(40000) + nsieveBool(80000);

// ---- bitops-nsieve-bits (packed 32-bit bitset Sieve of Eratosthenes) ----
const clearBit = (isPrime: List<U32>, m: Int, step: Int, j: Int): List<U32> => {
  const idx = j.shiftRight(5);
  const mask = oneU32.shiftLeft(j.and(31)).not();
  return j < m ? clearBit(isPrime.set(idx, isPrime.at(idx).and(mask)), m, step, j + step) : isPrime;
};

type BitsResult = { readonly words: List<U32>; readonly count: Int };

const sieveBitsLoop = (isPrime: List<U32>, m: Int, i: Int, count: Int): BitsResult =>
  i < m
    ? (isPrime.at(i.shiftRight(5)).and(oneU32.shiftLeft(i.and(31))) !== zeroU32
        ? sieveBitsLoop(clearBit(isPrime, m, i, i + i), m, i + 1, count + 1)
        : sieveBitsLoop(isPrime, m, i + 1, count))
    : { words: isPrime, count: count };

const sumSignedWords = (words: List<U32>, i: Int, n: Int, acc: Int): Int =>
  i < n ? sumSignedWords(words, i + 1, n, acc + words.at(i).toI32Wrapping().toInt()) : acc;

type BitSieveOut = { readonly count: Int; readonly wordSum: Int };

const runNsieveBits = (n: Int): BitSieveOut => {
  const m = (10000).shiftLeft(n);
  const size = (m + 31).shiftRight(5);
  const init = filled(size.natural().orElse(0), allOnesU32);
  const res = sieveBitsLoop(init, m, 2, 0);
  return { count: res.count, wordSum: sumSignedWords(res.words, 0, size, 0) };
};

type BenchAcc = {
  readonly byteTotal: Int;
  readonly bitsCount: Int;
  readonly bitsChecksum: Int;
  readonly valid: boolean;
};

const stepBench = (acc: BenchAcc): BenchAcc => {
  const b = runAccessNsieve();
  const s = runNsieveBits(4);
  const valid = acc.valid && b === 14302 && s.wordSum === -1286749544853;
  return {
    byteTotal: acc.byteTotal + b,
    bitsCount: s.count,
    bitsChecksum: s.wordSum,
    valid: valid,
  };
};

const bench = (iters: Int, acc: BenchAcc): BenchAcc =>
  iters <= 0 ? acc : bench(iters - 1, stepBench(acc));

const answer = bench(80, { byteTotal: 0, bitsCount: 0, bitsChecksum: 0, valid: true });
export const main: Main = print(answer.byteTotal, answer.bitsCount, answer.bitsChecksum, answer.valid);
