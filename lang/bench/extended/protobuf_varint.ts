// Protocol Buffers binary wire-format encoder, decoder, unknown-field skipper,
// lens-based transformation (field(...)), and multi-error validation (validate(...)).
// Supports wire types 0 (varint + ZigZag sint64), 1 (fixed64), 2 (length-delimited:
// UTF-8 strings, packed repeated varints, nested submessages), and 5 (fixed32).

type U32 = Integer<"u32">;
type U64 = Integer<"u64">;

type ProtoHeader = {
  readonly seq: Int;
  readonly traceId: U64;
  readonly host: string;
  readonly ipHash: U32;
};

type ProtoMetrics = {
  readonly deltaUs: Int;
  readonly crc: U32;
  readonly samples: List<Int>;
  readonly bitmap: U64;
};

type TelemetryMsg = {
  readonly header: ProtoHeader;
  readonly metrics: ProtoMetrics;
  readonly severity: Int;
  readonly service: string;
  readonly clockSkewNs: Int;
  readonly flags: U32;
  readonly epochNs: U64;
  readonly deltas: List<Int>;
};

type WireErr =
  | { readonly tag: "eof" }
  | { readonly tag: "varintOverflow" }
  | { readonly tag: "badWireType" }
  | { readonly tag: "invalidUtf8" }
  | { readonly tag: "badLength" };

const errEof: WireErr = { tag: "eof" };
const errVarint: WireErr = { tag: "varintOverflow" };
const errWire: WireErr = { tag: "badWireType" };
const errUtf8: WireErr = { tag: "invalidUtf8" };
const errLen: WireErr = { tag: "badLength" };

const zero64: U64 = 0;
const one64: U64 = 1;
const low7Mask64: U64 = 127;
const contBit64: U64 = 128;

// ---- ZigZag & Wire Encoding Primitives ----

const zigzagEncode = (n: Int): U64 =>
  n.shiftLeft(1).xor(n < 0 ? -1 : 0).toU64Wrapping();

const zigzagDecode = (u: U64): Int =>
  u.shiftRight(1).toIntWrapping().xor(u.and(one64) !== zero64 ? -1 : 0);

const varintBytesLoop = (v: U64, acc: List<Byte>): List<Byte> => {
  const rest = v.shiftRight(7);
  return rest === zero64
    ? acc.append(v.and(low7Mask64).toByteWrapping())
    : varintBytesLoop(rest, acc.append(v.and(low7Mask64).or(contBit64).toByteWrapping()));
};

const encodeVarintU64 = (v: U64): Bytes => packBytes(varintBytesLoop(v, list<Byte>()));

const encodeVarintInt = (v: Int): Bytes => encodeVarintU64(v.toU64Wrapping());

const encodeTag = (fieldNum: Int, wireType: Int): Bytes =>
  encodeVarintInt(fieldNum.shiftLeft(3).or(wireType));

const encodeFixed32 = (v: U32): Bytes =>
  packBytes(list<Byte>(
    v.toByteWrapping(),
    v.shiftRight(8).toByteWrapping(),
    v.shiftRight(16).toByteWrapping(),
    v.shiftRight(24).toByteWrapping(),
  ));

const encodeFixed64 = (v: U64): Bytes =>
  packBytes(list<Byte>(
    v.toByteWrapping(),
    v.shiftRight(8).toByteWrapping(),
    v.shiftRight(16).toByteWrapping(),
    v.shiftRight(24).toByteWrapping(),
    v.shiftRight(32).toByteWrapping(),
    v.shiftRight(40).toByteWrapping(),
    v.shiftRight(48).toByteWrapping(),
    v.shiftRight(56).toByteWrapping(),
  ));

const encodeLenDelim = (fieldNum: Int, payload: Bytes): Bytes =>
  joinBytes(list<Bytes>(encodeTag(fieldNum, 2), encodeVarintInt(payload.length()), payload));

