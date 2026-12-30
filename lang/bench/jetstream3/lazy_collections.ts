// JetStream 3.0 lazy-collections: lazy stream pipelines using TypeStrict Stream
// (countFrom, iterate, unfold, stream, map, filter with patience, take, takeWhile,
// drop, scan, zip, fold, find) with exact big-integer factorials, primes, windows,
// chunking, flattening, deduplication, and binary tree traversal.

type BigNum = List<Int>;
type FactState = { readonly n: Int; readonly val: BigNum };
type FibState = { readonly a: Int; readonly b: Int };
type ChunkIntAcc = { readonly buf: List<Int>; readonly ready: Option<List<Int>> };
type ChunkBigAcc = { readonly buf: List<BigNum>; readonly ready: Option<List<BigNum>> };
type UniqueIntAcc = { readonly seen: Dict<Int, boolean>; readonly emit: Option<Int> };
type UniqueStrAcc = { readonly seen: Dict<string, boolean>; readonly emit: Option<string> };
type FactorState = { readonly n: Int; readonly d: Int };
type FlatIntState = { readonly outer: List<List<Int>>; readonly i: Int; readonly j: Int };
type FlatBigState = { readonly outer: List<List<BigNum>>; readonly i: Int; readonly j: Int };

type BTree =
  | { readonly tag: "empty" }
  | { readonly tag: "node"; readonly value: Int; readonly left: BTree; readonly right: BTree };

const emptyTree: BTree = { tag: "empty" };
const leaf = (v: Int): BTree => ({ tag: "node", value: v, left: emptyTree, right: emptyTree });
const node = (v: Int, l: BTree, r: BTree): BTree => ({ tag: "node", value: v, left: l, right: r });
const leftNode = (v: Int, l: BTree): BTree => ({ tag: "node", value: v, left: l, right: emptyTree });

// Exact 26-node binary tree from JetStream 3.0 lazy-collections.js.
const binaryRoot: BTree = node(
  0,
  leftNode(
    1,
    node(
      2,
      node(
        4,
        leftNode(6, leaf(10)),
        leftNode(7, leftNode(3, leaf(25))),
      ),
      node(
        5,
        leaf(8),
        leftNode(9, leftNode(11, leaf(24))),
      ),
    ),
  ),
  leftNode(
    12,
    node(
      13,
      node(
        20,
        leftNode(15, leftNode(14, leftNode(22, leaf(23)))),
        leaf(21),
      ),
      node(
        19,
        leaf(16),
        leftNode(18, leaf(17)),
      ),
    ),
  ),
);

const modBase: NonZero = 1000000007;
const limbBase: NonZero = 1000000000;
const alphabet = "abcdefghijklmnopqrstuvwxyz";
const iterations = 25;

const divides = (d: Int, n: Int): boolean =>
  match(d.nonZero(), { some: (x) => n % x.value === 0, none: () => false });

const rangeStream = (lo: Int, hi: Int): Stream<Int, "finite"> =>
  hi < lo ? stream(list<Int>()) : countFrom(lo).take(hi - lo + 1);

const streamEvery = <T>(s: Stream<T, "finite">, pred: (x: T) => boolean): boolean =>
  match(s.find((x) => !pred(x)), { some: (_) => false, none: () => true });

// O(n) trial division over [2..n-1] matching JetStream 3.0 lazy-collections isPrime.
const isPrime = (n: Int): boolean =>
  n < 2 ? false : streamEvery(rangeStream(2, n - 1), (d) => !divides(d, n));

const factorsList = (n: Int): List<Int> =>
  n < 1 ? list<Int>() : rangeStream(1, n).filter((d) => divides(d, n)).toList();

