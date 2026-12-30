// Full RFC 8949 CBOR Binary Encoder & Decoder in pure TypeStrict.
// Exercises Bytes, Byte, Integer<"u16">, Integer<"u32">, word16be, word32be,
// packBytes, joinBytes, sealed recursive CborVal union, Do-notation Result error
// propagation, and exhaustive match for recursive encoding & canonical equality.

type U16 = Integer<"u16">;
type U32 = Integer<"u32">;

type CborEntry = { readonly key: CborVal; readonly value: CborVal };

type CborVal =
  | { readonly tag: "uint"; readonly value: Int }
  | { readonly tag: "nint"; readonly value: Int }
  | { readonly tag: "bytes"; readonly value: Bytes }
  | { readonly tag: "text"; readonly value: string }
  | { readonly tag: "array"; readonly items: List<CborVal> }
  | { readonly tag: "map"; readonly entries: List<CborEntry> }
  | { readonly tag: "bool"; readonly value: boolean }
  | { readonly tag: "null" };

type CborErr =
  | { readonly tag: "eof" }
  | { readonly tag: "invalidUtf8" }
  | { readonly tag: "badHeader" };

type HeadDecoded = { readonly arg: Int; readonly next: Int };
type ValDecoded = { readonly value: CborVal; readonly next: Int };
type ListDecoded = { readonly items: List<CborVal>; readonly next: Int };
type MapDecoded = { readonly entries: List<CborEntry>; readonly next: Int };

const errEof: CborErr = { tag: "eof" };
const errUtf8: CborErr = { tag: "invalidUtf8" };
const errHead: CborErr = { tag: "badHeader" };

const mkUint = (value: Int): CborVal => ({ tag: "uint", value: value });
const mkNint = (value: Int): CborVal => ({ tag: "nint", value: value });
const mkBytes = (value: Bytes): CborVal => ({ tag: "bytes", value: value });
const mkText = (value: string): CborVal => ({ tag: "text", value: value });
const mkArr = (items: List<CborVal>): CborVal => ({ tag: "array", items: items });
const mkMap = (entries: List<CborEntry>): CborVal => ({ tag: "map", entries: entries });
const mkBool = (value: boolean): CborVal => ({ tag: "bool", value: value });
const mkNull: CborVal = { tag: "null" };

// ---- RFC 8949 CBOR Encoder ----

const encodeHead64 = (mt: Int, arg: Int): Bytes => {
  const hi: U32 = arg.shiftRight(32).toU32Wrapping();
  const lo: U32 = arg.toU32Wrapping();
  return joinBytes(list<Bytes>(byteOf(mt.or(27).toByteWrapping()), word32be(hi), word32be(lo)));
};

const encodeHead16 = (mt: Int, arg: Int): Bytes => {
  const v16: U16 = arg.toU16Wrapping();
  return byteOf(mt.or(25).toByteWrapping()).concat(word16be(v16));
};

const encodeHead32 = (mt: Int, arg: Int): Bytes => {
  const v32: U32 = arg.toU32Wrapping();
  return byteOf(mt.or(26).toByteWrapping()).concat(word32be(v32));
};

const encodeHead = (major: Int, arg: Int): Bytes => {
  const mt = major.shiftLeft(5);
  return arg < 24
    ? byteOf(mt.or(arg).toByteWrapping())
    : arg <= 255
      ? packBytes(list<Byte>(mt.or(24).toByteWrapping(), arg.toByteWrapping()))
      : arg <= 65535
        ? encodeHead16(mt, arg)
        : arg <= 4294967295
          ? encodeHead32(mt, arg)
          : encodeHead64(mt, arg);
};

const encodeArrayItems = (items: List<CborVal>, idx: Int, n: Int, acc: List<Bytes>): List<Bytes> =>
  idx < n ? encodeArrayItems(items, idx + 1, n, encodeInto(items.at(idx), acc)) : acc;

const encodeMapEntries = (entries: List<CborEntry>, idx: Int, n: Int, acc: List<Bytes>): List<Bytes> =>
  idx < n
    ? encodeMapEntries(entries, idx + 1, n, encodeInto(entries.at(idx).value, encodeInto(entries.at(idx).key, acc)))
    : acc;

