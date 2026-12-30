// End-to-end CSV parser -> Partitioned Columnar Binary Table Encoder/Decoder
// (magic header, string dictionary, delta+zigzag int64, scaled-int32 floats, RLE booleans,
// CRC32 footer) -> Analytical Query Engine using List compute kernels
// (sum, mean, minimum, maximum, runningSum, histogram, sorted, groupBy).

type U16 = Integer<"u16">;
type U32 = Integer<"u32">;
type U64 = Integer<"u64">;

type Row = {
  readonly region: string;
  readonly timestamp: Int;
  readonly amount: number;
  readonly latency: number;
  readonly active: boolean;
};

type TableErr =
  | { readonly tag: "badCsv" }
  | { readonly tag: "badMagic" }
  | { readonly tag: "truncated" }
  | { readonly tag: "badUtf8" }
  | { readonly tag: "badDictIdx" }
  | { readonly tag: "badCrc" };

const errCsv: TableErr = { tag: "badCsv" };
const errMagic: TableErr = { tag: "badMagic" };
const errTrunc: TableErr = { tag: "truncated" };
const errUtf8: TableErr = { tag: "badUtf8" };
const errDict: TableErr = { tag: "badDictIdx" };
const errCrc: TableErr = { tag: "badCrc" };

const zeroU32: U32 = 0;
const oneU32: U32 = 1;
const zero64: U64 = 0;
const one64: U64 = 1;
const low7Mask64: U64 = 127;
const contBit64: U64 = 128;
const crcPoly: U32 = 3988292384; // 0xedb88320
const allOnesU32: U32 = 4294967295;
const tableMagic: Bytes = utf8("COLT");

// ---- IEEE CRC32 ----

const crcStepBit = (c: U32, bit: Int): U32 =>
  bit >= 8
    ? c
    : crcStepBit(c.and(oneU32) !== zeroU32 ? c.shiftRight(1).xor(crcPoly) : c.shiftRight(1), bit + 1);

const crcTable: List<U32> = generate(256, (i) => crcStepBit(i.toU32Wrapping(), 0));

const crc32Range = (buf: Bytes, idx: Int, end: Int, crc: U32): U32 =>
  idx < end
    ? crc32Range(
        buf,
        idx + 1,
        end,
        crcTable.at(crc.xor(buf.at(idx).orElse(0).toU32Wrapping()).and(255).toInt()).xor(crc.shiftRight(8)),
      )
    : crc.xor(allOnesU32);

// ---- CSV Generator & Parser (15,000 rows, 5 columns) ----

const regions = list(
  "us-east", "us-west", "eu-central", "eu-west",
  "ap-south", "ap-northeast", "sa-east", "ca-central",
);

const makeCsvLine = (i: Int): string => {
  const reg = regions.at((i * 5 + (i / 13)) % 8);
  const ts = 1700000000 + i * 7 + ((i * 19) % 21) - 10;
  const amount = (100 + ((i * 73 + (i % 11) * 29) % 19900)).toFloat() / 4.0;
  const latency = 0.125 + (((i * 53 + (i % 17) * 19) % 799).toFloat()) * 0.25;
  const active = ((i / 7) + (i / 19)) % 3 !== 0;
  return `${reg},${ts.show()},${amount.toFixed(2)},${latency.toFixed(3)},${text(active)}`;
};

const buildCsv = (n: Natural): string => {
  const lines = generate(n, makeCsvLine);
  return `region,timestamp,amount,latency,active\n${join(lines, "\n")}`;
};

const parseBoolStr = (s: string): Result<boolean, TableErr> =>
  s === "true" ? ok(true) : s === "false" ? ok(false) : err(errCsv);

const parseIntField = (s: string): Result<Int, TableErr> =>
  match(s.parseInt(), { some: (v) => ok(v.value), none: (_) => err(errCsv) });

const parseFloatField = (s: string): Result<number, TableErr> =>
  match(s.parseFloat(), { some: (v) => ok(v.value), none: (_) => err(errCsv) });

