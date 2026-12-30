// JetStream 3.0 lazy-collections twin in standalone JavaScript.
"use strict";

function pipe(...fns) {
  return fns.reduceRight((f, g) => {
    const gFn = typeof g === "function" ? g : () => g;
    return (...args) => f(gFn(...args));
  }, typeof fns[fns.length - 1] === "function" ? fns.pop() : (() => { const v = fns.pop(); return () => v; })());
}

function every(predicate) {
  return function (data) {
    let i = 0;
    for (const datum of data) {
      if (!predicate(datum, i++)) return false;
    }
    return true;
  };
}

function filter(fn) {
  return function (data) {
    return {
      *[Symbol.iterator]() {
        let i = 0;
        for (const datum of data) {
          if (fn(datum, i++)) yield datum;
        }
      },
    };
  };
}

function map(fn) {
  return function (data) {
    return {
      *[Symbol.iterator]() {
        let i = 0;
        for (const datum of data) yield fn(datum, i++);
      },
    };
  };
}

function flatMap(fn) {
  return function (data) {
    return {
      *[Symbol.iterator]() {
        let i = 0;
        for (const datum of data) {
          const result = fn(datum, i++);
          if (result != null && typeof result[Symbol.iterator] === "function" && typeof result !== "string") {
            yield* result;
          } else {
            yield result;
          }
        }
      },
    };
  };
}

function take(amount) {
  return function (data) {
    return {
      *[Symbol.iterator]() {
        if (amount <= 0) return;
        let left = amount;
        for (const datum of data) {
          yield datum;
          if (--left === 0) return;
        }
      },
    };
  };
}

function takeWhile(fn) {
  return function (data) {
    return {
      *[Symbol.iterator]() {
        let i = 0;
        for (const datum of data) {
          if (!fn(datum, i++)) return;
          yield datum;
        }
      },
    };
  };
}

function chunk(size) {
  return function (data) {
    return {
      *[Symbol.iterator]() {
        let buf = [];
        for (const datum of data) {
          buf.push(datum);
          if (buf.length === size) {
            yield buf;
            buf = [];
          }
        }
        if (buf.length > 0) yield buf;
      },
    };
  };
}

function flatten() {
  return function (data) {
    return {
      *[Symbol.iterator]() {
        for (const datum of data) {
          if (datum != null && typeof datum[Symbol.iterator] === "function" && typeof datum !== "string") {
            yield* datum;
          } else {
            yield datum;
          }
        }
      },
    };
  };
}

function windows(size) {
  return function* (data) {
    const buf = [];
    for (const item of data) {
      buf.push(item);
      if (buf.length === size) {
        yield buf.slice();
        buf.shift();
      }
    }
  };
}

function unique() {
  return function (data) {
    const seen = new Set();
    return {
      *[Symbol.iterator]() {
        for (const datum of data) {
          if (!seen.has(datum)) {
            seen.add(datum);
            yield datum;
          }
        }
      },
    };
  };
}

function toArray() {
  return (data) => {
    const out = [];
    for (const x of data) out.push(x);
    return out;
  };
}

function* range(lo, hi) {
  for (let i = lo; i <= hi; i++) yield i;
}

const naturalNumbers = () => range(1, Infinity);
const isPrime = (n) => n >= 2 && every((x) => n % x !== 0)(range(2, n - 1));
const factors = (n) => (n < 1 ? [] : filter((x) => n % x === 0)(range(1, n)));
const powers = (start, power) => map((x) => x ** power)(range(start, Infinity));

function* factorial() {
  let a = 1n, b = 1n;
  for (;;) {
    b *= a++;
    yield b;
  }
}

function* fibonacci() {
  let a = 0, b = 1;
  for (;;) {
    yield a;
    const temp = a;
    a = b;
    b += temp;
  }
}

class BinaryTree {
  constructor(value, left, right) {
    this.value = value;
    this.left = left;
    this.right = right;
  }
  *[Symbol.iterator]() {
    yield this.value;
    if (this.left) yield* this.left;
    if (this.right) yield* this.right;
  }
}

