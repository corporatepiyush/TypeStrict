// Binary framing + LZ77 sliding-window & RLE hybrid compressor/decompressor
// with IEEE CRC32 integrity footer in pure TypeStrict.
// Frame format: magic "LZTS" (4B) + origLen (u32be) + bodyLen (u32be) + tokens + crc32 (u32be).
// Tokens: 0x00 len [lit...] | 0x01 len byte (RLE) | 0x02 distHi distLo len (LZ77 back-ref).

type U32 = Integer<"u32">;
type RunLen = Between<1, 255>;

type LzErr =
  | { readonly tag: "badMagic" }
  | { readonly tag: "truncated" }
  | { readonly tag: "badToken" }
  | { readonly tag: "badDistance" }
  | { readonly tag: "badLength" }
  | { readonly tag: "badCrc" };

const errMagic: LzErr = { tag: "badMagic" };
const errTrunc: LzErr = { tag: "truncated" };
const errToken: LzErr = { tag: "badToken" };
const errDist: LzErr = { tag: "badDistance" };
const errLen: LzErr = { tag: "badLength" };
const errCrc: LzErr = { tag: "badCrc" };

const zeroU32: U32 = 0;
const oneU32: U32 = 1;
const crcPoly: U32 = 3988292384; // 0xedb88320
const allOnesU32: U32 = 4294967295; // 0xffffffff
const hashMult: U32 = 2654435761; // Knuth multiplicative hash

// ---- Precomputed IEEE CRC32 Table ----

const crcStepBit = (c: U32, bit: Int): U32 =>
  bit >= 8
    ? c
    : crcStepBit(c.and(oneU32) !== zeroU32 ? c.shiftRight(1).xor(crcPoly) : c.shiftRight(1), bit + 1);

const crcTable: List<U32> = generate(256, (i) => crcStepBit(i.toU32Wrapping(), 0));

const crc32Loop = (buf: Bytes, idx: Int, n: Int, crc: U32): U32 =>
  idx < n
    ? crc32Loop(
        buf,
        idx + 1,
        n,
        crcTable.at(crc.xor(buf.at(idx).orElse(0).toU32Wrapping()).and(255).toInt()).xor(crc.shiftRight(8)),
      )
    : crc.xor(allOnesU32);

const crc32Bytes = (buf: Bytes): U32 => crc32Loop(buf, 0, buf.length(), allOnesU32);

// ---- LZ77 + RLE Compressor ----

const byteAt = (buf: Bytes, pos: Int): Int => buf.at(pos).orElse(0);

const hash4 = (buf: Bytes, pos: Int): Int => {
  const v: U32 = byteAt(buf, pos).toU32Wrapping()
    .or(byteAt(buf, pos + 1).toU32Wrapping().shiftLeft(8))
    .or(byteAt(buf, pos + 2).toU32Wrapping().shiftLeft(16))
    .or(byteAt(buf, pos + 3).toU32Wrapping().shiftLeft(24));
  return v.mulWrapping(hashMult).shiftRight(20).toInt();
};

const countRle = (buf: Bytes, pos: Int, n: Int, b: Int, len: Int): Int =>
  len < 255 && pos + len < n && byteAt(buf, pos + len) === b
    ? countRle(buf, pos, n, b, len + 1)
    : len;

const matchLenLoop = (buf: Bytes, p1: Int, p2: Int, maxLen: Int, k: Int): Int =>
  k < maxLen && byteAt(buf, p1 + k) === byteAt(buf, p2 + k)
    ? matchLenLoop(buf, p1, p2, maxLen, k + 1)
    : k;

type BestMatch = { readonly dist: Int; readonly len: Int };

const probeCandidate = (
  buf: Bytes,
  prev: List<Int>,
  pos: Int,
  n: Int,
  cand: Int,
  probes: Int,
  bestDist: Int,
  bestLen: Int,
): BestMatch => {
  const dist = pos - cand;
  const rem = n - pos;
  const maxLen = rem < 255 ? rem : 255;
  const curLen =
    byteAt(buf, cand) === byteAt(buf, pos) &&
    byteAt(buf, cand + 1) === byteAt(buf, pos + 1) &&
    byteAt(buf, cand + 2) === byteAt(buf, pos + 2) &&
    byteAt(buf, cand + 3) === byteAt(buf, pos + 3)
      ? matchLenLoop(buf, cand, pos, maxLen, 4)
      : 0;
  const nextDist = curLen > bestLen ? dist : bestDist;
  const nextLen = curLen > bestLen ? curLen : bestLen;
  return nextLen >= 64
    ? { dist: nextDist, len: nextLen }
    : findBestMatch(buf, prev, pos, n, prev.at(cand.and(4095)), probes - 1, nextDist, nextLen);
};