const parseCsvLine = (line: string): Result<Row, TableErr> => {
  const cols = line.split(",");
  return cols.len() !== 5
    ? err(errCsv)
    : Do(function* () {
        const ts = yield* parseIntField(cols.at(1));
        const amt = yield* parseFloatField(cols.at(2));
        const lat = yield* parseFloatField(cols.at(3));
        const act = yield* parseBoolStr(cols.at(4));
        return { region: cols.at(0), timestamp: ts, amount: amt, latency: lat, active: act };
      });
};

const parseCsvLinesLoop = (lines: List<string>, idx: Int, n: Int, acc: List<Row>): Result<List<Row>, TableErr> =>
  idx >= n
    ? ok(acc)
    : Do(function* () {
        const r = yield* parseCsvLine(lines.at(idx));
        return yield* parseCsvLinesLoop(lines, idx + 1, n, acc.append(r));
      });

const parseCsv = (csv: string): Result<List<Row>, TableErr> => {
  const lines = csv.split("\n");
  return lines.len() < 1 || lines.at(0) !== "region,timestamp,amount,latency,active"
    ? err(errCsv)
    : parseCsvLinesLoop(lines, 1, lines.len(), list<Row>());
};

// ---- Varint & ZigZag Helpers ----

const zigzagEncode = (n: Int): U64 =>
  n.shiftLeft(1).xor(n < 0 ? -1 : 0).toU64Wrapping();

const zigzagDecode = (u: U64): Int =>
  u.shiftRight(1).toIntWrapping().xor(u.and(one64) !== zero64 ? -1 : 0);

const varintLoop = (v: U64, acc: List<Byte>): List<Byte> => {
  const rest = v.shiftRight(7);
  return rest === zero64
    ? acc.append(v.and(low7Mask64).toByteWrapping())
    : varintLoop(rest, acc.append(v.and(low7Mask64).or(contBit64).toByteWrapping()));
};

type DecU64 = { readonly value: U64; readonly next: Int };

const decodeVarintLoop = (buf: Bytes, pos: Int, end: Int, shift: Int, acc: U64): Result<DecU64, TableErr> =>
  shift >= 64 || pos >= end
    ? err(errTrunc)
    : match(buf.at(pos), {
        some: (b) => {
          const raw = b.value;
          const nextAcc = acc.or(raw.and(127).toU64Wrapping().shiftLeft(shift));
          return raw.and(128) === 0
            ? ok({ value: nextAcc, next: pos + 1 })
            : decodeVarintLoop(buf, pos + 1, end, shift + 7, nextAcc);
        },
        none: (_) => err(errTrunc),
      });

// ---- Partitioned Columnar Binary Encoder ----

type DictAcc = {
  readonly index: Dict<string, Int>;
  readonly entries: List<string>;
  readonly ids: List<Byte>;
};

const buildDictColLoop = (rows: List<Row>, idx: Int, n: Int, acc: DictAcc): DictAcc => {
  const reg = rows.at(idx).region;
  const nextAcc = match(acc.index.get(reg), {
    some: (id) => ({ index: acc.index, entries: acc.entries, ids: acc.ids.append(id.value.toByteWrapping()) }),
    none: (_) => {
      const id = acc.entries.len();
      return {
        index: acc.index.set(reg, id),
        entries: acc.entries.append(reg),
        ids: acc.ids.append(id.toByteWrapping()),
      };
    },
  });
  return idx + 1 < n ? buildDictColLoop(rows, idx + 1, n, nextAcc) : nextAcc;
};

const encodeDictStrings = (entries: List<string>, idx: Int, n: Int, acc: List<Bytes>): List<Bytes> => {
  const raw = utf8(entries.at(idx));
  const len16: U16 = raw.length().toU16Wrapping();
  const next = acc.append(word16be(len16)).append(raw);
  return idx + 1 < n ? encodeDictStrings(entries, idx + 1, n, next) : next;
};