const encodeStringField = (fieldNum: Int, s: string): Bytes =>
  encodeLenDelim(fieldNum, utf8(s));

const encodePackedVarintsLoop = (xs: List<Int>, idx: Int, n: Int, acc: List<Byte>): List<Byte> =>
  idx < n
    ? encodePackedVarintsLoop(xs, idx + 1, n, varintBytesLoop(xs.at(idx).toU64Wrapping(), acc))
    : acc;

const encodePackedZigZagLoop = (xs: List<Int>, idx: Int, n: Int, acc: List<Byte>): List<Byte> =>
  idx < n
    ? encodePackedZigZagLoop(xs, idx + 1, n, varintBytesLoop(zigzagEncode(xs.at(idx)), acc))
    : acc;

const encodeHeader = (h: ProtoHeader): Bytes =>
  joinBytes(list<Bytes>(
    encodeTag(1, 0), encodeVarintInt(h.seq),
    encodeTag(2, 1), encodeFixed64(h.traceId),
    encodeStringField(3, h.host),
    encodeTag(4, 5), encodeFixed32(h.ipHash),
  ));

const encodeMetrics = (m: ProtoMetrics): Bytes => {
  const packed = packBytes(encodePackedVarintsLoop(m.samples, 0, m.samples.len(), list<Byte>()));
  return joinBytes(list<Bytes>(
    encodeTag(1, 0), encodeVarintU64(zigzagEncode(m.deltaUs)),
    encodeTag(2, 5), encodeFixed32(m.crc),
    encodeLenDelim(3, packed),
    encodeTag(4, 1), encodeFixed64(m.bitmap),
  ));
};

const encodeTelemetry = (msg: TelemetryMsg, withUnknown: boolean): Bytes => {
  const packedDeltas = packBytes(encodePackedZigZagLoop(msg.deltas, 0, msg.deltas.len(), list<Byte>()));
  const base = list<Bytes>(
    encodeLenDelim(1, encodeHeader(msg.header)),
    encodeLenDelim(2, encodeMetrics(msg.metrics)),
    encodeTag(3, 0), encodeVarintInt(msg.severity),
    encodeStringField(4, msg.service),
    encodeTag(5, 0), encodeVarintU64(zigzagEncode(msg.clockSkewNs)),
    encodeTag(6, 5), encodeFixed32(msg.flags),
    encodeTag(7, 1), encodeFixed64(msg.epochNs),
    encodeLenDelim(8, packedDeltas),
  );
  return withUnknown
    ? joinBytes(base.concat(list<Bytes>(
        encodeTag(99, 0), encodeVarintInt(1234567),
        encodeTag(100, 1), encodeFixed64(msg.epochNs.xor(one64)),
        encodeStringField(101, "unknown-extension-payload"),
        encodeTag(102, 5), encodeFixed32(msg.flags.xor(255)),
      )))
    : joinBytes(base);
};

// ---- Wire Decoding Primitives & Unknown-Field Skipper ----

type DecU64 = { readonly value: U64; readonly next: Int };
type DecU32 = { readonly value: U32; readonly next: Int };
type DecBytes = { readonly data: Bytes; readonly next: Int };

const decodeVarintLoop = (buf: Bytes, pos: Int, end: Int, shift: Int, acc: U64): Result<DecU64, WireErr> =>
  shift >= 64
    ? err(errVarint)
    : pos >= end
      ? err(errEof)
      : match(buf.at(pos), {
          some: (b) => {
            const raw = b.value;
            const part = raw.and(127).toU64Wrapping().shiftLeft(shift);
            const nextAcc = acc.or(part);
            return raw.and(128) === 0
              ? ok({ value: nextAcc, next: pos + 1 })
              : decodeVarintLoop(buf, pos + 1, end, shift + 7, nextAcc);
          },
          none: (_) => err(errEof),
        });

const decodeVarint = (buf: Bytes, pos: Int, end: Int): Result<DecU64, WireErr> =>
  decodeVarintLoop(buf, pos, end, 0, zero64);