const findBestMatch = (
  buf: Bytes,
  prev: List<Int>,
  pos: Int,
  n: Int,
  cand: Int,
  probes: Int,
  bestDist: Int,
  bestLen: Int,
): BestMatch =>
  cand < 0 || probes <= 0 || pos - cand <= 0 || pos - cand > 4095
    ? { dist: bestDist, len: bestLen }
    : probeCandidate(buf, prev, pos, n, cand, probes, bestDist, bestLen);

const copySliceToBytes = (src: Bytes, idx: Int, end: Int, out: List<Byte>): List<Byte> =>
  idx < end ? copySliceToBytes(src, idx + 1, end, out.append(byteAt(src, idx).toByteWrapping())) : out;

const emitLitRun = (out: List<Byte>, src: Bytes, start: Int, len: RunLen): List<Byte> =>
  copySliceToBytes(src, start, start + len, out.append(0).append(len.toByteWrapping()));

const flushLits = (out: List<Byte>, src: Bytes, litStart: Int, litEnd: Int): List<Byte> => {
  const total = litEnd - litStart;
  const chunk = total > 255 ? 255 : total;
  return match(between<1, 255>(chunk), {
    some: (rl) => flushLits(emitLitRun(out, src, litStart, rl.value), src, litStart + rl.value, litEnd),
    none: (_) => out,
  });
};

const emitRleToken = (out: List<Byte>, len: RunLen, b: Byte): List<Byte> =>
  out.append(1).append(len.toByteWrapping()).append(b);

const emitMatchToken = (out: List<Byte>, dist: Int, len: RunLen): List<Byte> =>
  out.append(2)
    .append(dist.shiftRight(8).toByteWrapping())
    .append(dist.toByteWrapping())
    .append(len.toByteWrapping());

type HashState = { readonly head: List<Int>; readonly prev: List<Int> };

const insertHashRange = (buf: Bytes, pos: Int, end: Int, limit: Int, st: HashState): HashState => {
  const h = hash4(buf, pos);
  const old = st.head.at(h);
  const nextSt: HashState = {
    head: st.head.set(h, pos),
    prev: st.prev.set(pos.and(4095), old),
  };
  return pos + 1 < end && pos + 1 <= limit
    ? insertHashRange(buf, pos + 1, end, limit, nextSt)
    : nextSt;
};

type CompStats = {
  readonly out: List<Byte>;
  readonly rleTokens: Int;
  readonly lzTokens: Int;
  readonly litTokens: Int;
};

const compressLoop = (
  buf: Bytes,
  n: Int,
  pos: Int,
  litStart: Int,
  st: HashState,
  cs: CompStats,
): CompStats => {
  const limit = n - 4;
  return pos >= n
    ? {
        out: flushLits(cs.out, buf, litStart, pos),
        rleTokens: cs.rleTokens,
        lzTokens: cs.lzTokens,
        litTokens: cs.litTokens + (pos > litStart ? 1 : 0),
      }
    : stepCompress(buf, n, limit, pos, litStart, st, cs);
};

const stepCompress = (
  buf: Bytes,
  n: Int,
  limit: Int,
  pos: Int,
  litStart: Int,
  st: HashState,
  cs: CompStats,
): CompStats => {
  const b0 = byteAt(buf, pos);
  const rleLen = countRle(buf, pos, n, b0, 1);
  return rleLen >= 4
    ? match(between<1, 255>(rleLen), {
        some: (rl) => {
          const flushed = flushLits(cs.out, buf, litStart, pos);
          const nextOut = emitRleToken(flushed, rl.value, b0.toByteWrapping());
          const nextSt = pos <= limit ? insertHashRange(buf, pos, pos + rl.value, limit, st) : st;
          return compressLoop(buf, n, pos + rl.value, pos + rl.value, nextSt, {
            out: nextOut,
            rleTokens: cs.rleTokens + 1,
            lzTokens: cs.lzTokens,
            litTokens: cs.litTokens + (pos > litStart ? 1 : 0),
          });
        },
        none: (_) => compressLoop(buf, n, pos + 1, litStart, st, cs),
      })
    : pos <= limit
      ? stepLzProbe(buf, n, limit, pos, litStart, st, cs)
      : compressLoop(buf, n, pos + 1, litStart, st, cs);
};