const encodeRegionColumn = (rows: List<Row>): Bytes => {
  const n = rows.len();
  const d = n === 0
    ? { index: dict<string, Int>(), entries: list<string>(), ids: list<Byte>() }
    : buildDictColLoop(rows, 0, n, { index: dict<string, Int>(), entries: list<string>(), ids: list<Byte>() });
  const cnt16: U16 = d.entries.len().toU16Wrapping();
  const parts = d.entries.len() === 0
    ? list<Bytes>(word16be(cnt16))
    : encodeDictStrings(d.entries, 0, d.entries.len(), list<Bytes>(word16be(cnt16)));
  return joinBytes(parts.append(packBytes(d.ids)));
};

const encodeTimestampLoop = (rows: List<Row>, idx: Int, n: Int, prevTs: Int, acc: List<Byte>): List<Byte> => {
  const cur = rows.at(idx).timestamp;
  const nextAcc = varintLoop(zigzagEncode(cur - prevTs), acc);
  return idx + 1 < n ? encodeTimestampLoop(rows, idx + 1, n, cur, nextAcc) : nextAcc;
};

const encodeTimestampColumn = (rows: List<Row>): Bytes => {
  const n = rows.len();
  return n === 0
    ? noBytes
    : packBytes(
        n === 1
          ? varintLoop(zigzagEncode(rows.at(0).timestamp), list<Byte>())
          : encodeTimestampLoop(rows, 1, n, rows.at(0).timestamp, varintLoop(zigzagEncode(rows.at(0).timestamp), list<Byte>())),
      );
};

const appendI32Be = (v: Int, acc: List<Byte>): List<Byte> =>
  acc
    .append(v.shiftRight(24).toByteWrapping())
    .append(v.shiftRight(16).toByteWrapping())
    .append(v.shiftRight(8).toByteWrapping())
    .append(v.toByteWrapping());

const encodeAmountLoop = (rows: List<Row>, idx: Int, n: Int, acc: List<Byte>): List<Byte> => {
  const cents = (rows.at(idx).amount * 100.0).round().toInt().orElse(0);
  return idx + 1 < n
    ? encodeAmountLoop(rows, idx + 1, n, appendI32Be(cents, acc))
    : appendI32Be(cents, acc);
};

const encodeAmountColumn = (rows: List<Row>): Bytes =>
  rows.len() === 0 ? noBytes : packBytes(encodeAmountLoop(rows, 0, rows.len(), list<Byte>()));

const encodeLatencyLoop = (rows: List<Row>, idx: Int, n: Int, acc: List<Byte>): List<Byte> => {
  const us = (rows.at(idx).latency * 1000.0).round().toInt().orElse(0);
  return idx + 1 < n
    ? encodeLatencyLoop(rows, idx + 1, n, appendI32Be(us, acc))
    : appendI32Be(us, acc);
};

const encodeLatencyColumn = (rows: List<Row>): Bytes =>
  rows.len() === 0 ? noBytes : packBytes(encodeLatencyLoop(rows, 0, rows.len(), list<Byte>()));

const encodeRleBoolLoop = (rows: List<Row>, idx: Int, n: Int, curVal: boolean, curLen: Int, acc: List<Byte>): List<Byte> => {
  const v = rows.at(idx).active;
  const same = v === curVal && curLen < 255;
  const nextAcc = same ? acc : acc.append(curLen.toByteWrapping()).append(curVal ? 1 : 0);
  const nextVal = same ? curVal : v;
  const nextLen = same ? curLen + 1 : 1;
  return idx + 1 < n
    ? encodeRleBoolLoop(rows, idx + 1, n, nextVal, nextLen, nextAcc)
    : nextAcc.append(nextLen.toByteWrapping()).append(nextVal ? 1 : 0);
};

const encodeActiveColumn = (rows: List<Row>): Bytes => {
  const n = rows.len();
  return n === 0
    ? noBytes
    : n === 1
      ? packBytes(list<Byte>(1, rows.at(0).active ? 1 : 0))
      : packBytes(encodeRleBoolLoop(rows, 1, n, rows.at(0).active, 1, list<Byte>()));
};