const encodeInto = (v: CborVal, acc: List<Bytes>): List<Bytes> =>
  match(v, {
    uint: (u) => acc.append(encodeHead(0, u.value)),
    nint: (n) => acc.append(encodeHead(1, -1 - n.value)),
    bytes: (b) => acc.append(encodeHead(2, b.value.length())).append(b.value),
    text: (t) => {
      const raw = utf8(t.value);
      return acc.append(encodeHead(3, raw.length())).append(raw);
    },
    array: (a) => encodeArrayItems(a.items, 0, a.items.len(), acc.append(encodeHead(4, a.items.len()))),
    map: (m) => encodeMapEntries(m.entries, 0, m.entries.len(), acc.append(encodeHead(5, m.entries.len()))),
    bool: (b) => acc.append(byteOf(b.value ? 245 : 244)),
    null: (_) => acc.append(byteOf(246)),
  });

const encodeCbor = (v: CborVal): Bytes => joinBytes(encodeInto(v, list<Bytes>()));

// ---- RFC 8949 CBOR Decoder with Do-notation Result blocks ----

const readU8 = (buf: Bytes, pos: Int): Result<HeadDecoded, CborErr> =>
  match(buf.at(pos), {
    some: (b) => ok({ arg: b.value, next: pos + 1 }),
    none: (_) => err(errEof),
  });

const readU16 = (buf: Bytes, pos: Int): Result<HeadDecoded, CborErr> =>
  match(buf.int16At(pos), {
    some: (v) => ok({ arg: v.value.and(65535), next: pos + 2 }),
    none: (_) => err(errEof),
  });

const readU32 = (buf: Bytes, pos: Int): Result<HeadDecoded, CborErr> =>
  match(buf.int32At(pos), {
    some: (v) => ok({ arg: v.value.and(4294967295), next: pos + 4 }),
    none: (_) => err(errEof),
  });

const checkNonNeg64 = (hi: Int, lo: Int, next: Int): Result<HeadDecoded, CborErr> =>
  hi >= 2147483648 ? err(errHead) : ok({ arg: hi.shiftLeft(32).or(lo), next: next });

const readU64 = (buf: Bytes, pos: Int): Result<HeadDecoded, CborErr> =>
  Do(function* () {
    const hi = yield* readU32(buf, pos);
    const lo = yield* readU32(buf, hi.next);
    return yield* checkNonNeg64(hi.arg, lo.arg, lo.next);
  });

const readArg = (buf: Bytes, pos: Int, ai: Int): Result<HeadDecoded, CborErr> =>
  ai < 24
    ? ok({ arg: ai, next: pos })
    : ai === 24
      ? readU8(buf, pos)
      : ai === 25
        ? readU16(buf, pos)
        : ai === 26
          ? readU32(buf, pos)
          : ai === 27
            ? readU64(buf, pos)
            : err(errHead);

const readSlice = (buf: Bytes, pos: Int, len: Int): Result<{ readonly data: Bytes; readonly next: Int }, CborErr> =>
  len < 0 || pos + len > buf.length()
    ? err(errEof)
    : ok({ data: buf.slice(pos, pos + len), next: pos + len });

const decodeUtf8 = (raw: Bytes): Result<string, CborErr> =>
  match(raw.text(), {
    some: (s) => ok(s.value),
    none: (_) => err(errUtf8),
  });

const decodeArrayLoop = (buf: Bytes, pos: Int, remaining: Int, acc: List<CborVal>): Result<ListDecoded, CborErr> =>
  remaining <= 0
    ? ok({ items: acc, next: pos })
    : Do(function* () {
        const item = yield* decodeAt(buf, pos);
        return yield* decodeArrayLoop(buf, item.next, remaining - 1, acc.append(item.value));
      });

const decodeMapLoop = (buf: Bytes, pos: Int, remaining: Int, acc: List<CborEntry>): Result<MapDecoded, CborErr> =>
  remaining <= 0
    ? ok({ entries: acc, next: pos })
    : Do(function* () {
        const k = yield* decodeAt(buf, pos);
        const v = yield* decodeAt(buf, k.next);
        return yield* decodeMapLoop(buf, v.next, remaining - 1, acc.append({ key: k.value, value: v.value }));
      });

const decodeUint = (buf: Bytes, pos: Int, ai: Int): Result<ValDecoded, CborErr> =>
  Do(function* () {
    const a = yield* readArg(buf, pos, ai);
    return { value: mkUint(a.arg), next: a.next };
  });

