// WebKit JetStream 3.0 / SunSpider: regex-dna
// Generates the exact SunSpider FASTA DNA sequence (N=10000, tripled to 305,235 bytes),
// strips FASTA headers/newlines, counts all 9 IUPAC DNA variant patterns with RE2 regexes,
// and expands all 11 IUB ambiguity codes.

const alu = utf8(
  "GGCCGGGCGCGGTGGCTCACGCCTGTAATCCCAGCACTTTGGGAGGCCGAGGCGGGCGGA"
  + "TCACCTGAGGTCAGGAGTTCGAGACCAGCCTGGCCAACATGGTGAAACCCCGTCTCTACT"
  + "AAAAATACAAAAATTAGCCGGGCGTGGTGGCGCGCGCCTGTAATCCCAGCTACTCGGGAG"
  + "GCTGAGGCAGGAGAATCGCTTGAACCCGGGAGGCGGAGGTTGCAGTGAGCCGAGATCGCG"
  + "CCACTGCACTCCAGCCTGGGCGACAGAGCGAGACTCCGTCTCAAAAA",
);

type Freq = { readonly ch: Byte; readonly cum: number };
type RandState = { readonly seed: Int; readonly out: List<Byte> };

const iubTbl = list<Freq>(
  { ch: 97, cum: 0.27 },
  { ch: 99, cum: 0.39 },
  { ch: 103, cum: 0.51 },
  { ch: 116, cum: 0.78 },
  { ch: 66, cum: 0.80 },
  { ch: 68, cum: 0.82 },
  { ch: 72, cum: 0.84 },
  { ch: 75, cum: 0.86 },
  { ch: 77, cum: 0.88 },
  { ch: 78, cum: 0.90 },
  { ch: 82, cum: 0.92 },
  { ch: 83, cum: 0.94 },
  { ch: 86, cum: 0.96 },
  { ch: 87, cum: 0.98 },
  { ch: 89, cum: 1.00 },
);

const homoTbl = list<Freq>(
  { ch: 97, cum: 0.3029549426680 },
  { ch: 99, cum: 0.5009432431601 },
  { ch: 103, cum: 0.6984905497992 },
  { ch: 116, cum: 1.0000000000000 },
);

const pickBase = (tbl: List<Freq>, i: Int, r: number): Byte =>
  i + 1 >= tbl.len() || r < tbl.at(i).cum ? tbl.at(i).ch : pickBase(tbl, i + 1, r);

const repeatLineStep = (pos: Int, k: Int, out: List<Byte>): { readonly pos: Int; readonly out: List<Byte> } => {
  const b = alu.at(pos).orElse(65).toByteWrapping();
  const nextPos = pos + 1 >= alu.length() ? 0 : pos + 1;
  return repeatLine(nextPos, k - 1, out.append(b));
};

const repeatLine = (pos: Int, k: Int, out: List<Byte>): { readonly pos: Int; readonly out: List<Byte> } =>
  k <= 0 ? { pos: pos, out: out.append(10) } : repeatLineStep(pos, k, out);

const fastaRepeatStep = (rem: Int, pos: Int, out: List<Byte>): List<Byte> => {
  const k = rem < 60 ? rem : 60;
  const line = repeatLine(pos, k, out);
  return fastaRepeat(rem - k, line.pos, line.out);
};

const fastaRepeat = (rem: Int, pos: Int, out: List<Byte>): List<Byte> =>
  rem <= 0 ? out : fastaRepeatStep(rem, pos, out);

const randomLineStep = (tbl: List<Freq>, k: Int, seed: Int, out: List<Byte>): RandState => {
  const next = (seed * 3877 + 29573) % 139968;
  const r = next.toFloat() / 139968.0;
  return randomLine(tbl, k - 1, next, out.append(pickBase(tbl, 0, r)));
};

const randomLine = (tbl: List<Freq>, k: Int, seed: Int, out: List<Byte>): RandState =>
  k <= 0 ? { seed: seed, out: out.append(10) } : randomLineStep(tbl, k, seed, out);

const fastaRandomStep = (tbl: List<Freq>, rem: Int, seed: Int, out: List<Byte>): RandState => {
  const k = rem < 60 ? rem : 60;
  const line = randomLine(tbl, k, seed, out);
  return fastaRandom(tbl, rem - k, line.seed, line.out);
};

const fastaRandom = (tbl: List<Freq>, rem: Int, seed: Int, out: List<Byte>): RandState =>
  rem <= 0 ? { seed: seed, out: out } : fastaRandomStep(tbl, rem, seed, out);

const buildDnaInput = (): Bytes => {
  const s1 = packBytes(fastaRepeat(20000, 0, list<Byte>()));
  const r2 = fastaRandom(iubTbl, 30000, 42, list<Byte>());
  const r3 = fastaRandom(homoTbl, 50000, r2.seed, list<Byte>());
  const one = joinBytes(list(
    utf8(">ONE Homo sapiens alu\n"), s1,
    utf8(">TWO IUB ambiguity codes\n"), packBytes(r2.out),
    utf8(">THREE Homo sapiens frequency\n"), packBytes(r3.out),
  ));
  return joinBytes(list(one, one, one));
};