const decodeFixed32 = (buf: Bytes, pos: Int, end: Int): Result<DecU32, WireErr> =>
  pos + 4 > end
    ? err(errEof)
    : ok({
        value: buf.at(pos).orElse(0).toU32Wrapping()
          .or(buf.at(pos + 1).orElse(0).toU32Wrapping().shiftLeft(8))
          .or(buf.at(pos + 2).orElse(0).toU32Wrapping().shiftLeft(16))
          .or(buf.at(pos + 3).orElse(0).toU32Wrapping().shiftLeft(24)),
        next: pos + 4,
      });

const decodeFixed64 = (buf: Bytes, pos: Int, end: Int): Result<DecU64, WireErr> =>
  pos + 8 > end
    ? err(errEof)
    : Do(function* () {
        const lo = yield* decodeFixed32(buf, pos, end);
        const hi = yield* decodeFixed32(buf, pos + 4, end);
        return { value: lo.value.toU64().or(hi.value.toU64().shiftLeft(32)), next: pos + 8 };
      });

const decodeLenDelim = (buf: Bytes, pos: Int, end: Int): Result<DecBytes, WireErr> =>
  Do(function* () {
    const l = yield* decodeVarint(buf, pos, end);
    const n = l.value.toIntWrapping();
    return yield* (n < 0 || l.next + n > end
      ? err(errLen)
      : ok({ data: buf.slice(l.next, l.next + n), next: l.next + n }));
  });

const decodeUtf8 = (b: Bytes): Result<string, WireErr> =>
  match(b.text(), {
    some: (s) => ok(s.value),
    none: (_) => err(errUtf8),
  });

const skipUnknownField = (buf: Bytes, pos: Int, end: Int, wireType: Int): Result<Int, WireErr> =>
  wireType === 0
    ? decodeVarint(buf, pos, end).map((r) => r.next)
    : wireType === 1
      ? (pos + 8 > end ? err(errEof) : ok(pos + 8))
      : wireType === 2
        ? decodeLenDelim(buf, pos, end).map((r) => r.next)
        : wireType === 5
          ? (pos + 4 > end ? err(errEof) : ok(pos + 4))
          : err(errWire);

const decodePackedVarints = (buf: Bytes, pos: Int, end: Int, acc: List<Int>): Result<List<Int>, WireErr> =>
  pos >= end
    ? ok(acc)
    : Do(function* () {
        const v = yield* decodeVarint(buf, pos, end);
        return yield* decodePackedVarints(buf, v.next, end, acc.append(v.value.toIntWrapping()));
      });

const decodePackedZigZag = (buf: Bytes, pos: Int, end: Int, acc: List<Int>): Result<List<Int>, WireErr> =>
  pos >= end
    ? ok(acc)
    : Do(function* () {
        const v = yield* decodeVarint(buf, pos, end);
        return yield* decodePackedZigZag(buf, v.next, end, acc.append(zigzagDecode(v.value)));
      });

// ---- Message Decoders ----

const zeroU32: U32 = 0;

const emptyHeader: ProtoHeader = { seq: 0, traceId: zero64, host: "", ipHash: zeroU32 };
const emptyMetrics: ProtoMetrics = { deltaUs: 0, crc: zeroU32, samples: list<Int>(), bitmap: zero64 };
const emptyMsg: TelemetryMsg = {
  header: emptyHeader,
  metrics: emptyMetrics,
  severity: 0,
  service: "",
  clockSkewNs: 0,
  flags: zeroU32,
  epochNs: zero64,
  deltas: list<Int>(),
};

type HeaderStep = { readonly h: ProtoHeader; readonly next: Int };

