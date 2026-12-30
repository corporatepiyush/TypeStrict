// WebKit JetStream 3.0 / SunSpider: regex-dna (JS twin)
const alu =
  "GGCCGGGCGCGGTGGCTCACGCCTGTAATCCCAGCACTTTGGGAGGCCGAGGCGGGCGGA"
  + "TCACCTGAGGTCAGGAGTTCGAGACCAGCCTGGCCAACATGGTGAAACCCCGTCTCTACT"
  + "AAAAATACAAAAATTAGCCGGGCGTGGTGGCGCGCGCCTGTAATCCCAGCTACTCGGGAG"
  + "GCTGAGGCAGGAGAATCGCTTGAACCCGGGAGGCGGAGGTTGCAGTGAGCCGAGATCGCG"
  + "CCACTGCACTCCAGCCTGGGCGACAGAGCGAGACTCCGTCTCAAAAA";

const iubTbl = [
  ["a", 0.27], ["c", 0.39], ["g", 0.51], ["t", 0.78],
  ["B", 0.80], ["D", 0.82], ["H", 0.84], ["K", 0.86],
  ["M", 0.88], ["N", 0.90], ["R", 0.92], ["S", 0.94],
  ["V", 0.96], ["W", 0.98], ["Y", 1.00],
];

const homoTbl = [
  ["a", 0.3029549426680],
  ["c", 0.5009432431601],
  ["g", 0.6984905497992],
  ["t", 1.0000000000000],
];

function fastaRepeat(rem, seq) {
  let out = "";
  let pos = 0;
  while (rem > 0) {
    const k = rem < 60 ? rem : 60;
    let line = "";
    for (let i = 0; i < k; i++) {
      line += seq[pos++];
      if (pos === seq.length) pos = 0;
    }
    out += line + "\n";
    rem -= k;
  }
  return out;
}

function fastaRandom(rem, tbl, state) {
  let out = "";
  let seed = state.seed;
  while (rem > 0) {
    const k = rem < 60 ? rem : 60;
    let line = "";
    for (let i = 0; i < k; i++) {
      seed = (seed * 3877 + 29573) % 139968;
      const r = seed / 139968.0;
      for (let j = 0; j < tbl.length; j++) {
        if (j + 1 >= tbl.length || r < tbl[j][1]) {
          line += tbl[j][0];
          break;
        }
      }
    }
    out += line + "\n";
    rem -= k;
  }
  state.seed = seed;
  return out;
}

function buildDnaInput() {
  const state = { seed: 42 };
  const one =
    ">ONE Homo sapiens alu\n" + fastaRepeat(20000, alu)
    + ">TWO IUB ambiguity codes\n" + fastaRandom(30000, iubTbl, state)
    + ">THREE Homo sapiens frequency\n" + fastaRandom(50000, homoTbl, state);
  return one + one + one;
}

const patterns = [
  ["agggtaaa|tttaccct", /agggtaaa|tttaccct/g],
  ["[cgt]gggtaaa|tttaccc[acg]", /[cgt]gggtaaa|tttaccc[acg]/g],
  ["a[act]ggtaaa|tttacc[agt]t", /a[act]ggtaaa|tttacc[agt]t/g],
  ["ag[act]gtaaa|tttac[agt]ct", /ag[act]gtaaa|tttac[agt]ct/g],
  ["agg[act]taaa|ttta[agt]cct", /agg[act]taaa|ttta[agt]cct/g],
  ["aggg[acg]aaa|ttt[cgt]ccct", /aggg[acg]aaa|ttt[cgt]ccct/g],
  ["agggt[cgt]aa|tt[acg]accct", /agggt[cgt]aa|tt[acg]accct/g],
  ["agggta[cgt]a|t[acg]taccct", /agggta[cgt]a|t[acg]taccct/g],
  ["agggtaa[cgt]|[acg]ttaccct", /agggtaa[cgt]|[acg]ttaccct/g],
];

const subs = [
  ["B", "(c|g|t)"], ["D", "(a|g|t)"], ["H", "(a|c|t)"], ["K", "(g|t)"],
  ["M", "(a|c)"], ["N", "(a|c|g|t)"], ["R", "(a|g)"], ["S", "(c|t)"],
  ["V", "(a|c|g)"], ["W", "(a|t)"], ["Y", "(c|t)"],
];

function runOnce(raw) {
  const ilen = raw.length;
  const clean = raw.replace(/>.*\n|\n/g, "");
  const clen = clean.length;
  const lower = clean.toLowerCase();
  const lines = patterns.map(([label, re]) => `${label} ${(lower.match(re) || []).length}`);
  let expanded = clean;
  for (const [k, v] of subs) expanded = expanded.replaceAll(k, v);
  const elen = expanded.length;
  let h = 17;
  for (let i = 0; i < elen; i++) h = (h * 31 + expanded.charCodeAt(i)) & 2147483647;
  return `${lines.join("\n")}\nilen=${ilen} clen=${clen} elen=${elen} hash=${h}`;
}

const raw = buildDnaInput();
let last = "";
for (let n = 0; n < 3; n++) last = runOnce(raw);
console.log(last);