const binaryRoot = new BinaryTree(
  0,
  new BinaryTree(
    1,
    new BinaryTree(
      2,
      new BinaryTree(
        4,
        new BinaryTree(6, new BinaryTree(10)),
        new BinaryTree(7, new BinaryTree(3, new BinaryTree(25))),
      ),
      new BinaryTree(
        5,
        new BinaryTree(8),
        new BinaryTree(9, new BinaryTree(11, new BinaryTree(24))),
      ),
    ),
  ),
  new BinaryTree(
    12,
    new BinaryTree(
      13,
      new BinaryTree(
        20,
        new BinaryTree(15, new BinaryTree(14, new BinaryTree(22, new BinaryTree(23)))),
        new BinaryTree(21),
      ),
      new BinaryTree(
        19,
        new BinaryTree(16),
        new BinaryTree(18, new BinaryTree(17)),
      ),
    ),
  ),
);

const MOD = 1000000007;
const MOD_BIG = 1000000007n;
const ITERATIONS = 25;

function runOne() {
  const example = pipe(
    range(0, 10_000_000),
    filter((x) => x % 100 === 0),
    filter((x) => x % 4 === 0),
    filter((x) => x % 400 === 0),
    takeWhile((x) => x < 1_000),
    toArray(),
  )();

  const factorials = pipe(
    factorial(),
    chunk(3),
    flatten(),
    take(100),
    toArray(),
  )();

  const doubleFibonaccis = pipe(
    fibonacci(),
    take(78),
    windows(3),
    flatten(),
    map((x) => x * 2),
    unique(),
    toArray(),
  )();

  const mersennePrimes = pipe(
    naturalNumbers(),
    map((x) => 2 ** (x + 1) - 1),
    filter(isPrime),
    take(5),
    toArray(),
  )();

  const primes = pipe(
    naturalNumbers(),
    filter(isPrime),
    take(150),
    toArray(),
  )();

  const powersOfTwo = pipe(
    powers(1, 2),
    chunk(2),
    flatten(),
    take(100),
    toArray(),
  )();

  const primeFactors = pipe(
    naturalNumbers(),
    flatMap(factors),
    filter(isPrime),
    unique(),
    take(150),
    toArray(),
  )();

  const fizzbuzz = pipe(
    naturalNumbers(),
    map((x) => {
      if (x % 15 === 0) return "fizzbuzz";
      if (x % 5 === 0) return "buzz";
      if (x % 3 === 0) return "fizz";
      return String(x);
    }),
    take(100),
    toArray(),
  )();

  const binaryTree = pipe(
    binaryRoot[Symbol.iterator](),
    flatMap(factors),
    windows(4),
    flatten(),
    map((x) => String.fromCharCode("a".charCodeAt(0) + x)),
    unique(),
    toArray(),
  )();

  let primesMatch = primes.length === primeFactors.length;
  for (let i = 0; i < primes.length; i++) {
    if (primes[i] !== primeFactors[i]) primesMatch = false;
  }

  const totalLength = example.length
    + factorials.length
    + doubleFibonaccis.length
    + mersennePrimes.length
    + primes.length
    + powersOfTwo.length
    + primeFactors.length
    + fizzbuzz.length
    + binaryTree.length;

  let c1 = 0;
  for (const x of example) c1 = (c1 + x) % MOD;
  let c2 = 0;
  for (const x of factorials) c2 = (c2 + Number(x % MOD_BIG)) % MOD;
  let c3 = 0;
  for (const x of doubleFibonaccis) c3 = (c3 + (x % MOD)) % MOD;
  let c4 = 0;
  for (const x of mersennePrimes) c4 = (c4 + x) % MOD;
  let c5 = 0;
  for (const x of primes) c5 = (c5 + x) % MOD;
  let c6 = 0;
  for (const x of powersOfTwo) c6 = (c6 + x) % MOD;
  let c7 = 0;
  for (const x of primeFactors) c7 = (c7 + x) % MOD;
  let c8 = 0;
  for (const s of fizzbuzz) c8 = (c8 * 31 + s.length) % MOD;
  const checksum = (c1 + c2 + c3 + c4 + c5 + c6 + c7 + c8) % MOD;

  return { totalLength, checksum, letters: binaryTree.join(""), primesMatch };
}

let sumLen = 0;
let checksum = 0;
let letters = "";
let valid = true;
for (let i = 0; i < ITERATIONS; i++) {
  const r = runOne();
  sumLen += r.totalLength;
  checksum = (checksum + r.checksum) % MOD;
  letters = r.letters;
  valid = valid && r.primesMatch && r.totalLength === 710;
}

console.log(`len=${sumLen} checksum=${checksum} letters=${letters} valid=${valid}`);