const stepHeaderField = (buf: Bytes, pos: Int, end: Int, fnum: Int, wt: Int, h: ProtoHeader): Result<HeaderStep, WireErr> =>
  fnum === 1 && wt === 0
    ? decodeVarint(buf, pos, end).map((r) => ({ h: field(h, (x) => x.seq).set(r.value.toIntWrapping()), next: r.next }))
    : fnum === 2 && wt === 1
      ? decodeFixed64(buf, pos, end).map((r) => ({ h: field(h, (x) => x.traceId).set(r.value), next: r.next }))
      : fnum === 3 && wt === 2
        ? Do(function* () {
            const d = yield* decodeLenDelim(buf, pos, end);
            const s = yield* decodeUtf8(d.data);
            return { h: field(h, (x) => x.host).set(s), next: d.next };
          })
        : fnum === 4 && wt === 5
          ? decodeFixed32(buf, pos, end).map((r) => ({ h: field(h, (x) => x.ipHash).set(r.value), next: r.next }))
          : skipUnknownField(buf, pos, end, wt).map((next) => ({ h: h, next: next }));

const decodeHeaderLoop = (buf: Bytes, pos: Int, end: Int, h: ProtoHeader): Result<ProtoHeader, WireErr> =>
  pos >= end
    ? ok(h)
    : Do(function* () {
        const tag = yield* decodeVarint(buf, pos, end);
        const raw = tag.value.toIntWrapping();
        const st = yield* stepHeaderField(buf, tag.next, end, raw.shiftRight(3), raw.and(7), h);
        return yield* decodeHeaderLoop(buf, st.next, end, st.h);
      });

type MetricsStep = { readonly m: ProtoMetrics; readonly next: Int };

const stepMetricsField = (buf: Bytes, pos: Int, end: Int, fnum: Int, wt: Int, m: ProtoMetrics): Result<MetricsStep, WireErr> =>
  fnum === 1 && wt === 0
    ? decodeVarint(buf, pos, end).map((r) => ({ m: field(m, (x) => x.deltaUs).set(zigzagDecode(r.value)), next: r.next }))
    : fnum === 2 && wt === 5
      ? decodeFixed32(buf, pos, end).map((r) => ({ m: field(m, (x) => x.crc).set(r.value), next: r.next }))
      : fnum === 3 && wt === 2
        ? Do(function* () {
            const d = yield* decodeLenDelim(buf, pos, end);
            const xs = yield* decodePackedVarints(d.data, 0, d.data.length(), m.samples);
            return { m: field(m, (x) => x.samples).set(xs), next: d.next };
          })
        : fnum === 4 && wt === 1
          ? decodeFixed64(buf, pos, end).map((r) => ({ m: field(m, (x) => x.bitmap).set(r.value), next: r.next }))
          : skipUnknownField(buf, pos, end, wt).map((next) => ({ m: m, next: next }));

const decodeMetricsLoop = (buf: Bytes, pos: Int, end: Int, m: ProtoMetrics): Result<ProtoMetrics, WireErr> =>
  pos >= end
    ? ok(m)
    : Do(function* () {
        const tag = yield* decodeVarint(buf, pos, end);
        const raw = tag.value.toIntWrapping();
        const st = yield* stepMetricsField(buf, tag.next, end, raw.shiftRight(3), raw.and(7), m);
        return yield* decodeMetricsLoop(buf, st.next, end, st.m);
      });

type MsgStep = { readonly msg: TelemetryMsg; readonly next: Int; readonly skipped: Int };