// Exact arbitrary-precision multiplication by small Int (base 10^9 limbs, LSB first).
const bigMulLoop = (limbs: List<Int>, i: Int, m: Int, carry: Int, out: List<Int>): List<Int> => {
  const prod = i < limbs.len() ? limbs.at(i) * m + carry : 0;
  return i >= limbs.len()
    ? carry > 0 ? out.append(carry) : out
    : bigMulLoop(limbs, i + 1, m, prod / limbBase, out.append(prod % limbBase));
};
const bigMul = (limbs: List<Int>, m: Int): List<Int> => bigMulLoop(limbs, 0, m, 0, list<Int>());

const bigModLoop = (limbs: List<Int>, i: Int, acc: Int): Int =>
  i < 0 ? acc : bigModLoop(limbs, i - 1, (acc * limbBase + limbs.at(i)) % modBase);
const bigMod = (limbs: List<Int>): Int => bigModLoop(limbs, limbs.len() - 1, 0);

const chunkIntStep = (size: Int, st: ChunkIntAcc, x: Int): ChunkIntAcc => {
  const nextBuf = st.buf.append(x);
  return nextBuf.len() === size
    ? { buf: list<Int>(), ready: some(nextBuf) }
    : { buf: nextBuf, ready: none() };
};

const chunkEndlessInt = (s: Stream<Int, "endless">, size: Positive): Stream<List<Int>, "endless"> =>
  s.scan<ChunkIntAcc>({ buf: list<Int>(), ready: none() }, (st, x) => chunkIntStep(size, st, x))
    .filter((st) => match(st.ready, { some: (_) => true, none: () => false }), size)
    .map((st) => st.ready.orElse(list<Int>()));

const chunkBigStep = (size: Int, st: ChunkBigAcc, x: BigNum): ChunkBigAcc => {
  const nextBuf = st.buf.append(x);
  return nextBuf.len() === size
    ? { buf: list<BigNum>(), ready: some(nextBuf) }
    : { buf: nextBuf, ready: none() };
};

const chunkEndlessBig = (s: Stream<BigNum, "endless">, size: Positive): Stream<List<BigNum>, "endless"> =>
  s.scan<ChunkBigAcc>({ buf: list<BigNum>(), ready: none() }, (st, x) => chunkBigStep(size, st, x))
    .filter((st) => match(st.ready, { some: (_) => true, none: () => false }), size)
    .map((st) => st.ready.orElse(list<BigNum>()));

const flatIntStep = (st: FlatIntState): Option<{ readonly item: Int; readonly next: FlatIntState }> =>
  st.i >= st.outer.len()
    ? none()
    : st.j >= st.outer.at(st.i).len()
      ? flatIntStep({ outer: st.outer, i: st.i + 1, j: 0 })
      : some({
          item: st.outer.at(st.i).at(st.j),
          next: { outer: st.outer, i: st.i, j: st.j + 1 },
        });

const flattenIntChunks = (chunks: List<List<Int>>, limit: Int): Stream<Int, "finite"> =>
  unfold<FlatIntState, Int>({ outer: chunks, i: 0, j: 0 }, flatIntStep).take(limit);

const flatBigStep = (st: FlatBigState): Option<{ readonly item: BigNum; readonly next: FlatBigState }> =>
  st.i >= st.outer.len()
    ? none()
    : st.j >= st.outer.at(st.i).len()
      ? flatBigStep({ outer: st.outer, i: st.i + 1, j: 0 })
      : some({
          item: st.outer.at(st.i).at(st.j),
          next: { outer: st.outer, i: st.i, j: st.j + 1 },
        });

const flattenBigChunks = (chunks: List<List<BigNum>>, limit: Int): Stream<BigNum, "finite"> =>
  unfold<FlatBigState, BigNum>({ outer: chunks, i: 0, j: 0 }, flatBigStep).take(limit);

const windowsInt = (s: Stream<Int, "finite">, size: Int): Stream<List<Int>, "finite"> =>
  s.scan(list<Int>(), (w, x) => w.len() < size ? w.append(x) : w.drop(1).append(x)).drop(size - 1);

