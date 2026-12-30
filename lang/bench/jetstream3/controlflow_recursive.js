"use strict";
function ack(m, n) {
  if (m === 0) return n + 1;
  if (n === 0) return ack(m - 1, 1);
  return ack(m - 1, ack(m, n - 1));
}

function fib(n) {
  if (n < 2) return 1;
  return fib(n - 2) + fib(n - 1);
}

function tak(x, y, z) {
  if (y >= x) return z;
  return tak(tak(x - 1, y, z), tak(y - 1, z, x), tak(z - 1, x, y));
}

function oneRound() {
  let result = 0;
  for (let i = 3; i <= 5; i++) {
    result += ack(3, i);
    result += fib(17 + i);
    result += tak(3 * i + 3, 2 * i + 2, i + 1);
  }
  return result;
}

const single = oneRound();
let total = 0;
for (let r = 0; r < 200; r++) {
  total += oneRound();
}
console.log(`${single} ${total}`);