const stepTelemetryField = (buf: Bytes, pos: Int, end: Int, fnum: Int, wt: Int, msg: TelemetryMsg): Result<MsgStep, WireErr> =>
  fnum === 1 && wt === 2
    ? Do(function* () {
        const d = yield* decodeLenDelim(buf, pos, end);
        const h = yield* decodeHeaderLoop(d.data, 0, d.data.length(), msg.header);
        return { msg: field(msg, (x) => x.header).set(h), next: d.next, skipped: 0 };
      })
    : fnum === 2 && wt === 2
      ? Do(function* () {
          const d = yield* decodeLenDelim(buf, pos, end);
          const m = yield* decodeMetricsLoop(d.data, 0, d.data.length(), msg.metrics);
          return { msg: field(msg, (x) => x.metrics).set(m), next: d.next, skipped: 0 };
        })
      : fnum === 3 && wt === 0
        ? decodeVarint(buf, pos, end).map((r) => ({ msg: field(msg, (x) => x.severity).set(r.value.toIntWrapping()), next: r.next, skipped: 0 }))
        : fnum === 4 && wt === 2
          ? Do(function* () {
              const d = yield* decodeLenDelim(buf, pos, end);
              const s = yield* decodeUtf8(d.data);
              return { msg: field(msg, (x) => x.service).set(s), next: d.next, skipped: 0 };
            })
          : fnum === 5 && wt === 0
            ? decodeVarint(buf, pos, end).map((r) => ({ msg: field(msg, (x) => x.clockSkewNs).set(zigzagDecode(r.value)), next: r.next, skipped: 0 }))
            : fnum === 6 && wt === 5
              ? decodeFixed32(buf, pos, end).map((r) => ({ msg: field(msg, (x) => x.flags).set(r.value), next: r.next, skipped: 0 }))
              : fnum === 7 && wt === 1
                ? decodeFixed64(buf, pos, end).map((r) => ({ msg: field(msg, (x) => x.epochNs).set(r.value), next: r.next, skipped: 0 }))
                : fnum === 8 && wt === 2
                  ? Do(function* () {
                      const d = yield* decodeLenDelim(buf, pos, end);
                      const ds = yield* decodePackedZigZag(d.data, 0, d.data.length(), msg.deltas);
                      return { msg: field(msg, (x) => x.deltas).set(ds), next: d.next, skipped: 0 };
                    })
                  : skipUnknownField(buf, pos, end, wt).map((next) => ({ msg: msg, next: next, skipped: 1 }));

type DecodedTelemetry = { readonly msg: TelemetryMsg; readonly skipped: Int };

const decodeTelemetryLoop = (buf: Bytes, pos: Int, end: Int, msg: TelemetryMsg, skipped: Int): Result<DecodedTelemetry, WireErr> =>
  pos >= end
    ? ok({ msg: msg, skipped: skipped })
    : Do(function* () {
        const tag = yield* decodeVarint(buf, pos, end);
        const raw = tag.value.toIntWrapping();
        const st = yield* stepTelemetryField(buf, tag.next, end, raw.shiftRight(3), raw.and(7), msg);
        return yield* decodeTelemetryLoop(buf, st.next, end, st.msg, skipped + st.skipped);
      });

const decodeTelemetry = (buf: Bytes): Result<DecodedTelemetry, WireErr> =>
  decodeTelemetryLoop(buf, 0, buf.length(), emptyMsg, 0);

// ---- Validation & Lens Transformation ----

type ValidationErr =
  | { readonly tag: "badSeq" }
  | { readonly tag: "badSeverity" }
  | { readonly tag: "badHost" }
  | { readonly tag: "emptySamples" };

const checkSeq = (seq: Int): Result<Int, ValidationErr> =>
  seq >= 0 && seq < 10000000 ? ok(seq) : err({ tag: "badSeq" });

const checkSeverity = (sev: Int): Result<Int, ValidationErr> =>
  sev >= 0 && sev <= 5 ? ok(sev) : err({ tag: "badSeverity" });

const checkHost = (host: string): Result<string, ValidationErr> =>
  host.length() >= 3 ? ok(host) : err({ tag: "badHost" });

const checkSamples = (xs: List<Int>): Result<Int, ValidationErr> =>
  xs.len() > 0 ? ok(xs.len()) : err({ tag: "emptySamples" });

