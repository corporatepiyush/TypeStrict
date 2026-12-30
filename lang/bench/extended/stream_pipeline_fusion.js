// JavaScript twin for stream_pipeline_fusion:
// Lazy generator streams (Collatz unfold, Fibonacci/Tribonacci iterate + zip + filter + scan,
// prime-candidate stream, Taylor series approximations) fused with eager array reductions
// over 150,000 elements, alternating gap fold, and non-empty bucket summary.

const MOD = 1000003;

const isPrime = (n) => {
  if (n < 2) return false;
  if (n === 2) return true;
  if (n % 2 === 0) return false;
  for (let d = 3; d * d <= n; d += 2) {
    if (n % d === 0) return false;
  }
  return true;
};

function* collatzGen(start) {
  let n = start;
  while (n > 1) {
    yield n;
    n = n % 2 === 0 ? n / 2 : n * 3 + 1;
  }
}

const collatzSummary = (start, cap) => {
  let steps = 0;
  let peak = start;
  for (const v of collatzGen(start)) {
    if (steps >= cap) break;
    steps++;
    if (v > peak) peak = v;
  }
  return { steps, peak };
};

function* fibGen() {
  let a = 0, b = 1;
  while (true) {
    yield a;
    const next = (a + b) % MOD;
    a = b;
    b = next;
  }
}

function* tribGen() {
  let a = 0, b = 1, c = 1;
  while (true) {
    yield a;
    const next = (a + b + c) % MOD;
    a = b;
    b = c;
    c = next;
  }
}

const taylorExp = (x, terms) => {
  let term = 1.0;
  let acc = 0.0;
  for (let k = 0; k < terms; k++) {
    acc += term;
    term = (term * x) / (k + 1);
  }
  return acc;
};

const taylorSin = (x, terms) => {
  const negX2 = -x * x;
  let term = x;
  let acc = 0.0;
  for (let k = 0; k < terms; k++) {
    acc += term;
    term = (term * negX2) / ((2 * k + 2) * (2 * k + 3));
  }
  return acc;
};

// A. Collatz stopping-time stream pipeline over 25,000 seeds.
const collatzCap = 500;
let collatzTotalSteps = 0;
let collatzMaxPeak = 0;
for (let n = 2; n < 25002; n++) {
  const s = collatzSummary(n, collatzCap);
  collatzTotalSteps += s.steps;
  if (s.peak > collatzMaxPeak) collatzMaxPeak = s.peak;
}

// B. Endless Fibonacci + Tribonacci streams: drop, zip, map, filter, scan, take(300000), fold.
const fg = fibGen();
for (let i = 0; i < 12; i++) fg.next();
const tg = tribGen();
for (let i = 0; i < 7; i++) tg.next();

// TypeStrict `scan(0, step)` emits running totals starting with the first stepped item,
// so `.scan(0, step).take(300000)` yields 300,000 scanned values.
let scanAcc = 0;
let fibTribAcc = 0;
for (let taken = 0; taken < 300000; ) {
  const f = fg.next().value;
  const t = tg.next().value;
  const v = (f * 3 + t * 5) % MOD;
  if (v % 4 !== 0) {
    scanAcc = (scanAcc + v) % MOD;
    fibTribAcc = (fibTribAcc + scanAcc) % MOD;
    taken++;
  }
}

// C. Endless prime-candidate stream taking 12,000 primes.
const primeList = [];
for (let n = 2; primeList.length < 12000; n++) {
  if (isPrime(n)) primeList.push(n);
}

// Finite stream zip countFrom(1), filter(idx % 3 !== 0), map, scan(0, ...), fold.
let fpScan = 0;
let finitePrimeFold = 0;
for (let i = 0; i < primeList.length; i++) {
  const idx = i + 1;
  if (idx % 3 !== 0) {
    const v = (primeList[i] * idx) % MOD;
    fpScan = (fpScan + v) % MOD;
    finitePrimeFold = (finitePrimeFold + fpScan) % MOD;
  }
}

// Alternating weighted gap fold matching ML `view(xs)`.
let prev = 2;
let sign = 1;
let primeViewChecksum = 0;
for (let i = 0; i < primeList.length; i++) {
  const h = primeList[i];
  const gap = h - prev;
  let nextAcc = (primeViewChecksum + sign * gap * (gap + 1)) % MOD;
  if (nextAcc < 0) nextAcc += MOD;
  primeViewChecksum = nextAcc;
  prev = h;
  sign = -sign;
}

// D. Taylor series stream approximations across 1,500 grid points.
// `.scan(0.0, ...).drop(24).take(1)` drops the first 24 partial sums and takes the 25th (k = 0..24).
let taylorSum = 0.0;
for (let i = 1; i <= 1500; i++) {
  const x = i / 2000.0;
  taylorSum += taylorExp(x, 25) + taylorSin(x, 25);
}

// E. Eager array compute kernels over 150,000 elements.
const n = 150000;
let fusedSum = 0;
let fusedSum2 = 0;
for (let i = 0; i < n; i++) {
  const x1 = ((i * 37 + 13) % 997) - 498;
  if (x1 > -250 && x1 < 250) fusedSum += x1;
  const x2 = ((i * 53 + 29) % 1009) - 504;
  if (x2 % 3 !== 0) fusedSum2 += x2;
}

let running = 0;
let prefixModCount = 0;
for (let i = 0; i < n; i++) {
  const a = (i * 19 + 7) % 1009;
  const b = (i * 31 + 11) % 1013;
  running += (a * b) % 4093;
  if (running % 11 === 0) prefixModCount++;
}
const prefixLast = running;

// F. NonEmptyList summary buckets.
const buckets = [
  collatzTotalSteps % MOD,
  collatzMaxPeak % MOD,
  fibTribAcc,
  finitePrimeFold,
  primeViewChecksum,
  (fusedSum < 0 ? -fusedSum : fusedSum) % MOD,
  (fusedSum2 < 0 ? -fusedSum2 : fusedSum2) % MOD,
  prefixLast % MOD,
  prefixModCount,
];
const neHead = buckets[0];
let neMin = buckets[0];
let neMax = buckets[0];
let neXor = buckets[0];
for (let i = 1; i < buckets.length; i++) {
  if (buckets[i] < neMin) neMin = buckets[i];
  if (buckets[i] > neMax) neMax = buckets[i];
  neXor ^= buckets[i];
}
const primeNE = primeList[primeList.length - 1] - primeList[0];

console.log(
  `collatz steps=${collatzTotalSteps} maxPeak=${collatzMaxPeak}\n` +
  `streams fibTrib=${fibTribAcc} primes=${primeList.length} finiteFold=${finitePrimeFold} viewHash=${primeViewChecksum} primeSpan=${primeNE}\n` +
  `taylor sum=${taylorSum.toFixed(6)}\n` +
  `kernels fusedSum=${fusedSum} fusedSum2=${fusedSum2} prefixLast=${prefixLast} prefixMod11=${prefixModCount}\n` +
  `nonEmpty head=${neHead} min=${neMin} max=${neMax} xor=${neXor}`,
);