const encodePartition = (partRows: List<Row>): Bytes => {
  const c0 = encodeRegionColumn(partRows);
  const c1 = encodeTimestampColumn(partRows);
  const c2 = encodeAmountColumn(partRows);
  const c3 = encodeLatencyColumn(partRows);
  const c4 = encodeActiveColumn(partRows);
  return joinBytes(list<Bytes>(
    word32be(partRows.len().toU32Wrapping()),
    word32be(c0.length().toU32Wrapping()),
    word32be(c1.length().toU32Wrapping()),
    word32be(c2.length().toU32Wrapping()),
    word32be(c3.length().toU32Wrapping()),
    word32be(c4.length().toU32Wrapping()),
    c0, c1, c2, c3, c4,
  ));
};

const encodeTable = (rows: List<Row>): Bytes => {
  const partitions = rows.chunk(3000);
  const ver16: U16 = 1;
  const pCount16: U16 = partitions.len().toU16Wrapping();
  const header = joinBytes(list<Bytes>(
    tableMagic,
    word16be(ver16),
    word32be(rows.len().toU32Wrapping()),
    word16be(pCount16),
  ));
  const body = joinBytes(list<Bytes>(header).concat(partitions.map(encodePartition)));
  const crc = crc32Range(body, 0, body.length(), allOnesU32);
  return body.concat(word32be(crc));
};

// ---- Partitioned Columnar Binary Decoder ----

const readU16Be = (buf: Bytes, pos: Int, end: Int): Result<{ readonly v: Int; readonly next: Int }, TableErr> =>
  pos + 2 > end
    ? err(errTrunc)
    : match(buf.int16At(pos), {
        some: (x) => ok({ v: x.value.and(65535), next: pos + 2 }),
        none: (_) => err(errTrunc),
      });

const readU32Be = (buf: Bytes, pos: Int, end: Int): Result<{ readonly v: Int; readonly next: Int }, TableErr> =>
  pos + 4 > end
    ? err(errTrunc)
    : match(buf.int32At(pos), {
        some: (x) => ok({ v: x.value.and(4294967295), next: pos + 4 }),
        none: (_) => err(errTrunc),
      });

const readI32Be = (buf: Bytes, pos: Int, end: Int): Result<{ readonly v: Int; readonly next: Int }, TableErr> =>
  pos + 4 > end
    ? err(errTrunc)
    : match(buf.int32At(pos), {
        some: (x) => ok({ v: x.value, next: pos + 4 }),
        none: (_) => err(errTrunc),
      });

const decodeUtf8 = (b: Bytes): Result<string, TableErr> =>
  match(b.text(), { some: (s) => ok(s.value), none: (_) => err(errUtf8) });

const decodeDictEntriesLoop = (
  buf: Bytes,
  pos: Int,
  end: Int,
  remaining: Int,
  acc: List<string>,
): Result<{ readonly entries: List<string>; readonly next: Int }, TableErr> =>
  remaining <= 0
    ? ok({ entries: acc, next: pos })
    : Do(function* () {
        const sl = yield* readU16Be(buf, pos, end);
        const sEnd = sl.next + sl.v;
        const s = yield* (sEnd > end ? err(errTrunc) : decodeUtf8(buf.slice(sl.next, sEnd)));
        return yield* decodeDictEntriesLoop(buf, sEnd, end, remaining - 1, acc.append(s));
      });

const decodeRegionIdsLoop = (
  buf: Bytes,
  pos: Int,
  end: Int,
  remaining: Int,
  entries: List<string>,
  acc: List<string>,
): Result<List<string>, TableErr> =>
  remaining <= 0
    ? ok(acc)
    : pos >= end
      ? err(errTrunc)
      : match(buf.at(pos), {
          some: (b) =>
            b.value >= entries.len()
              ? err(errDict)
              : decodeRegionIdsLoop(buf, pos + 1, end, remaining - 1, entries, acc.append(entries.at(b.value))),
          none: (_) => err(errTrunc),
        });