const decodeNint = (buf: Bytes, pos: Int, ai: Int): Result<ValDecoded, CborErr> =>
  Do(function* () {
    const a = yield* readArg(buf, pos, ai);
    return { value: mkNint(-1 - a.arg), next: a.next };
  });

const decodeBytes = (buf: Bytes, pos: Int, ai: Int): Result<ValDecoded, CborErr> =>
  Do(function* () {
    const a = yield* readArg(buf, pos, ai);
    const sl = yield* readSlice(buf, a.next, a.arg);
    return { value: mkBytes(sl.data), next: sl.next };
  });

const decodeText = (buf: Bytes, pos: Int, ai: Int): Result<ValDecoded, CborErr> =>
  Do(function* () {
    const a = yield* readArg(buf, pos, ai);
    const sl = yield* readSlice(buf, a.next, a.arg);
    const s = yield* decodeUtf8(sl.data);
    return { value: mkText(s), next: sl.next };
  });

const decodeArray = (buf: Bytes, pos: Int, ai: Int): Result<ValDecoded, CborErr> =>
  Do(function* () {
    const a = yield* readArg(buf, pos, ai);
    const arr = yield* decodeArrayLoop(buf, a.next, a.arg, list<CborVal>());
    return { value: mkArr(arr.items), next: arr.next };
  });

const decodeMap = (buf: Bytes, pos: Int, ai: Int): Result<ValDecoded, CborErr> =>
  Do(function* () {
    const a = yield* readArg(buf, pos, ai);
    const m = yield* decodeMapLoop(buf, a.next, a.arg, list<CborEntry>());
    return { value: mkMap(m.entries), next: m.next };
  });

const decodeSimple = (pos: Int, ai: Int): Result<ValDecoded, CborErr> =>
  ai === 20
    ? ok({ value: mkBool(false), next: pos })
    : ai === 21
      ? ok({ value: mkBool(true), next: pos })
      : ai === 22
        ? ok({ value: mkNull, next: pos })
        : err(errHead);

const decodeMajor = (buf: Bytes, pos: Int, major: Int, ai: Int): Result<ValDecoded, CborErr> =>
  major === 0
    ? decodeUint(buf, pos, ai)
    : major === 1
      ? decodeNint(buf, pos, ai)
      : major === 2
        ? decodeBytes(buf, pos, ai)
        : major === 3
          ? decodeText(buf, pos, ai)
          : major === 4
            ? decodeArray(buf, pos, ai)
            : major === 5
              ? decodeMap(buf, pos, ai)
              : major === 7
                ? decodeSimple(pos, ai)
                : err(errHead);

const decodeAt = (buf: Bytes, pos: Int): Result<ValDecoded, CborErr> =>
  Do(function* () {
    const head = yield* readU8(buf, pos);
    return yield* decodeMajor(buf, head.next, head.arg.shiftRight(5), head.arg.and(31));
  });

const checkFinished = (res: ValDecoded, total: Int): Result<CborVal, CborErr> =>
  res.next === total ? ok(res.value) : err(errHead);

const decodeCbor = (buf: Bytes): Result<CborVal, CborErr> =>
  Do(function* () {
    const res = yield* decodeAt(buf, 0);
    return yield* checkFinished(res, buf.length());
  });

// ---- Canonical Recursive Equality via match ----

const listEqual = (a: List<CborVal>, b: List<CborVal>, idx: Int, n: Int): boolean =>
  idx >= n ? true : cborEqual(a.at(idx), b.at(idx)) ? listEqual(a, b, idx + 1, n) : false;

const mapEqual = (a: List<CborEntry>, b: List<CborEntry>, idx: Int, n: Int): boolean =>
  idx >= n
    ? true
    : cborEqual(a.at(idx).key, b.at(idx).key) && cborEqual(a.at(idx).value, b.at(idx).value)
      ? mapEqual(a, b, idx + 1, n)
      : false;