const uniqueIntStep = (st: UniqueIntAcc, x: Int): UniqueIntAcc =>
  match(st.seen.get(x), {
    some: (_) => ({ seen: st.seen, emit: none() }),
    none: () => ({ seen: st.seen.set(x, true), emit: some(x) }),
  });

const hasIntEmit = (st: UniqueIntAcc): boolean =>
  match(st.emit, { some: (_) => true, none: () => false });

const getIntEmit = (st: UniqueIntAcc): Int => st.emit.orElse(0);

const uniqueStrStep = (st: UniqueStrAcc, x: string): UniqueStrAcc =>
  match(st.seen.get(x), {
    some: (_) => ({ seen: st.seen, emit: none() }),
    none: () => ({ seen: st.seen.set(x, true), emit: some(x) }),
  });

const hasStrEmit = (st: UniqueStrAcc): boolean =>
  match(st.emit, { some: (_) => true, none: () => false });

const getStrEmit = (st: UniqueStrAcc): string => st.emit.orElse("");

const nextFactor = (n: Int, d: Int): { readonly item: Int; readonly next: FactorState } =>
  d > n ? nextFactor(n + 1, 1)
  : divides(d, n) ? { item: d, next: { n: n, d: d + 1 } }
  : nextFactor(n, d + 1);

const preorder = (t: BTree, acc: List<Int>): List<Int> => match(t, {
  empty: () => acc,
  node: (n) => preorder(n.right, preorder(n.left, acc.append(n.value))),
});

