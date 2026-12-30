// JetStream 3.0: combined bitops benchmarks (Node twin)
// (bitops-bitwise-and, bitops-bits-in-byte, bitops-3bit-bits-in-byte).
"use strict";

function runBitwiseAnd() {
  let bitwiseAndValue = 4294967296;
  for (let i = 0; i < 600000; i++) {
    bitwiseAndValue = bitwiseAndValue & i;
  }
  return bitwiseAndValue;
}

function bitsInByte(b) {
  let m = 1;
  let c = 0;
  while (m < 0x100) {
    if (b & m) c++;
    m <<= 1;
  }
  return c;
}

function runBitsInByte() {
  let sum = 0;
  for (let x = 0; x < 350; x++) {
    for (let y = 0; y < 256; y++) {
      sum += bitsInByte(y);
    }
  }
  return sum;
}

function fast3BitLookup(b) {
  const bi3b = 0xe994;
  let c = 3 & (bi3b >> ((b << 1) & 14));
  c += 3 & (bi3b >> ((b >> 2) & 14));
  c += 3 & (bi3b >> ((b >> 5) & 6));
  return c;
}

function runFast3Bit() {
  let sum = 0;
  for (let x = 0; x < 500; x++) {
    for (let y = 0; y < 256; y++) {
      sum += fast3BitLookup(y);
    }
  }
  return sum;
}

let andSum = 0;
let bitsSum = 0;
let fast3Sum = 0;
let ok = true;
for (let iter = 0; iter < 200; iter++) {
  const a = runBitwiseAnd();
  const b = runBitsInByte();
  const c = runFast3Bit();
  ok = ok && a === 0 && b === 358400 && c === 512000;
  andSum += a;
  bitsSum += b;
  fast3Sum += c;
}

console.log(andSum, bitsSum, fast3Sum, ok);
