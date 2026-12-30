// FASTA repeat & weighted PRNG DNA sequence generator (JetStream 3.0 / SunSpider string-fasta).
type Entry = { readonly code: string; readonly prob: number };
type State = { readonly last: Int; readonly totalLen: Int; readonly checksum: Int };

const alu =
  "GGCCGGGCGCGGTGGCTCACGCCTGTAATCCCAGCACTTTGG" +
  "GAGGCCGAGGCGGGCGGATCACCTGAGGTCAGGAGTTCGAGA" +
  "CCAGCCTGGCCAACATGGTGAAACCCCGTCTCTACTAAAAAT" +
  "ACAAAAATTAGCCGGGCGTGGTGGCGCGCGCCTGTAATCCCA" +
  "GCTACTCGGGAGGCTGAGGCAGGAGAATCGCTTGAACCCGGG" +
  "AGGCGGAGGTTGCAGTGAGCCGAGATCGCGCCACTGCACTCC" +
  "AGCCTGGGCGACAGAGCGAGACTCCGTCTCAAAAA";

const iubRaw: List<Entry> = list(
  { code: "a", prob: 0.27 }, { code: "c", prob: 0.12 }, { code: "g", prob: 0.12 }, { code: "t", prob: 0.27 },
  { code: "B", prob: 0.02 }, { code: "D", prob: 0.02 }, { code: "H", prob: 0.02 }, { code: "K", prob: 0.02 },
  { code: "M", prob: 0.02 }, { code: "N", prob: 0.02 }, { code: "R", prob: 0.02 }, { code: "S", prob: 0.02 },
  { code: "V", prob: 0.02 }, { code: "W", prob: 0.02 }, { code: "Y", prob: 0.02 },
);

const homoSapRaw: List<Entry> = list(
  { code: "a", prob: 0.3029549426680 },
  { code: "c", prob: 0.1979883004921 },
  { code: "g", prob: 0.1975473066391 },
  { code: "t", prob: 0.3015094502008 },
);

const makeCumulative = (entries: List<Entry>): List<Entry> =>
  entries.fold(
    { acc: 0.0, items: list<Entry>() },
    (st, e) => {
      const next = st.acc + e.prob;
      return { acc: next, items: st.items.append({ code: e.code, prob: next }) };
    },
  ).items;

const hashLine = (s: string, prev: Int): Int => {
  const b = utf8(s);
  const first = b.at(0).orElse(0);
  const lastByte = b.at(b.length() - 1).orElse(0);
  return (prev * 31 + first * 7 + lastByte + b.length()) % 1000000007;
};

type RepeatStep = { readonly line: string; readonly nextSeqi: Int };

const nextRepeatLine = (seq: string, seqLen: Int, seqi: Int, lenOut: Int): RepeatStep =>
  seqi + lenOut < seqLen
    ? { line: seq.slice(seqi, seqi + lenOut), nextSeqi: seqi + lenOut }
    : nextRepeatWrap(seq, seqLen, seqi, lenOut);

const nextRepeatWrap = (seq: string, seqLen: Int, seqi: Int, lenOut: Int): RepeatStep => {
  const tail = seq.slice(seqi, seqLen);
  const nextSeqi = lenOut - tail.length();
  return { line: tail + seq.slice(0, nextSeqi), nextSeqi: nextSeqi };
};

const fastaRepeatLoop = (n: Int, seq: string, seqLen: Int, seqi: Int, st: State): State => {
  const lenOut = n < 60 ? n : 60;
  const step = n <= 0 ? { line: "", nextSeqi: seqi } : nextRepeatLine(seq, seqLen, seqi, lenOut);
  return n <= 0
    ? st
    : fastaRepeatLoop(n - lenOut, seq, seqLen, step.nextSeqi, {
        last: st.last,
        totalLen: st.totalLen + step.line.length(),
        checksum: hashLine(step.line, st.checksum),
      });
};

const pickBase = (table: List<Entry>, r: number, idx: Int): string =>
  idx >= table.len() - 1
    ? table.at(table.len() - 1).code
    : r < table.at(idx).prob
      ? table.at(idx).code
      : pickBase(table, r, idx + 1);

const buildLine = (
  i: Int,
  lineLen: Int,
  table: List<Entry>,
  last: Int,
  parts: List<string>,
): { readonly line: string; readonly last: Int } => {
  const nextLast = (last * 3877 + 29573) % 139968;
  const r = nextLast.toFloat() / 139968.0;
  return i >= lineLen
    ? { line: join(parts, ""), last: last }
    : buildLine(i + 1, lineLen, table, nextLast, parts.append(pickBase(table, r, 0)));
};

const fastaRandomLoop = (n: Int, table: List<Entry>, st: State): State => {
  const lenOut = n < 60 ? n : 60;
  const built = n <= 0 ? { line: "", last: st.last } : buildLine(0, lenOut, table, st.last, list<string>());
  return n <= 0
    ? st
    : fastaRandomLoop(n - lenOut, table, {
        last: built.last,
        totalLen: st.totalLen + built.line.length(),
        checksum: hashLine(built.line, st.checksum),
      });
};

const run = (): string => {
  const iub = makeCumulative(iubRaw);
  const homoSap = makeCumulative(homoSapRaw);
  const count = 70;
  const s0: State = { last: 42, totalLen: 0, checksum: 0 };
  const s1 = fastaRepeatLoop(2 * count * 100000, alu, alu.length(), 0, s0);
  const s2 = fastaRandomLoop(3 * count * 1000, iub, s1);
  const s3 = fastaRandomLoop(5 * count * 1000, homoSap, s2);
  return `${s3.totalLen.show()} ${s3.last.show()} ${s3.checksum.show()}`;
};

export const main: Main = run();