const transformMessage = (m: TelemetryMsg): Result<TelemetryMsg, List<ValidationErr>> =>
  match(validate({
    seq: checkSeq(m.header.seq),
    severity: checkSeverity(m.severity),
    host: checkHost(m.header.host),
    samples: checkSamples(m.metrics.samples),
  }), {
    ok: (v) => {
      const m1 = field(m, (x) => x.header.seq).set(v.value.seq + 1);
      const m2 = field(m1, (x) => x.header.host).set(`${v.value.host}.v2`);
      const m3 = field(m2, (x) => x.metrics.deltaUs).update((d) => d - 37);
      const m4 = field(m3, (x) => x.clockSkewNs).update((k) => k + 125);
      const m5 = field(m4, (x) => x.severity).set((v.value.severity + 1) % 6);
      return ok(m5);
    },
    err: (e) => err(e.error),
  });

// ---- Message Generator & Workload ----

const hosts = list("edge-01", "edge-02", "core-01", "core-02", "gw-eu01", "gw-ap01");
const svcs = list("telemetry", "payments", "catalog", "indexer", "auth-svc");

const makeSamples = (seed: Int, j: Int, count: Int, acc: List<Int>): List<Int> =>
  j < count
    ? makeSamples(seed, j + 1, count, acc.append(10 + ((seed * 17 + j * 131) % 8192)))
    : acc;

const makeDeltas = (seed: Int, j: Int, count: Int, acc: List<Int>): List<Int> =>
  j < count
    ? makeDeltas(seed, j + 1, count, acc.append(((seed * 29 + j * 97) % 2001) - 1000))
    : acc;

const makeMsg = (i: Int): TelemetryMsg => {
  const hiTrace: U64 = (1000 + (i % 997)).toU64Wrapping().shiftLeft(32);
  const loTrace: U64 = (2654435761 + i * 17).toU32Wrapping().toU64();
  const traceId = hiTrace.or(loTrace);
  const ipHash: U32 = (167772161 + i * 257).toU32Wrapping();
  const crc: U32 = (305419896 + i * 4099).toU32Wrapping();
  const hiBmp: U64 = ((i * 73) % 65536).toU64Wrapping().shiftLeft(32);
  const loBmp: U64 = ((i * 9973 + 12345) % 4294967295).toU32Wrapping().toU64();
  const epochNs: U64 = (1700000000 + i).toU64Wrapping().mulWrapping(1000000);
  const sev = i % 250 === 249 ? 99 : i % 6;
  return {
    header: { seq: i, traceId: traceId, host: hosts.at(i % 6), ipHash: ipHash },
    metrics: {
      deltaUs: ((i * 313) % 40001) - 20000,
      crc: crc,
      samples: makeSamples(i, 0, 56, list<Int>()),
      bitmap: hiBmp.or(loBmp),
    },
    severity: sev,
    service: svcs.at((i * 3) % 5),
    clockSkewNs: ((i * 919) % 2000001) - 1000000,
    flags: (i * 131071 + 42).toU32Wrapping(),
    epochNs: epochNs,
    deltas: makeDeltas(i, 0, 44, list<Int>()),
  };
};

const fnvPrime: U32 = 16777619;
const fnvOffset: U32 = 2166136261;

const fnvUpdate = (buf: Bytes, idx: Int, n: Int, h: U32): U32 =>
  idx < n
    ? fnvUpdate(buf, idx + 1, n, h.xor(buf.at(idx).orElse(0).toU32Wrapping()).mulWrapping(fnvPrime))
    : h;

type BenchAcc = {
  readonly wire1Bytes: Int;
  readonly wire2Bytes: Int;
  readonly validCount: Int;
  readonly invalidCount: Int;
  readonly skippedFields: Int;
  readonly roundTripOk: Int;
  readonly sampleSum: Int;
  readonly deltaSum: Int;
  readonly checksum: U32;
};