const decodeRegionColumn = (buf: Bytes, start: Int, end: Int, rowCount: Int): Result<List<string>, TableErr> =>
  Do(function* () {
    const cnt = yield* readU16Be(buf, start, end);
    const dictRes = yield* decodeDictEntriesLoop(buf, cnt.next, end, cnt.v, list<string>());
    return yield* decodeRegionIdsLoop(buf, dictRes.next, end, rowCount, dictRes.entries, list<string>());
  });

const decodeTimestampLoop = (
  buf: Bytes,
  pos: Int,
  end: Int,
  remaining: Int,
  prevTs: Int,
  acc: List<Int>,
): Result<List<Int>, TableErr> =>
  remaining <= 0
    ? ok(acc)
    : Do(function* () {
        const dv = yield* decodeVarintLoop(buf, pos, end, 0, zero64);
        const cur = prevTs + zigzagDecode(dv.value);
        return yield* decodeTimestampLoop(buf, dv.next, end, remaining - 1, cur, acc.append(cur));
      });

const decodeTimestampColumn = (buf: Bytes, start: Int, end: Int, rowCount: Int): Result<List<Int>, TableErr> =>
  rowCount <= 0
    ? ok(list<Int>())
    : Do(function* () {
        const first = yield* decodeVarintLoop(buf, start, end, 0, zero64);
        const ts0 = zigzagDecode(first.value);
        return yield* decodeTimestampLoop(buf, first.next, end, rowCount - 1, ts0, list<Int>(ts0));
      });

const decodeAmountLoop = (buf: Bytes, pos: Int, end: Int, remaining: Int, acc: List<number>): Result<List<number>, TableErr> =>
  remaining <= 0
    ? ok(acc)
    : Do(function* () {
        const r = yield* readI32Be(buf, pos, end);
        return yield* decodeAmountLoop(buf, r.next, end, remaining - 1, acc.append(r.v.toFloat() / 100.0));
      });

const decodeLatencyLoop = (buf: Bytes, pos: Int, end: Int, remaining: Int, acc: List<number>): Result<List<number>, TableErr> =>
  remaining <= 0
    ? ok(acc)
    : Do(function* () {
        const r = yield* readU32Be(buf, pos, end);
        return yield* decodeLatencyLoop(buf, r.next, end, remaining - 1, acc.append(r.v.toFloat() / 1000.0));
      });

const appendBools = (val: boolean, cnt: Int, acc: List<boolean>): List<boolean> =>
  cnt <= 0 ? acc : appendBools(val, cnt - 1, acc.append(val));

const decodeActiveLoop = (buf: Bytes, pos: Int, end: Int, acc: List<boolean>): Result<List<boolean>, TableErr> =>
  pos >= end
    ? ok(acc)
    : pos + 2 > end
      ? err(errTrunc)
      : decodeActiveLoop(
          buf,
          pos + 2,
          end,
          appendBools(buf.at(pos + 1).orElse(0) !== 0, buf.at(pos).orElse(0), acc),
        );

const assembleRowsLoop = (
  regs: List<string>,
  tss: List<Int>,
  amts: List<number>,
  lats: List<number>,
  acts: List<boolean>,
  idx: Int,
  n: Int,
  acc: List<Row>,
): List<Row> =>
  idx < n
    ? assembleRowsLoop(
        regs, tss, amts, lats, acts, idx + 1, n,
        acc.append({
          region: regs.at(idx),
          timestamp: tss.at(idx),
          amount: amts.at(idx),
          latency: lats.at(idx),
          active: acts.at(idx),
        }),
      )
    : acc;