const cborEqual = (a: CborVal, b: CborVal): boolean =>
  match(a, {
    uint: (ua) => match(b, { uint: (ub) => ua.value === ub.value, _: (_) => false }),
    nint: (na) => match(b, { nint: (nb) => na.value === nb.value, _: (_) => false }),
    bytes: (ba) => match(b, { bytes: (bb) => ba.value === bb.value, _: (_) => false }),
    text: (ta) => match(b, { text: (tb) => ta.value === tb.value, _: (_) => false }),
    array: (aa) =>
      match(b, {
        array: (ab) => aa.items.len() === ab.items.len() && listEqual(aa.items, ab.items, 0, aa.items.len()),
        _: (_) => false,
      }),
    map: (ma) =>
      match(b, {
        map: (mb) => ma.entries.len() === mb.entries.len() && mapEqual(ma.entries, mb.entries, 0, ma.entries.len()),
        _: (_) => false,
      }),
    bool: (ba) => match(b, { bool: (bb) => ba.value === bb.value, _: (_) => false }),
    null: (_) => match(b, { null: (_) => true, _: (_) => false }),
  });

// ---- Telemetry Document Generator & Metrics ----

type DocStats = {
  readonly nodes: Int;
  readonly uintSum: Int;
  readonly nintSum: Int;
  readonly byteCount: Int;
};

const walkStats = (v: CborVal, s: DocStats): DocStats => {
  const base: DocStats = { nodes: s.nodes + 1, uintSum: s.uintSum, nintSum: s.nintSum, byteCount: s.byteCount };
  return match(v, {
    uint: (u) => ({ nodes: base.nodes, uintSum: base.uintSum + u.value, nintSum: base.nintSum, byteCount: base.byteCount }),
    nint: (n) => ({ nodes: base.nodes, uintSum: base.uintSum, nintSum: base.nintSum + n.value, byteCount: base.byteCount }),
    bytes: (b) => ({ nodes: base.nodes, uintSum: base.uintSum, nintSum: base.nintSum, byteCount: base.byteCount + b.value.length() }),
    text: (t) => ({ nodes: base.nodes, uintSum: base.uintSum, nintSum: base.nintSum, byteCount: base.byteCount + t.value.length() }),
    array: (a) => a.items.fold(base, (acc, item) => walkStats(item, acc)),
    map: (m) => m.entries.fold(base, (acc, e) => walkStats(e.value, walkStats(e.key, acc))),
    bool: (_) => base,
    null: (_) => base,
  });
};

const regions = list("us-east", "us-west", "eu-central", "ap-south", "ca-central");
const services = list("ingest", "router", "storage", "billing", "auth-α", "search-β");

const makeBlobBytes = (seed: Int, idx: Int, len: Int, acc: List<Byte>): List<Byte> =>
  idx < len
    ? makeBlobBytes(seed, idx + 1, len, acc.append(((seed * 31 + idx * 17 + 7) % 256).toByteWrapping()))
    : acc;

const ops = list("db.query", "rpc.call", "cache.get", "auth.verify", "queue.push");

const makeSpan = (docIdx: Int, spanIdx: Int): CborVal => {
  const seed = docIdx * 7 + spanIdx * 13;
  const payload = packBytes(makeBlobBytes(seed, 0, 10 + (seed % 12), list<Byte>()));
  return mkMap(list<CborEntry>(
    { key: mkText("spanId"), value: mkUint(10000 + seed * 37) },
    { key: mkText("skew"), value: mkNint(-1 - ((seed * 89) % 4096)) },
    { key: mkText("op"), value: mkText(ops.at(seed % 5)) },
    { key: mkText("ok"), value: mkBool(seed % 7 !== 0) },
    { key: mkText("payload"), value: mkBytes(payload) },
    {
      key: mkText("attrs"),
      value: mkMap(list<CborEntry>(
        { key: mkText("code"), value: mkUint(200 + (seed % 5) * 100) },
        { key: mkText("retry"), value: mkUint(seed % 4) },
        { key: mkText("hist"), value: mkArr(list<CborVal>(mkUint(seed % 23), mkNint(-1 - (seed % 100)), mkUint(500 + seed % 2000))) },
      )),
    },
  ));
};

const makeSpans = (docIdx: Int, j: Int, count: Int, acc: List<CborVal>): List<CborVal> =>
  j < count ? makeSpans(docIdx, j + 1, count, acc.append(makeSpan(docIdx, j))) : acc;