const stepMsg = (i: Int, acc: BenchAcc): BenchAcc => {
  const orig = makeMsg(i);
  const wire1 = encodeTelemetry(orig, i % 3 === 0);
  return match(decodeTelemetry(wire1), {
    ok: (d1) => {
      const dec1 = d1.value;
      const same1 = dec1.msg === orig;
      return match(transformMessage(dec1.msg), {
        ok: (tx) => {
          const wire2 = encodeTelemetry(tx.value, false);
          const h = fnvUpdate(wire2, 0, wire2.length(), acc.checksum);
          return match(decodeTelemetry(wire2), {
            ok: (d2) => {
              const dec2 = d2.value;
              return {
                wire1Bytes: acc.wire1Bytes + wire1.length(),
                wire2Bytes: acc.wire2Bytes + wire2.length(),
                validCount: acc.validCount + 1,
                invalidCount: acc.invalidCount,
                skippedFields: acc.skippedFields + dec1.skipped,
                roundTripOk: acc.roundTripOk + (same1 && dec2.msg === tx.value ? 1 : 0),
                sampleSum: acc.sampleSum + dec2.msg.metrics.samples.sum(),
                deltaSum: acc.deltaSum + dec2.msg.deltas.sum() + dec2.msg.metrics.deltaUs + dec2.msg.clockSkewNs,
                checksum: h,
              };
            },
            err: (_) => ({
              wire1Bytes: acc.wire1Bytes + wire1.length(),
              wire2Bytes: acc.wire2Bytes + wire2.length(),
              validCount: acc.validCount + 1,
              invalidCount: acc.invalidCount,
              skippedFields: acc.skippedFields + dec1.skipped,
              roundTripOk: acc.roundTripOk,
              sampleSum: acc.sampleSum,
              deltaSum: acc.deltaSum,
              checksum: h,
            }),
          });
        },
        err: (errs) => ({
          wire1Bytes: acc.wire1Bytes + wire1.length(),
          wire2Bytes: acc.wire2Bytes,
          validCount: acc.validCount,
          invalidCount: acc.invalidCount + errs.error.len(),
          skippedFields: acc.skippedFields + dec1.skipped,
          roundTripOk: acc.roundTripOk + (same1 ? 1 : 0),
          sampleSum: acc.sampleSum,
          deltaSum: acc.deltaSum,
          checksum: acc.checksum,
        }),
      });
    },
    err: (_) => acc,
  });
};

const runMsgs = (i: Int, n: Int, acc: BenchAcc): BenchAcc =>
  i < n ? runMsgs(i + 1, n, stepMsg(i, acc)) : acc;

const errTag = (r: Result<DecodedTelemetry, WireErr>): string =>
  match(r, { ok: (_) => "ok", err: (e) => e.error.tag });

const checkErrors = (): string => {
  const eofBuf = packBytes(list<Byte>(48, 1, 2)); // field 6, wire 5 (fixed32) truncated
  const overBuf = packBytes(list<Byte>(24, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 1));
  const badWtBuf = packBytes(list<Byte>(11)); // field 1, wire type 3 (invalid/group)
  return join(list(errTag(decodeTelemetry(eofBuf)), errTag(decodeTelemetry(overBuf)), errTag(decodeTelemetry(badWtBuf))), ",");
};

const run = (): string => {
  const res = runMsgs(0, 6000, {
    wire1Bytes: 0,
    wire2Bytes: 0,
    validCount: 0,
    invalidCount: 0,
    skippedFields: 0,
    roundTripOk: 0,
    sampleSum: 0,
    deltaSum: 0,
    checksum: fnvOffset,
  });
  const errs = checkErrors();
  return `msgs=6000 wire1=${res.wire1Bytes.show()} wire2=${res.wire2Bytes.show()} valid=${res.validCount.show()} invalid=${res.invalidCount.show()} skipped=${res.skippedFields.show()} ok=${res.roundTripOk.show()} sampleSum=${res.sampleSum.show()} deltaSum=${res.deltaSum.show()} checksum=${res.checksum.show()} errs=${errs}`;
};

export const main: Main = run();
