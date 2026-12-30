// Idris extent-indexed lazy `Stream<T, "finite" | "endless">` (`countFrom`, `iterate`, `unfold`,
// `stream`, `map`, `filter` with `patience`, `scan`, `zip`, `take`, `drop`, `fold`, `toList`)
// combined with Haskell `List` fusion & compute kernels (`range().map().filter().sum()`,
// `runningSum()`, `zipWith()`), `NonEmptyList` (`nonEmpty`, `head`, `reduce`, `min`, `max`),
// ML `view(xs)` pattern matching, and `Between` bounded integer proofs.

const MOD: Positive = 1000003;

// Fast trial-division primality test used with `countFrom(2).filter(..., patience)`.
const hasDivisor = (n: Int, d: Int): boolean =>
  d * d > n ? false : match(d.nonZero(), {
    some: (nz) => n % nz.value === 0 ? true : hasDivisor(n, d + 2),
    none: () => false,
  });

const isPrime = (n: Int): boolean =>
  n < 2 ? false : n === 2 ? true : n % 2 === 0 ? false : !hasDivisor(n, 3);

// 1. Collatz stopping-time lazy `unfold` stream.
const collatzStream = (start: Int): Stream<Int, "endless"> =>
  unfold(start, (n) =>
    n <= 1 ? none() : some({ item: n, next: n % 2 === 0 ? n / 2 : n * 3 + 1 }),
  );

type CollatzStat = { readonly steps: Int; readonly peak: Int };

const collatzSummary = (start: Int, cap: Between<1, 1000>): CollatzStat =>
  collatzStream(start).take(cap).fold<CollatzStat>({ steps: 0, peak: start }, (acc, v) => ({
    steps: acc.steps + 1,
    peak: v > acc.peak ? v : acc.peak,
  }));

// 2. Fibonacci & Tribonacci endless streams via `iterate`.
type FibPair = { readonly a: Int; readonly b: Int };
type TribTriple = { readonly a: Int; readonly b: Int; readonly c: Int };

const fibStream: Stream<Int, "endless"> =
  iterate<FibPair>({ a: 0, b: 1 }, (p) => ({ a: p.b, b: (p.a + p.b) % MOD })).map((p) => p.a);

const tribStream: Stream<Int, "endless"> =
  iterate<TribTriple>({ a: 0, b: 1, c: 1 }, (t) => ({ a: t.b, b: t.c, c: (t.a + t.b + t.c) % MOD })).map((t) => t.a);

// 3. Taylor series stream approximations (`exp(x)` and `sin(x)`) via `iterate` + `scan` + `take`.
type TaylorState = { readonly k: Int; readonly term: number };

const taylorExp = (x: number, terms: Between<1, 64>): number =>
  iterate<TaylorState>({ k: 0, term: 1.0 }, (s) => ({
    k: s.k + 1,
    term: s.term * x / (s.k + 1).toFloat(),
  }))
    .map((s) => s.term)
    .scan(0.0, (acc, t) => acc + t)
    .drop(terms)
    .take(1)
    .fold(0.0, (_, v) => v);

const taylorSin = (x: number, terms: Between<1, 64>): number => {
  const negX2 = 0.0 - x * x;
  return iterate<TaylorState>({ k: 0, term: x }, (s) => ({
    k: s.k + 1,
    term: s.term * negX2 / ((2 * s.k + 2) * (2 * s.k + 3)).toFloat(),
  }))
    .map((s) => s.term)
    .scan(0.0, (acc, t) => acc + t)
    .drop(terms)
    .take(1)
    .fold(0.0, (_, v) => v);
};

// ML `view(xs)` recursive pattern-matching reducer: computes alternating weighted gap checksum.
const viewWeightedFold = (xs: List<Int>, prev: Int, sign: Int, acc: Int): Int =>
  match(view(xs), {
    nil: () => acc,
    cons: (c) => {
      const gap = c.head - prev;
      const nextAcc = (acc + sign * gap * (gap + 1)) % MOD;
      return viewWeightedFold(c.tail, c.head, 0 - sign, nextAcc < 0 ? nextAcc + MOD : nextAcc);
    },
  });