// Strip `>.*\n|\n`
const skipToNl = (data: Bytes, i: Int): Int =>
  i >= data.length() ? i : data.at(i).orElse(0) === 10 ? i + 1 : skipToNl(data, i + 1);

const stripHeader = (data: Bytes, i: Int, from: Int, parts: List<Bytes>): Bytes => {
  const next = skipToNl(data, i + 1);
  return stripFasta(data, next, next, parts.append(data.slice(from, i)));
};

const stripFasta = (data: Bytes, i: Int, from: Int, parts: List<Bytes>): Bytes => {
  const c = data.at(i).orElse(0);
  return i >= data.length() ? joinBytes(parts.append(data.slice(from, i)))
    : c === 62 ? stripHeader(data, i, from, parts)
    : c === 10 ? stripFasta(data, i + 1, i + 1, parts.append(data.slice(from, i)))
    : stripFasta(data, i + 1, from, parts);
};

// All 9 SunSpider / Shootout IUPAC DNA variant patterns using TypeStrict RE2 regex(...)
const p0 = regex("(?<m>agggtaaa|tttaccct)");
const p1 = regex("(?<m>[cgt]gggtaaa|tttaccc[acg])");
const p2 = regex("(?<m>a[act]ggtaaa|tttacc[agt]t)");
const p3 = regex("(?<m>ag[act]gtaaa|tttac[agt]ct)");
const p4 = regex("(?<m>agg[act]taaa|ttta[agt]cct)");
const p5 = regex("(?<m>aggg[acg]aaa|ttt[cgt]ccct)");
const p6 = regex("(?<m>agggt[cgt]aa|tt[acg]accct)");
const p7 = regex("(?<m>agggta[cgt]a|t[acg]taccct)");
const p8 = regex("(?<m>agggtaa[cgt]|[acg]ttaccct)");

const countPattern = (r: Regex<{ readonly m: string }>, s: string, acc: Int): Int =>
  match(r.find(s), {
    none: () => acc,
    some: (hit) => {
      const m = hit.value.m;
      const pos = s.indexOf(m).orElse(s.length());
      return countPattern(r, s.slice(pos + m.length(), s.length()), acc + 1);
    },
  });

const expandIub = (s: string): string =>
  s.replace("B", "(c|g|t)")
    .replace("D", "(a|g|t)")
    .replace("H", "(a|c|t)")
    .replace("K", "(g|t)")
    .replace("M", "(a|c)")
    .replace("N", "(a|c|g|t)")
    .replace("R", "(a|g)")
    .replace("S", "(c|t)")
    .replace("V", "(a|c|g)")
    .replace("W", "(a|t)")
    .replace("Y", "(c|t)");

type PatItem = { readonly label: string; readonly re: Regex<{ readonly m: string }> };

const patterns = list<PatItem>(
  { label: "agggtaaa|tttaccct", re: p0 },
  { label: "[cgt]gggtaaa|tttaccc[acg]", re: p1 },
  { label: "a[act]ggtaaa|tttacc[agt]t", re: p2 },
  { label: "ag[act]gtaaa|tttac[agt]ct", re: p3 },
  { label: "agg[act]taaa|ttta[agt]cct", re: p4 },
  { label: "aggg[acg]aaa|ttt[cgt]ccct", re: p5 },
  { label: "agggt[cgt]aa|tt[acg]accct", re: p6 },
  { label: "agggta[cgt]a|t[acg]taccct", re: p7 },
  { label: "agggtaa[cgt]|[acg]ttaccct", re: p8 },
);

const checksum = (b: Bytes, i: Int, h: Int): Int =>
  i >= b.length() ? h : checksum(b, i + 1, (h * 31 + b.at(i).orElse(0)).and(2147483647));

const runOnce = (raw: Bytes): string => {
  const ilen = raw.length();
  const clean = stripFasta(raw, 0, 0, list<Bytes>()).text().orElse("");
  const clen = clean.length();
  const lower = clean.toLowerCase();
  const lines = patterns.map((p) => `${p.label} ${countPattern(p.re, lower, 0).show()}`);
  const expanded = expandIub(clean);
  const elen = expanded.length();
  const hash = checksum(utf8(expanded), 0, 17);
  return `${join(lines, "\n")}\nilen=${ilen.show()} clen=${clen.show()} elen=${elen.show()} hash=${hash.show()}`;
};

const rounds = (raw: Bytes, n: Int, last: string): string =>
  n <= 0 ? last : rounds(raw, n - 1, runOnce(raw));

export const main: Main = rounds(buildDnaInput(), 3, "");