const stepLzProbe = (
  buf: Bytes,
  n: Int,
  limit: Int,
  pos: Int,
  litStart: Int,
  st: HashState,
  cs: CompStats,
): CompStats => {
  const h = hash4(buf, pos);
  const cand = st.head.at(h);
  const st1: HashState = {
    head: st.head.set(h, pos),
    prev: st.prev.set(pos.and(4095), cand),
  };
  const best = findBestMatch(buf, st1.prev, pos, n, cand, 8, 0, 0);
  return best.len >= 4
    ? match(between<1, 255>(best.len), {
        some: (rl) => {
          const flushed = flushLits(cs.out, buf, litStart, pos);
          const nextOut = emitMatchToken(flushed, best.dist, rl.value);
          const nextSt = pos + 1 <= limit && pos + 1 < pos + rl.value
            ? insertHashRange(buf, pos + 1, pos + rl.value, limit, st1)
            : st1;
          return compressLoop(buf, n, pos + rl.value, pos + rl.value, nextSt, {
            out: nextOut,
            rleTokens: cs.rleTokens,
            lzTokens: cs.lzTokens + 1,
            litTokens: cs.litTokens + (pos > litStart ? 1 : 0),
          });
        },
        none: (_) => compressLoop(buf, n, pos + 1, litStart, st1, cs),
      })
    : compressLoop(buf, n, pos + 1, litStart, st1, cs);
};

type EncodedFrame = {
  readonly frame: Bytes;
  readonly rleTokens: Int;
  readonly lzTokens: Int;
  readonly litTokens: Int;
  readonly crc: U32;
};

const magicBytes: Bytes = utf8("LZTS");

const compressFrame = (input: Bytes): EncodedFrame => {
  const n = input.length();
  const initSt: HashState = {
    head: filled(4096, -1),
    prev: filled(4096, -1),
  };
  const cs = compressLoop(input, n, 0, 0, initSt, {
    out: list<Byte>(),
    rleTokens: 0,
    lzTokens: 0,
    litTokens: 0,
  });
  const body = packBytes(cs.out);
  const crc = crc32Bytes(input);
  const frame = joinBytes(list<Bytes>(
    magicBytes,
    word32be(n.toU32Wrapping()),
    word32be(body.length().toU32Wrapping()),
    body,
    word32be(crc),
  ));
  return {
    frame: frame,
    rleTokens: cs.rleTokens,
    lzTokens: cs.lzTokens,
    litTokens: cs.litTokens,
    crc: crc,
  };
};

// ---- Decompressor with Result & Between<1, 255> validation ----

const readU8Res = (buf: Bytes, pos: Int, end: Int): Result<{ readonly b: Int; readonly next: Int }, LzErr> =>
  pos >= end
    ? err(errTrunc)
    : match(buf.at(pos), {
        some: (v) => ok({ b: v.value, next: pos + 1 }),
        none: (_) => err(errTrunc),
      });

const readRunLen = (buf: Bytes, pos: Int, end: Int): Result<{ readonly len: RunLen; readonly next: Int }, LzErr> =>
  Do(function* () {
    const r = yield* readU8Res(buf, pos, end);
    return yield* match(between<1, 255>(r.b), {
      some: (rl) => ok({ len: rl.value, next: r.next }),
      none: (_) => err(errLen),
    });
  });

const readU32BeRes = (buf: Bytes, pos: Int): Result<U32, LzErr> =>
  match(buf.int32At(pos), {
    some: (v) => ok(v.value.toU32Wrapping()),
    none: (_) => err(errTrunc),
  });

const appendLitBytes = (buf: Bytes, pos: Int, remaining: Int, out: List<Byte>): List<Byte> =>
  remaining <= 0
    ? out
    : appendLitBytes(buf, pos + 1, remaining - 1, out.append(byteAt(buf, pos).toByteWrapping()));