const runOne = (): {
  readonly totalLength: Int;
  readonly checksum: Int;
  readonly letters: string;
  readonly primesMatch: boolean;
} => {
  // 1. example: range(0, 10_000_000) -> 3 filters -> takeWhile(< 1000)
  const example = countFrom(0)
    .take(10000001)
    .filter((x) => x % 100 === 0)
    .filter((x) => x % 4 === 0)
    .filter((x) => x % 400 === 0)
    .takeWhile((x) => x < 1000)
    .toList();

  // 2. factorials: exact BigInt factorial() -> chunk(3) -> flatten() -> take(100)
  const factStream = iterate<FactState>({ n: 1, val: list(1) }, (s) => ({
    n: s.n + 1,
    val: bigMul(s.val, s.n + 1),
  })).map((s) => s.val);
  const factChunks = chunkEndlessBig(factStream, 3).take(34).toList();
  const factorials = flattenBigChunks(factChunks, 100).toList();

  // 3. doubleFibonaccis: fibonacci() -> take(78) -> windows(3) -> flatten & *2 -> unique()
  const fibStream = iterate<FibState>({ a: 0, b: 1 }, (p) => ({ a: p.b, b: p.a + p.b }))
    .map((p) => p.a)
    .take(78);
  const fibWins = windowsInt(fibStream, 3).toList();
  const doubleFibonaccis = flattenIntChunks(fibWins, 300)
    .map((x) => x * 2)
    .scan<UniqueIntAcc>({ seen: dict<Int, boolean>(), emit: none() }, uniqueIntStep)
    .filter(hasIntEmit)
    .map(getIntEmit)
    .toList();

  // 4. mersennePrimes: naturalNumbers() -> 2^(x+1)-1 -> filter(isPrime) -> take(5)
  const mersennePrimes = countFrom(1)
    .map((x) => (1).shiftLeft(x + 1) - 1)
    .filter(isPrime, 1000)
    .take(5)
    .toList();

  // 5. primes: naturalNumbers() -> filter(isPrime) -> take(150)
  const primes = countFrom(1)
    .filter(isPrime, 1000)
    .take(150)
    .toList();

  // 6. powersOfTwo (squares x^2): powers(1, 2) -> chunk(2) -> flatten() -> take(100)
  const sqChunks = chunkEndlessInt(countFrom(1).map((x) => x * x), 2).take(50).toList();
  const powersOfTwo = flattenIntChunks(sqChunks, 100).toList();

  // 7. primeFactors: naturalNumbers() -> flatMap(factors) -> filter(isPrime) -> unique() -> take(150)
  const allFactors = unfold<FactorState, Int>({ n: 1, d: 1 }, (s) => some(nextFactor(s.n, s.d)));
  const primeFactors = allFactors
    .filter(isPrime, 100000)
    .scan<UniqueIntAcc>({ seen: dict<Int, boolean>(), emit: none() }, uniqueIntStep)
    .filter(hasIntEmit, 100000)
    .map(getIntEmit)
    .take(150)
    .toList();

  // 8. fizzbuzz: naturalNumbers() -> fizzbuzz map -> take(100)
  const fizzbuzz = countFrom(1)
    .map((x) =>
      x % 15 === 0 ? "fizzbuzz"
      : x % 5 === 0 ? "buzz"
      : x % 3 === 0 ? "fizz"
      : x.show())
    .take(100)
    .toList();

  // 9. binaryTree: preorder -> flatMap(factors) -> windows(4) -> flatten -> letters -> unique
  const treeFactors = preorder(binaryRoot, list<Int>()).flatMap(factorsList);
  const treeWins = windowsInt(stream(treeFactors), 4).toList();
  const binaryTree = flattenIntChunks(treeWins, 1000)
    .map((x) => alphabet.slice(x, x + 1))
    .scan<UniqueStrAcc>({ seen: dict<string, boolean>(), emit: none() }, uniqueStrStep)
    .filter(hasStrEmit)
    .map(getStrEmit)
    .toList();

  // Cross-check primes vs primeFactors via lazy zip + fold!
  const primesMatch = stream(primes)
    .zip(stream(primeFactors))
    .fold(true, (okSoFar, pair) => okSoFar && pair.first === pair.second);

  const totalLength = example.len()
    + factorials.len()
    + doubleFibonaccis.len()
    + mersennePrimes.len()
    + primes.len()
    + powersOfTwo.len()
    + primeFactors.len()
    + fizzbuzz.len()
    + binaryTree.len();

  const c1 = stream(example).fold(0, (a, x) => (a + x) % modBase);
  const c2 = stream(factorials).fold(0, (a, x) => (a + bigMod(x)) % modBase);
  const c3 = stream(doubleFibonaccis).fold(0, (a, x) => (a + (x % modBase)) % modBase);
  const c4 = stream(mersennePrimes).fold(0, (a, x) => (a + x) % modBase);
  const c5 = stream(primes).fold(0, (a, x) => (a + x) % modBase);
  const c6 = stream(powersOfTwo).fold(0, (a, x) => (a + x) % modBase);
  const c7 = stream(primeFactors).fold(0, (a, x) => (a + x) % modBase);
  const c8 = stream(fizzbuzz).fold(0, (a, s) => (a * 31 + s.length()) % modBase);
  const checksum = (c1 + c2 + c3 + c4 + c5 + c6 + c7 + c8) % modBase;

  return {
    totalLength: totalLength,
    checksum: checksum,
    letters: join(binaryTree, ""),
    primesMatch: primesMatch,
  };
};

type Acc = { readonly sumLen: Int; readonly checksum: Int; readonly letters: string; readonly ok: boolean };

const runLoop = (left: Int, acc: Acc): Acc => {
  const r = runOne();
  const next: Acc = {
    sumLen: acc.sumLen + r.totalLength,
    checksum: (acc.checksum + r.checksum) % modBase,
    letters: r.letters,
    ok: acc.ok && r.primesMatch && r.totalLength === 710,
  };
  return left <= 1 ? next : runLoop(left - 1, next);
};

const res = runLoop(iterations, { sumLen: 0, checksum: 0, letters: "", ok: true });

export const main: Main = print(
  `len=${res.sumLen.show()} checksum=${res.checksum.show()} letters=${res.letters} valid=${text(res.ok)}`,
);