const makeDoc = (i: Int): CborVal => {
  const blobLen = 8 + (i % 16);
  const blob = packBytes(makeBlobBytes(i, 0, blobLen, list<Byte>()));
  const svc = services.at(i % 6);
  const reg = regions.at((i * 3) % 5);
  const negDelta = -1 - ((i * 131 + 19) % 70000);
  const negSmall = -1 - (i % 24);
  const ts = 1700000000000 + i * 1000;
  const note: CborVal = i % 5 === 0 ? mkNull : mkText(`evt-${i.show()}-${svc}`);
  const meta = mkMap(list<CborEntry>(
    { key: mkText("region"), value: mkText(reg) },
    { key: mkText("retries"), value: mkUint(i % 7) },
    { key: mkText("flags"), value: mkArr(list<CborVal>(mkUint(i % 256), mkNint(-1 - (i % 300)), mkBool(i % 2 === 0))) },
  ));
  const readings = mkArr(list<CborVal>(
    mkUint(i % 24),
    mkUint(1000 + (i * 97) % 60000),
    mkNint(negSmall),
    mkNint(negDelta),
    mkBool(i % 3 !== 0),
    mkText(`tag:${(i % 41).show()}`),
  ));
  return mkMap(list<CborEntry>(
    { key: mkText("id"), value: mkUint(100000 + i * 7919) },
    { key: mkText("ts"), value: mkUint(ts) },
    { key: mkText("delta"), value: mkNint(negDelta) },
    { key: mkText("service"), value: mkText(svc) },
    { key: mkText("ok"), value: mkBool(i % 4 !== 0) },
    { key: mkText("note"), value: note },
    { key: mkText("blob"), value: mkBytes(blob) },
    { key: mkText("readings"), value: readings },
    { key: mkText("meta"), value: meta },
    { key: mkText("spans"), value: mkArr(makeSpans(i, 0, 8, list<CborVal>())) },
  ));
};

const fnvPrime: U32 = 16777619;
const fnvOffset: U32 = 2166136261;

const fnvUpdate = (buf: Bytes, idx: Int, n: Int, h: U32): U32 =>
  idx < n
    ? fnvUpdate(buf, idx + 1, n, h.xor(buf.at(idx).orElse(0).toU32Wrapping()).mulWrapping(fnvPrime))
    : h;

type BenchAcc = {
  readonly encodedBytes: Int;
  readonly matched: Int;
  readonly stats: DocStats;
  readonly checksum: U32;
};

const stepDoc = (i: Int, acc: BenchAcc): BenchAcc => {
  const doc = makeDoc(i);
  const wire = encodeCbor(doc);
  const h = fnvUpdate(wire, 0, wire.length(), acc.checksum);
  return match(decodeCbor(wire), {
    ok: (dec) => ({
      encodedBytes: acc.encodedBytes + wire.length(),
      matched: acc.matched + (cborEqual(doc, dec.value) ? 1 : 0),
      stats: walkStats(dec.value, acc.stats),
      checksum: h,
    }),
    err: (_) => ({
      encodedBytes: acc.encodedBytes + wire.length(),
      matched: acc.matched,
      stats: acc.stats,
      checksum: h,
    }),
  });
};

const runDocs = (i: Int, n: Int, acc: BenchAcc): BenchAcc =>
  i < n ? runDocs(i + 1, n, stepDoc(i, acc)) : acc;

const errTag = (r: Result<CborVal, CborErr>): string =>
  match(r, {
    ok: (_) => "ok",
    err: (e) => e.error.tag,
  });

const checkErrors = (): string => {
  const truncated = packBytes(list<Byte>(26, 0, 1));
  const badUtf8 = packBytes(list<Byte>(98, 255, 254));
  const badHead = packBytes(list<Byte>(255));
  return join(list(errTag(decodeCbor(truncated)), errTag(decodeCbor(badUtf8)), errTag(decodeCbor(badHead))), ",");
};

const run = (): string => {
  const res = runDocs(0, 2500, {
    encodedBytes: 0,
    matched: 0,
    stats: { nodes: 0, uintSum: 0, nintSum: 0, byteCount: 0 },
    checksum: fnvOffset,
  });
  const errs = checkErrors();
  return `docs=2500 encodedBytes=${res.encodedBytes.show()} nodes=${res.stats.nodes.show()} matched=${res.matched.show()} uintSum=${res.stats.uintSum.show()} nintSum=${res.stats.nintSum.show()} byteCount=${res.stats.byteCount.show()} checksum=${res.checksum.show()} errs=${errs}`;
};

export const main: Main = run();