const appendRleBytes = (b: Byte, remaining: Int, out: List<Byte>): List<Byte> =>
  remaining <= 0 ? out : appendRleBytes(b, remaining - 1, out.append(b));

const appendBackRef = (dist: Int, remaining: Int, out: List<Byte>): List<Byte> =>
  remaining <= 0
    ? out
    : appendBackRef(dist, remaining - 1, out.append(out.at(out.len() - dist)));

const decodeLitToken = (buf: Bytes, pos: Int, end: Int, out: List<Byte>): Result<{ readonly out: List<Byte>; readonly next: Int }, LzErr> =>
  Do(function* () {
    const rl = yield* readRunLen(buf, pos, end);
    return yield* (rl.next + rl.len > end
      ? err(errTrunc)
      : ok({ out: appendLitBytes(buf, rl.next, rl.len, out), next: rl.next + rl.len }));
  });

const decodeRleToken = (buf: Bytes, pos: Int, end: Int, out: List<Byte>): Result<{ readonly out: List<Byte>; readonly next: Int }, LzErr> =>
  Do(function* () {
    const rl = yield* readRunLen(buf, pos, end);
    const val = yield* readU8Res(buf, rl.next, end);
    return { out: appendRleBytes(val.b.toByteWrapping(), rl.len, out), next: val.next };
  });

const decodeLzToken = (buf: Bytes, pos: Int, end: Int, out: List<Byte>): Result<{ readonly out: List<Byte>; readonly next: Int }, LzErr> =>
  Do(function* () {
    const hi = yield* readU8Res(buf, pos, end);
    const lo = yield* readU8Res(buf, hi.next, end);
    const rl = yield* readRunLen(buf, lo.next, end);
    const dist = hi.b.shiftLeft(8).or(lo.b);
    return yield* (dist < 1 || dist > out.len()
      ? err(errDist)
      : ok({ out: appendBackRef(dist, rl.len, out), next: rl.next }));
  });

const decodeTokensLoop = (buf: Bytes, pos: Int, end: Int, out: List<Byte>): Result<List<Byte>, LzErr> =>
  pos >= end
    ? ok(out)
    : Do(function* () {
        const tag = yield* readU8Res(buf, pos, end);
        const step = yield* (tag.b === 0
          ? decodeLitToken(buf, tag.next, end, out)
          : tag.b === 1
            ? decodeRleToken(buf, tag.next, end, out)
            : tag.b === 2
              ? decodeLzToken(buf, tag.next, end, out)
              : err(errToken));
        return yield* decodeTokensLoop(buf, step.next, end, step.out);
      });

const checkMagic = (frame: Bytes): Result<Unit, LzErr> =>
  frame.length() < 16
    ? err(errTrunc)
    : frame.startsWith(magicBytes)
      ? ok(unit)
      : err(errMagic);

const verifyDecompressed = (raw: Bytes, expectedLen: Int, expectedCrc: U32): Result<Bytes, LzErr> =>
  raw.length() !== expectedLen
    ? err(errLen)
    : crc32Bytes(raw) !== expectedCrc
      ? err(errCrc)
      : ok(raw);

const decompressFrame = (frame: Bytes): Result<Bytes, LzErr> =>
  Do(function* () {
    yield* checkMagic(frame);
    const origLenU = yield* readU32BeRes(frame, 4);
    const bodyLenU = yield* readU32BeRes(frame, 8);
    const origLen = origLenU.toInt();
    const bodyLen = bodyLenU.toInt();
    const bodyEnd = 12 + bodyLen;
    const expectedCrc = yield* (bodyEnd + 4 !== frame.length()
      ? err(errTrunc)
      : readU32BeRes(frame, bodyEnd));
    const decodedList = yield* decodeTokensLoop(frame, 12, bodyEnd, list<Byte>());
    const decoded = packBytes(decodedList);
    return yield* verifyDecompressed(decoded, origLen, expectedCrc);
  });

// ---- Synthetic 80 KB Structured Log + JSON Payload Generator ----

const levels = list("INFO ", "WARN ", "DEBUG", "ERROR");
const routes = list("/api/v1/orders", "/api/v1/events", "/api/v1/users/profile", "/api/v2/telemetry/ingest");