const runAll = (): string => {
  // Validated `Between` bounds (automatically Positive, usable as `patience` and divisors).
  const collatzCap: Between<1, 1000> = between<1, 1000>(500).orElse(500);
  const primePatience: Between<1, 1000> = between<1, 1000>(500).orElse(500);
  const mixPatience: Between<1, 1000> = between<1, 1000>(64).orElse(64);
  const taylorTerms: Between<1, 64> = between<1, 64>(24).orElse(24);

  // A. Collatz stopping-time stream pipeline over 25,000 seeds.
  const collatzList = range(2, 25002).map((n) => collatzSummary(n, collatzCap));
  const collatzTotalSteps = collatzList.map((s) => s.steps).sum();
  const collatzMaxPeak = collatzList.map((s) => s.peak).maximum().orElse(0);

  // B. Endless Fibonacci + Tribonacci streams: `drop`, `zip`, `filter(..., patience)`, `scan`, `take`, `fold`.
  const fibTribAcc = fibStream
    .drop(12)
    .zip(tribStream.drop(7))
    .map((p) => (p.first * 3 + p.second * 5) % MOD)
    .filter((v) => v % 4 !== 0, mixPatience)
    .scan(0, (acc, v) => (acc + v) % MOD)
    .take(300000)
    .fold(0, (acc, v) => (acc + v) % MOD);

  // C. Endless prime-candidate stream (`countFrom(2).filter(isPrime, patience)`) zipped with `countFrom(1)`.
  const primeList = countFrom(2)
    .filter(isPrime, primePatience)
    .take(12000)
    .toList();

  // Finite `stream(list)` needs NO `patience` argument to `.filter(...)`.
  const finitePrimeFold = stream(primeList)
    .zip(countFrom(1))
    .filter((p) => p.second % 3 !== 0)
    .map((p) => (p.first * p.second) % MOD)
    .scan(0, (acc, v) => (acc + v) % MOD)
    .fold(0, (acc, v) => (acc + v) % MOD);

  // ML `view(xs)` pattern matching over the collected primes list.
  const primeViewChecksum = viewWeightedFold(primeList, 2, 1, 0);

  // D. Taylor series stream approximations across 1,500 grid points.
  const taylorSum = range(1, 1501).fold(0.0, (acc, i) => {
    const x = i.toFloat() / 2000.0;
    return acc + taylorExp(x, taylorTerms) + taylorSin(x, taylorTerms);
  });

  // E. Haskell `List` fusion & compute kernels over 150,000 elements.
  const n: Int = 150000;
  const fusedSum = range(0, n)
    .map((i) => ((i * 37 + 13) % 997) - 498)
    .filter((x) => x > -250 && x < 250)
    .sum();
  const fusedSum2 = range(0, n)
    .map((i) => ((i * 53 + 29) % 1009) - 504)
    .filter((x) => x % 3 !== 0)
    .sum();

  const lhs = range(0, n).map((i) => (i * 19 + 7) % 1009);
  const rhs = range(0, n).map((i) => (i * 31 + 11) % 1013);
  const zipped = lhs.zipWith(rhs, (a, b) => (a * b) % 4093);
  const prefix = zipped.runningSum();
  const prefixLast = prefix.at(n - 1);
  const prefixModCount = prefix.count((x) => x % 11 === 0);

  // F. `NonEmptyList` (`nonEmpty`, `head`, `reduce`, `min`, `max`) over stream + kernel summary buckets.
  const buckets = nonEmpty(
    collatzTotalSteps % MOD,
    collatzMaxPeak % MOD,
    fibTribAcc,
    finitePrimeFold,
    primeViewChecksum,
    (fusedSum < 0 ? 0 - fusedSum : fusedSum) % MOD,
    (fusedSum2 < 0 ? 0 - fusedSum2 : fusedSum2) % MOD,
    prefixLast % MOD,
    prefixModCount,
  );
  const neHead = buckets.head();
  const neMin = buckets.min(intOrd);
  const neMax = buckets.max(intOrd);
  const neXor = buckets.reduce((a, b) => a.xor(b));
  const primeNE = match(primeList.nonEmpty(), {
    some: (ne) => ne.value.max(intOrd) - ne.value.min(intOrd),
    none: () => 0,
  });

  return `collatz steps=${collatzTotalSteps.show()} maxPeak=${collatzMaxPeak.show()}\n`
    + `streams fibTrib=${fibTribAcc.show()} primes=${primeList.len().show()} finiteFold=${finitePrimeFold.show()} viewHash=${primeViewChecksum.show()} primeSpan=${primeNE.show()}\n`
    + `taylor sum=${taylorSum.toFixed(6)}\n`
    + `kernels fusedSum=${fusedSum.show()} fusedSum2=${fusedSum2.show()} prefixLast=${prefixLast.show()} prefixMod11=${prefixModCount.show()}\n`
    + `nonEmpty head=${neHead.show()} min=${neMin.show()} max=${neMax.show()} xor=${neXor.show()}`;
};

export const main: Main = runAll();
