// JetStream 3.0: combined bitops benchmarks
// (bitops-bitwise-and, bitops-bits-in-byte, bitops-3bit-bits-in-byte).

const bitwiseAndLoop = (limit: Int, i: Int, acc: Int): Int =>
  i < limit ? bitwiseAndLoop(limit, i + 1, acc.and(i)) : acc;

const runBitwiseAnd = (): Int => bitwiseAndLoop(600000, 0, 4294967296);

const bitsInByteLoop = (b: Int, m: Int, c: Int): Int =>
  m < 0x100
    ? bitsInByteLoop(b, m.shiftLeft(1), b.and(m) !== 0 ? c + 1 : c)
    : c;

const bitsInByte = (b: Int): Int => bitsInByteLoop(b, 1, 0);

const bitsInByteInner = (y: Int, sum: Int): Int =>
  y < 256 ? bitsInByteInner(y + 1, sum + bitsInByte(y)) : sum;

const bitsInByteOuter = (x: Int, sum: Int): Int =>
  x < 350 ? bitsInByteOuter(x + 1, bitsInByteInner(0, sum)) : sum;

const runBitsInByte = (): Int => bitsInByteOuter(0, 0);

const bi3b: Int = 0xe994;

const fast3BitLookup = (b: Int): Int => {
  const c1 = bi3b.shiftRight(b.shiftLeft(1).and(14)).and(3);
  const c2 = bi3b.shiftRight(b.shiftRight(2).and(14)).and(3);
  const c3 = bi3b.shiftRight(b.shiftRight(5).and(6)).and(3);
  return c1 + c2 + c3;
};

const fast3Inner = (y: Int, sum: Int): Int =>
  y < 256 ? fast3Inner(y + 1, sum + fast3BitLookup(y)) : sum;

const fast3Outer = (x: Int, sum: Int): Int =>
  x < 500 ? fast3Outer(x + 1, fast3Inner(0, sum)) : sum;

const runFast3Bit = (): Int => fast3Outer(0, 0);

type Totals = { readonly andSum: Int; readonly bitsSum: Int; readonly fast3Sum: Int; readonly valid: boolean };

const stepBench = (acc: Totals): Totals => {
  const a = runBitwiseAnd();
  const b = runBitsInByte();
  const c = runFast3Bit();
  const valid = acc.valid && a === 0 && b === 358400 && c === 512000;
  return { andSum: acc.andSum + a, bitsSum: acc.bitsSum + b, fast3Sum: acc.fast3Sum + c, valid: valid };
};

const bench = (iters: Int, acc: Totals): Totals =>
  iters <= 0 ? acc : bench(iters - 1, stepBench(acc));

const res = bench(200, { andSum: 0, bitsSum: 0, fast3Sum: 0, valid: true });
export const main: Main = print(res.andSum, res.bitsSum, res.fast3Sum, res.valid);
