// JetStream 3.0: combined nsieve benchmarks (Node twin)
// (access-nsieve & bitops-nsieve-bits).
"use strict";

function nsieve(m, isPrime) {
  for (let i = 2; i <= m; i++) isPrime[i] = true;
  let count = 0;
  for (let i = 2; i <= m; i++) {
    if (isPrime[i]) {
      for (let k = i + i; k <= m; k += i) isPrime[k] = false;
      count++;
    }
  }
  return count;
}

function runAccessNsieve() {
  let sum = 0;
  for (let i = 1; i <= 3; i++) {
    const m = (1 << i) * 10000;
    const flags = new Array(m + 1);
    sum += nsieve(m, flags);
  }
  return sum;
}

function runNsieveBits(n) {
  const m = 10000 << n;
  const size = (m + 31) >> 5;
  const isPrime = new Array(size);
  for (let i = 0; i < size; i++) isPrime[i] = 0xffffffff;
  let count = 0;
  for (let i = 2; i < m; i++) {
    if (isPrime[i >> 5] & (1 << (i & 31))) {
      for (let j = i + i; j < m; j += i) {
        isPrime[j >> 5] &= ~(1 << (j & 31));
      }
      count++;
    }
  }
  let wordSum = 0;
  for (let i = 0; i < size; i++) wordSum += isPrime[i];
  return { count, wordSum };
}

let byteTotal = 0;
let bitsCount = 0;
let bitsChecksum = 0;
let ok = true;

for (let iter = 0; iter < 80; iter++) {
  const b = runAccessNsieve();
  const s = runNsieveBits(4);
  ok = ok && b === 14302 && s.wordSum === -1286749544853;
  byteTotal += b;
  bitsCount = s.count;
  bitsChecksum = s.wordSum;
}

console.log(byteTotal, bitsCount, bitsChecksum, ok);