const decodePartition = (
  buf: Bytes,
  pos: Int,
  bodyEnd: Int,
  acc: List<Row>,
): Result<{ readonly rows: List<Row>; readonly next: Int }, TableErr> =>
  Do(function* () {
    const rc = yield* readU32Be(buf, pos, bodyEnd);
    const l0 = yield* readU32Be(buf, rc.next, bodyEnd);
    const l1 = yield* readU32Be(buf, l0.next, bodyEnd);
    const l2 = yield* readU32Be(buf, l1.next, bodyEnd);
    const l3 = yield* readU32Be(buf, l2.next, bodyEnd);
    const l4 = yield* readU32Be(buf, l3.next, bodyEnd);
    const s0 = l4.next;
    const s1 = s0 + l0.v;
    const s2 = s1 + l1.v;
    const s3 = s2 + l2.v;
    const s4 = s3 + l3.v;
    const s5 = s4 + l4.v;
    const regs = yield* (s5 > bodyEnd ? err(errTrunc) : decodeRegionColumn(buf, s0, s1, rc.v));
    const tss = yield* decodeTimestampColumn(buf, s1, s2, rc.v);
    const amts = yield* decodeAmountLoop(buf, s2, s3, rc.v, list<number>());
    const lats = yield* decodeLatencyLoop(buf, s3, s4, rc.v, list<number>());
    const acts = yield* decodeActiveLoop(buf, s4, s5, list<boolean>());
    return yield* (acts.len() !== rc.v
      ? err(errTrunc)
      : ok({ rows: assembleRowsLoop(regs, tss, amts, lats, acts, 0, rc.v, acc), next: s5 }));
  });

const decodePartitionsLoop = (
  buf: Bytes,
  pos: Int,
  bodyEnd: Int,
  remaining: Int,
  acc: List<Row>,
): Result<List<Row>, TableErr> =>
  remaining <= 0
    ? (pos === bodyEnd ? ok(acc) : err(errTrunc))
    : Do(function* () {
        const st = yield* decodePartition(buf, pos, bodyEnd, acc);
        return yield* decodePartitionsLoop(buf, st.next, bodyEnd, remaining - 1, st.rows);
      });

const checkTableFrame = (buf: Bytes): Result<Int, TableErr> =>
  buf.length() < 16
    ? err(errTrunc)
    : !buf.startsWith(tableMagic)
      ? err(errMagic)
      : match(buf.int32At(buf.length() - 4), {
          some: (expectedCrc) => {
            const bodyEnd = buf.length() - 4;
            const actual = crc32Range(buf, 0, bodyEnd, allOnesU32);
            return actual === expectedCrc.value.toU32Wrapping() ? ok(bodyEnd) : err(errCrc);
          },
          none: (_) => err(errTrunc),
        });

const decodeTable = (buf: Bytes): Result<List<Row>, TableErr> =>
  Do(function* () {
    const bodyEnd = yield* checkTableFrame(buf);
    const ver = yield* readU16Be(buf, 4, bodyEnd);
    const totalRows = yield* readU32Be(buf, ver.next, bodyEnd);
    const partCnt = yield* readU16Be(buf, totalRows.next, bodyEnd);
    const rows = yield* decodePartitionsLoop(buf, partCnt.next, bodyEnd, partCnt.v, list<Row>());
    return yield* (rows.len() !== totalRows.v ? err(errTrunc) : ok(rows));
  });

// ---- Analytical Query Engine using List Compute Kernels ----

const sampleRunningSum = (rs: List<Int>, idx: Int, n: Int, acc: Int): Int =>
  idx < n ? sampleRunningSum(rs, idx + 100, n, acc + rs.at(idx)) : acc;

const regionSummary = (reg: string, grp: List<Row>): string => {
  const amts = grp.map((r) => r.amount);
  const lats = grp.map((r) => r.latency);
  const amtSum = amts.sum();
  const amtMean = amts.mean().orElse(0.0);
  const latMin = lats.minimum().orElse(0.0);
  const latMax = lats.maximum().orElse(0.0);
  const actCnt = grp.count((r) => r.active);
  return `${reg}:${grp.len().show()}/${actCnt.show()}/${amtSum.toFixed(2)}/${amtMean.toFixed(2)}/${latMin.toFixed(3)}..${latMax.toFixed(3)}`;
};

