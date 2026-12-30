"use strict";
const ALU =
  "GGCCGGGCGCGGTGGCTCACGCCTGTAATCCCAGCACTTTGG" +
  "GAGGCCGAGGCGGGCGGATCACCTGAGGTCAGGAGTTCGAGA" +
  "CCAGCCTGGCCAACATGGTGAAACCCCGTCTCTACTAAAAAT" +
  "ACAAAAATTAGCCGGGCGTGGTGGCGCGCGCCTGTAATCCCA" +
  "GCTACTCGGGAGGCTGAGGCAGGAGAATCGCTTGAACCCGGG" +
  "AGGCGGAGGTTGCAGTGAGCCGAGATCGCGCCACTGCACTCC" +
  "AGCCTGGGCGACAGAGCGAGACTCCGTCTCAAAAA";

const IUB = [
  ["a", 0.27], ["c", 0.12], ["g", 0.12], ["t", 0.27],
  ["B", 0.02], ["D", 0.02], ["H", 0.02], ["K", 0.02],
  ["M", 0.02], ["N", 0.02], ["R", 0.02], ["S", 0.02],
  ["V", 0.02], ["W", 0.02], ["Y", 0.02],
];

const HomoSap = [
  ["a", 0.3029549426680],
  ["c", 0.1979883004921],
  ["g", 0.1975473066391],
  ["t", 0.3015094502008],
];

function makeCumulative(entries) {
  let acc = 0.0;
  return entries.map(([code, prob]) => {
    acc += prob;
    return [code, acc];
  });
}

function hashLine(s, prev) {
  const first = s.length > 0 ? s.charCodeAt(0) : 0;
  const lastByte = s.length > 0 ? s.charCodeAt(s.length - 1) : 0;
  return (prev * 31 + first * 7 + lastByte + s.length) % 1000000007;
}

let last = 42;
let totalLen = 0;
let checksum = 0;

function fastaRepeat(n, seq) {
  let seqi = 0;
  const seqLen = seq.length;
  while (n > 0) {
    const lenOut = n < 60 ? n : 60;
    let line;
    if (seqi + lenOut < seqLen) {
      line = seq.slice(seqi, seqi + lenOut);
      seqi += lenOut;
    } else {
      const tail = seq.slice(seqi, seqLen);
      seqi = lenOut - tail.length;
      line = tail + seq.slice(0, seqi);
    }
    totalLen += line.length;
    checksum = hashLine(line, checksum);
    n -= lenOut;
  }
}

function fastaRandom(n, table) {
  const tLen = table.length;
  while (n > 0) {
    const lenOut = n < 60 ? n : 60;
    const line = new Array(lenOut);
    for (let i = 0; i < lenOut; i++) {
      last = (last * 3877 + 29573) % 139968;
      const r = last / 139968.0;
      let ch = table[tLen - 1][0];
      for (let j = 0; j < tLen - 1; j++) {
        if (r < table[j][1]) {
          ch = table[j][0];
          break;
        }
      }
      line[i] = ch;
    }
    const s = line.join("");
    totalLen += s.length;
    checksum = hashLine(s, checksum);
    n -= lenOut;
  }
}

const iub = makeCumulative(IUB);
const homoSap = makeCumulative(HomoSap);
const count = 70;
fastaRepeat(2 * count * 100000, ALU);
fastaRandom(3 * count * 1000, iub);
fastaRandom(5 * count * 1000, homoSap);
console.log(`${totalLen} ${last} ${checksum}`);