const hexDigits = list("0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "a", "b", "c", "d", "e", "f");

const hex8 = (v: Int, k: Int, acc: string): string =>
  k >= 8 ? acc : hex8(v.shiftRight(4), k + 1, `${hexDigits.at(v.and(15))}${acc}`);

const makeLogLine = (i: Int): string => {
  const s1 = (i * 1103515245 + 12345).and(2147483647);
  const s2 = (s1 * 1103515245 + 12345).and(2147483647);
  const lvl = levels.at(i % 4);
  const rt = routes.at((i * 3) % 4);
  const pad = i % 3 === 0 ? "000000000000" : i % 3 === 1 ? "------------" : "            ";
  const trace = hex8(s1, 0, "");
  const span = hex8(s2, 0, "");
  return `{"ts":${(1700000000 + i * 5).show()},"lvl":"${lvl}","route":"${rt}","status":${(200 + (i % 5) * 100).show()},"ms":${(1 + (s1 % 250)).show()},"trace":"${trace}","span":"${span}","pad":"${pad}","ok":${text(i % 7 !== 0)}}\n`;
};

const buildPayloadLoop = (i: Int, acc: List<Bytes>, total: Int, target: Int): Bytes => {
  const chunk = utf8(makeLogLine(i));
  const nextTotal = total + chunk.length();
  const nextAcc = acc.append(chunk);
  return nextTotal >= target ? joinBytes(nextAcc).slice(0, target) : buildPayloadLoop(i + 1, nextAcc, nextTotal, target);
};

// ---- Benchmark Driver ----

const errTag = (r: Result<Bytes, LzErr>): string =>
  match(r, { ok: (_) => "ok", err: (e) => e.error.tag });

const checkErrors = (goodFrame: Bytes): string => {
  const badMagic = utf8("NOPE").concat(goodFrame.slice(4, goodFrame.length()));
  const trunc = goodFrame.slice(0, 10);
  const badTok = joinBytes(list<Bytes>(magicBytes, word32be(4), word32be(1), byteOf(9), word32be(0)));
  const badDist = joinBytes(list<Bytes>(magicBytes, word32be(4), word32be(4), packBytes(list<Byte>(2, 0, 5, 4)), word32be(0)));
  const lastIdx = goodFrame.length() - 1;
  const flipped = (byteAt(goodFrame, lastIdx).xor(255)).toByteWrapping();
  const badCrc = goodFrame.slice(0, lastIdx).concat(byteOf(flipped));
  return join(list(
    errTag(decompressFrame(badMagic)),
    errTag(decompressFrame(trunc)),
    errTag(decompressFrame(badTok)),
    errTag(decompressFrame(badDist)),
    errTag(decompressFrame(badCrc)),
  ), ",");
};

type RoundAcc = {
  readonly compLen: Int;
  readonly rle: Int;
  readonly lz: Int;
  readonly lit: Int;
  readonly crc: U32;
  readonly verified: Int;
};

const stepRound = (payload: Bytes, acc: RoundAcc): RoundAcc => {
  const enc = compressFrame(payload);
  const okMatch = match(decompressFrame(enc.frame), {
    ok: (dec) => dec.value === payload,
    err: (_) => false,
  });
  return {
    compLen: enc.frame.length(),
    rle: enc.rleTokens,
    lz: enc.lzTokens,
    lit: enc.litTokens,
    crc: enc.crc,
    verified: acc.verified + (okMatch ? 1 : 0),
  };
};

const runRounds = (payload: Bytes, rounds: Int, acc: RoundAcc): RoundAcc =>
  rounds <= 0 ? acc : runRounds(payload, rounds - 1, stepRound(payload, acc));

const run = (): string => {
  const target: Natural = 81920; // 80 KB
  const payload = buildPayloadLoop(0, list<Bytes>(), 0, target);
  const enc0 = compressFrame(payload);
  const res = runRounds(payload, 18, {
    compLen: 0,
    rle: 0,
    lz: 0,
    lit: 0,
    crc: zeroU32,
    verified: 0,
  });
  const ratio = (res.compLen.toFloat() * 100.0) / payload.length().toFloat();
  const errs = checkErrors(enc0.frame);
  return `orig=${payload.length().show()} comp=${res.compLen.show()} ratio=${ratio.toFixed(2)}% rle=${res.rle.show()} lz=${res.lz.show()} lit=${res.lit.show()} verified=${res.verified.show()}/18 crc32=${res.crc.show()} errs=${errs}`;
};

export const main: Main = run();