const runAnalytics = (rows: List<Row>): string => {
  const byRegion = rows.groupBy((r) => r.region);
  const regLines = byRegion.keys().map((k) => regionSummary(k, byRegion.get(k).orElse(list<Row>())));
  const allLats = rows.map((r) => r.latency);
  const allAmtCents = rows.map((r) => (r.amount * 100.0).round().toInt().orElse(0));
  const allAmts = rows.map((r) => r.amount);
  const hist = allLats.histogram(0.0, 200.0, 10);
  const sortedLats = allLats.sorted();
  const p50 = sortedLats.at(7500);
  const p95 = sortedLats.at(14250);
  const latMean = allLats.mean().orElse(0.0);
  const runCents = allAmtCents.runningSum();
  const runAmts = allAmts.runningSum();
  const runCheck = sampleRunningSum(runCents, 0, runCents.len(), 0);
  const runEnd = runAmts.last().orElse(0.0);
  const histStr = join(hist.map((c) => c.show()), ",");
  return `hist=[${histStr}] latMean=${latMean.toFixed(3)} p50=${p50.toFixed(3)} p95=${p95.toFixed(3)} runEnd=${runEnd.toFixed(2)} runChk=${runCheck.show()} regions=[${join(regLines, ";")}]`;
};

const errTag = (r: Result<List<Row>, TableErr>): string =>
  match(r, { ok: (_) => "ok", err: (e) => e.error.tag });

const checkErrors = (goodBin: Bytes): string => {
  const badMagic = utf8("NOPE").concat(goodBin.slice(4, goodBin.length()));
  const trunc = goodBin.slice(0, 10);
  const lastIdx = goodBin.length() - 1;
  const badCrc = goodBin.slice(0, lastIdx).concat(byteOf(goodBin.at(lastIdx).orElse(0).xor(255).toByteWrapping()));
  return join(list(errTag(decodeTable(badMagic)), errTag(decodeTable(trunc)), errTag(decodeTable(badCrc))), ",");
};

type QueryRound = {
  readonly rows: Int;
  readonly colBytes: Int;
  readonly crc: U32;
  readonly losslessCount: Int;
  readonly lastQuery: string;
  readonly lastBin: Bytes;
};

const stepPipeline = (csv: string, acc: QueryRound): QueryRound =>
  match(parseCsv(csv), {
    ok: (parsed) => {
      const bin = encodeTable(parsed.value);
      const crc = crc32Range(bin, 0, bin.length() - 4, allOnesU32);
      return match(decodeTable(bin), {
        ok: (decoded) => {
          const lossless = decoded.value === parsed.value;
          const query = runAnalytics(decoded.value);
          return {
            rows: decoded.value.len(),
            colBytes: bin.length(),
            crc: crc,
            losslessCount: acc.losslessCount + (lossless ? 1 : 0),
            lastQuery: query,
            lastBin: bin,
          };
        },
        err: (_) => acc,
      });
    },
    err: (_) => acc,
  });

const runPipelineRounds = (csv: string, rounds: Int, acc: QueryRound): QueryRound =>
  rounds <= 0 ? acc : runPipelineRounds(csv, rounds - 1, stepPipeline(csv, acc));

const run = (): string => {
  const csv = buildCsv(15000);
  const csvBytes = utf8(csv).length();
  const res = runPipelineRounds(csv, 4, {
    rows: 0,
    colBytes: 0,
    crc: zeroU32,
    losslessCount: 0,
    lastQuery: "",
    lastBin: noBytes,
  });
  const errs = checkErrors(res.lastBin);
  return `rows=${res.rows.show()} csvBytes=${csvBytes.show()} colBytes=${res.colBytes.show()} lossless=${res.losslessCount.show()}/4 crc32=${res.crc.show()} errs=${errs} ${res.lastQuery}`;
};

export const main: Main = run();
