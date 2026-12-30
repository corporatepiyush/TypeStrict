// Extended crypto/non-crypto benchmark: 5-algorithm multi-hash engine
// (SipHash-2-4 with Once<SipKey>, xxHash64, Murmur3-32, CRC32C, FNV-1a-64)
// + binary Merkle root over 6,000 payloads + Secret<string> + Dict<string, Int> summary.
import { Secret, secret } from "std/secrets";

type U32 = Integer<"u32">;
type U64 = Integer<"u64">;

const zeroU32: U32 = 0;
const zeroU64: U64 = 0;
const oneU32: U32 = 1;
const oneU64: U64 = 1;
const ffU32: U32 = 0xffffffff;
const maskByte32: U32 = 0xff;
const maskMid32: U32 = 0xff00;

const bswap32 = (x: U32): U32 =>
  x.and(maskByte32).shiftLeft(24)
    .or(x.and(maskMid32).shiftLeft(8))
    .or(x.shiftRight(8).and(maskMid32))
    .or(x.shiftRight(24).and(maskByte32));

const loadU32LE = (data: Bytes, off: Int): U32 =>
  bswap32(data.int32At(off).orElse(0).toU32Wrapping());

const loadU64LE = (data: Bytes, off: Int): U64 =>
  loadU32LE(data, off).toU64().or(loadU32LE(data, off + 4).toU64().shiftLeft(32));

const word64be = (w: U64): Bytes =>
  word32be(w.shiftRight(32).toU32Wrapping()).concat(word32be(w.toU32Wrapping()));

// ---- 1. SipHash-2-4 (U64 ARX, linear Once<SipKey>) ----
type SipKey = { readonly k0: U64; readonly k1: U64 };
type SipState = { readonly v0: U64; readonly v1: U64; readonly v2: U64; readonly v3: U64 };

const sipC0: U64 = 0x736f6d6570736575;
const sipC1: U64 = 0x646f72616e646f6d;
const sipC2: U64 = 0x6c7967656e657261;
const sipC3: U64 = 0x7465646279746573;
const sipFinalXor: U64 = 0xff;

const sipRound = (s: SipState): SipState => {
  const v0a = s.v0.addWrapping(s.v1);
  const v1a = s.v1.rotateLeft(13).xor(v0a);
  const v0b = v0a.rotateLeft(32);
  const v2a = s.v2.addWrapping(s.v3);
  const v3a = s.v3.rotateLeft(16).xor(v2a);
  const v0c = v0b.addWrapping(v3a);
  const v3b = v3a.rotateLeft(21).xor(v0c);
  const v2b = v2a.addWrapping(v1a);
  const v1b = v1a.rotateLeft(17).xor(v2b);
  const v2c = v2b.rotateLeft(32);
  return { v0: v0c, v1: v1b, v2: v2c, v3: v3b };
};

const sipCompressBlock = (s: SipState, m: U64): SipState => {
  const r2 = sipRound(sipRound({ v0: s.v0, v1: s.v1, v2: s.v2, v3: s.v3.xor(m) }));
  return { v0: r2.v0.xor(m), v1: r2.v1, v2: r2.v2, v3: r2.v3 };
};

const sipLoop = (data: Bytes, off: Int, endFull: Int, s: SipState): SipState =>
  off < endFull ? sipLoop(data, off + 8, endFull, sipCompressBlock(s, loadU64LE(data, off))) : s;

const sipTail = (data: Bytes, off: Int, len: Int, shift: Int, acc: U64): U64 =>
  off < len
    ? sipTail(data, off + 1, len, shift + 8, acc.or(data.at(off).orElse(0).toU64Wrapping().shiftLeft(shift)))
    : acc;

const sipHash24 = (keyCap: Once<SipKey>, data: Bytes): U64 => {
  const key = keyCap.take();
  const len = data.length();
  const endFull = len - (len % 8);
  const s0: SipState = {
    v0: key.k0.xor(sipC0),
    v1: key.k1.xor(sipC1),
    v2: key.k0.xor(sipC2),
    v3: key.k1.xor(sipC3),
  };
  const s1 = sipLoop(data, 0, endFull, s0);
  const lastWord = sipTail(data, endFull, len, 0, len.and(0xff).toU64Wrapping().shiftLeft(56));
  const s2 = sipCompressBlock(s1, lastWord);
  const s3: SipState = { v0: s2.v0, v1: s2.v1, v2: s2.v2.xor(sipFinalXor), v3: s2.v3 };
  const s4 = sipRound(sipRound(sipRound(sipRound(s3))));
  return s4.v0.xor(s4.v1).xor(s4.v2).xor(s4.v3);
};

// ---- 2. xxHash64 (U64 4-lane striped) ----
const xxP1: U64 = 0x9e3779b185ebca87;
const xxP2: U64 = 0xc2b2ae3d27d4eb4f;
const xxP3: U64 = 0x165667b19e3779f9;
const xxP4: U64 = 0x85ebca77c2b2ae63;
const xxP5: U64 = 0x27d4eb2f165667c5;

type XxLanes = { readonly v1: U64; readonly v2: U64; readonly v3: U64; readonly v4: U64 };

const xxRound = (acc: U64, inp: U64): U64 =>
  acc.addWrapping(inp.mulWrapping(xxP2)).rotateLeft(31).mulWrapping(xxP1);

const xxMerge = (acc: U64, val: U64): U64 =>
  acc.xor(xxRound(zeroU64, val)).mulWrapping(xxP1).addWrapping(xxP4);

const xxStripes = (data: Bytes, off: Int, limit: Int, st: XxLanes): XxLanes =>
  off <= limit
    ? xxStripes(data, off + 32, limit, {
        v1: xxRound(st.v1, loadU64LE(data, off)),
        v2: xxRound(st.v2, loadU64LE(data, off + 8)),
        v3: xxRound(st.v3, loadU64LE(data, off + 16)),
        v4: xxRound(st.v4, loadU64LE(data, off + 24)),
      })
    : st;

const xxTail8 = (data: Bytes, off: Int, len: Int, h: U64): { readonly h: U64; readonly off: Int } => {
  const k1 = off + 8 <= len ? xxRound(zeroU64, loadU64LE(data, off)) : zeroU64;
  return off + 8 <= len
    ? xxTail8(data, off + 8, len, h.xor(k1).rotateLeft(27).mulWrapping(xxP1).addWrapping(xxP4))
    : { h, off };
};

const xxTail1 = (data: Bytes, off: Int, len: Int, h: U64): U64 =>
  off < len
    ? xxTail1(
        data,
        off + 1,
        len,
        h.xor(data.at(off).orElse(0).toU64Wrapping().mulWrapping(xxP5)).rotateLeft(11).mulWrapping(xxP1),
      )
    : h;

const xxHashStriped = (data: Bytes, len: Int, seed: U64): { readonly h: U64; readonly off: Int } => {
  const init: XxLanes = {
    v1: seed.addWrapping(xxP1).addWrapping(xxP2),
    v2: seed.addWrapping(xxP2),
    v3: seed,
    v4: seed.subWrapping(xxP1),
  };
  const st = xxStripes(data, 0, len - 32, init);
  const h0 = st.v1.rotateLeft(1)
    .addWrapping(st.v2.rotateLeft(7))
    .addWrapping(st.v3.rotateLeft(12))
    .addWrapping(st.v4.rotateLeft(18));
  const h4 = xxMerge(xxMerge(xxMerge(xxMerge(h0, st.v1), st.v2), st.v3), st.v4);
  return { h: h4, off: len - (len % 32) };
};

const xxHash64 = (data: Bytes, seed: U64): U64 => {
  const len = data.length();
  const base = len >= 32 ? xxHashStriped(data, len, seed) : { h: seed.addWrapping(xxP5), off: 0 };

  const after8 = xxTail8(data, base.off, len, base.h.addWrapping(len.toU64Wrapping()));
  const after4 = after8.off + 4 <= len
    ? {
        h: after8.h
          .xor(loadU32LE(data, after8.off).toU64().mulWrapping(xxP1))
          .rotateLeft(23)
          .mulWrapping(xxP2)
          .addWrapping(xxP3),
        off: after8.off + 4,
      }
    : after8;
  const h1 = xxTail1(data, after4.off, len, after4.h);
  const h2 = h1.xor(h1.shiftRight(33)).mulWrapping(xxP2);
  const h3 = h2.xor(h2.shiftRight(29)).mulWrapping(xxP3);
  return h3.xor(h3.shiftRight(32));
};

// ---- 3. Murmur3-32 (U32 multiply/rotate) ----
const mmC1: U32 = 0xcc9e2d51;
const mmC2: U32 = 0x1b873593;
const mmN: U32 = 0xe6546b64;
const mmF1: U32 = 0x85ebca6b;
const mmF2: U32 = 0xc2b2ae35;
const mmMul5: U32 = 5;

const murmurLoop = (data: Bytes, off: Int, endFull: Int, h: U32): U32 => {
  const k = off < endFull ? loadU32LE(data, off).mulWrapping(mmC1).rotateLeft(15).mulWrapping(mmC2) : zeroU32;
  return off < endFull
    ? murmurLoop(data, off + 4, endFull, h.xor(k).rotateLeft(13).mulWrapping(mmMul5).addWrapping(mmN))
    : h;
};

const murmurTail = (data: Bytes, off: Int, len: Int, shift: Int, acc: U32): U32 =>
  off < len
    ? murmurTail(data, off + 1, len, shift + 8, acc.or(data.at(off).orElse(0).toU32Wrapping().shiftLeft(shift)))
    : acc;

const murmur3_32 = (data: Bytes, seed: U32): U32 => {
  const len = data.length();
  const endFull = len - (len % 4);
  const h0 = murmurLoop(data, 0, endFull, seed);
  const h1 = endFull < len
    ? h0.xor(murmurTail(data, endFull, len, 0, zeroU32).mulWrapping(mmC1).rotateLeft(15).mulWrapping(mmC2))
    : h0;
  const h2 = h1.xor(len.toU32Wrapping());
  const h3 = h2.xor(h2.shiftRight(16)).mulWrapping(mmF1);
  const h4 = h3.xor(h3.shiftRight(13)).mulWrapping(mmF2);
  return h4.xor(h4.shiftRight(16));
};

// ---- 4. CRC32C (Castagnoli, 256-entry U32 lookup table) ----
const crcPoly: U32 = 0x82f63b78;

const crcEntry = (c: U32, bit: Int): U32 =>
  bit < 8
    ? crcEntry(c.and(oneU32) === oneU32 ? c.shiftRight(1).xor(crcPoly) : c.shiftRight(1), bit + 1)
    : c;

const crcTable: List<U32> = generate(256, (i) => crcEntry(i.toU32Wrapping(), 0));

const crcLoop = (data: Bytes, off: Int, len: Int, crc: U32): U32 =>
  off < len
    ? crcLoop(
        data,
        off + 1,
        len,
        crcTable.at(crc.xor(data.at(off).orElse(0).toU32Wrapping()).and(maskByte32).toInt()).xor(crc.shiftRight(8)),
      )
    : crc.xor(ffU32);

const crc32c = (data: Bytes): U32 => crcLoop(data, 0, data.length(), ffU32);

// ---- 5. FNV-1a-64 (U64) ----
const fnvOffset: U64 = 0xcbf29ce484222325;
const fnvPrime: U64 = 0x00000100000001b3;

const fnvLoop = (data: Bytes, off: Int, len: Int, h: U64): U64 =>
  off < len
    ? fnvLoop(data, off + 1, len, h.xor(data.at(off).orElse(0).toU64Wrapping()).mulWrapping(fnvPrime))
    : h;

const fnv1a64 = (data: Bytes): U64 => fnvLoop(data, 0, data.length(), fnvOffset);

// ---- Key derivation from Secret<string> + linear Once<SipKey> ----
const masterSecret: Secret<string> = secret("typestrict-multihash-master-key-2026");

const deriveInitialKey = (sec: Secret<string>): SipKey => {
  const raw = utf8(sec.reveal("siphash key derivation"));
  const k0 = fnv1a64(raw);
  const k1 = xxHash64(raw, 0x9e3779b97f4a7c15);
  return { k0, k1 };
};

const activateSessionKey = (seedCap: Once<SipKey>): SipKey => {
  const base = seedCap.take();
  return {
    k0: base.k0.xor(0x13579bdf2468ace0),
    k1: base.k1.xor(0xfedcba9876543210),
  };
};

// ---- Official algorithm self-test vectors ----
const verifyVectors = (): boolean => {
  const sipTestKey = once<SipKey>({ k0: 0x0706050403020100, k1: 0x0f0e0d0c0b0a0908 });
  const sipMsg = packBytes(generate(15, (i) => i.toByteWrapping()));
  const sipOk = sipHash24(sipTestKey, sipMsg) === 0xa129ca6149be45e5;
  const xxhOk = xxHash64(utf8("abc"), zeroU64) === 0x44bc2cf5ad770999;
  const mm3Ok = murmur3_32(utf8("abc"), zeroU32) === 0xb3dd93fa;
  const crcOk = crc32c(utf8("123456789")) === 0xe3069283;
  const fnvOk = fnv1a64(utf8("foobar")) === 0x85944171f73967e8;
  return sipOk && xxhOk && mm3Ok && crcOk && fnvOk;
};

// ---- Deterministic 8,192-byte corpus + 6,000 payloads + Merkle tree + Dict summary ----
const corpusLen: Natural = 16384;
const maxOff: NonZero = 13000;
const corpus: Bytes = packBytes(generate(corpusLen, (i) => ((i * 73 + (i / 13) * 29 + 17) % 256).toByteWrapping()));

const keyStep: U64 = 0x9e3779b97f4a7c15;

const packFiveDigests = (sip: U64, xxh: U64, mm3: U32, crc: U32, fnv: U64): Bytes =>
  joinBytes(list(word64be(sip), word64be(xxh), word32be(mm3), word32be(crc), word64be(fnv)));

const hashPayload = (sessionKey: SipKey, payload: Bytes, idx: Int): {
  readonly leaf: Bytes;
  readonly sip: U64;
  readonly xxh: U64;
  readonly mm3: U32;
  readonly crc: U32;
  readonly fnv: U64;
} => {
  const idxU64 = idx.toU64Wrapping();
  const payloadKey = once<SipKey>({
    k0: sessionKey.k0.xor(idxU64.mulWrapping(keyStep)),
    k1: sessionKey.k1.addWrapping(idxU64),
  });
  const sip = sipHash24(payloadKey, payload);
  const xxh = xxHash64(payload, idxU64);
  const mm3 = murmur3_32(payload, idx.toU32Wrapping());
  const crc = crc32c(payload);
  const fnv = fnv1a64(payload);
  return { leaf: packFiveDigests(sip, xxh, mm3, crc, fnv), sip, xxh, mm3, crc, fnv };
};

const bump = (d: Dict<string, Int>, key: string): Dict<string, Int> =>
  d.set(key, d.get(key).orElse(0) + 1);

const bumpIf = (d: Dict<string, Int>, key: string, cond: boolean): Dict<string, Int> =>
  cond ? bump(d, key) : d;

type LeafAcc = {
  readonly leaves: List<Bytes>;
  readonly stats: Dict<string, Int>;
};

const buildLeafStep = (sessionKey: SipKey, i: Int, acc: LeafAcc): LeafAcc => {
  const len = i % 10 === 0 ? 8 + (i % 23) : 768 + (i * 389) % 1792;
  const off = (i * 53 + (i % 7) * 13) % maxOff;
  const payload = corpus.slice(off, off + len);
  const res = hashPayload(sessionKey, payload, i);
  const s1 = bump(acc.stats, "payloads");
  const s2 = bumpIf(s1, "striped_xxh", len >= 32);
  const s3 = bumpIf(s2, "sip_odd", res.sip.and(oneU64) === oneU64);
  const s4 = bumpIf(s3, "xxh_odd", res.xxh.and(oneU64) === oneU64);
  const s5 = bumpIf(s4, "mm3_odd", res.mm3.and(oneU32) === oneU32);
  const s6 = bumpIf(s5, "crc_odd", res.crc.and(oneU32) === oneU32);
  const s7 = bumpIf(s6, "fnv_odd", res.fnv.and(oneU64) === oneU64);
  return {
    leaves: acc.leaves.append(res.leaf),
    stats: s7,
  };
};

const buildLeaves = (sessionKey: SipKey, i: Int, total: Int, acc: LeafAcc): LeafAcc =>
  i >= total ? acc : buildLeaves(sessionKey, i + 1, total, buildLeafStep(sessionKey, i, acc));

const buildMerkleStep = (
  sessionKey: SipKey,
  nodes: List<Bytes>,
  level: Int,
  idx: Int,
  out: List<Bytes>,
): List<Bytes> => {
  const left = nodes.at(idx);
  const right = idx + 1 < nodes.len() ? nodes.at(idx + 1) : left;
  const combined = left.concat(right);
  const parent = hashPayload(sessionKey, combined, level * 100000 + idx).leaf;
  return out.append(parent);
};

const buildMerkleLevel = (
  sessionKey: SipKey,
  nodes: List<Bytes>,
  level: Int,
  idx: Int,
  out: List<Bytes>,
): List<Bytes> =>
  idx >= nodes.len()
    ? out
    : buildMerkleLevel(sessionKey, nodes, level, idx + 2, buildMerkleStep(sessionKey, nodes, level, idx, out));

const merkleRoot = (sessionKey: SipKey, nodes: List<Bytes>, level: Int): { readonly root: Bytes; readonly levels: Int } =>
  nodes.len() <= 1
    ? { root: nodes.get(0).orElse(noBytes), levels: level }
    : merkleRoot(sessionKey, buildMerkleLevel(sessionKey, nodes, level, 0, list<Bytes>()), level + 1);

const formatSummary = (d: Dict<string, Int>): string =>
  join(
    d.fold(list<string>(), (acc, k, v) => acc.append(`${k}=${v.show()}`)),
    ",",
  );

const sessionKey = activateSessionKey(once(deriveInitialKey(masterSecret)));
const vectorsOk = verifyVectors();
const built = buildLeaves(sessionKey, 0, 6000, { leaves: list<Bytes>(), stats: dict<string, Int>() });
const tree = merkleRoot(sessionKey, built.leaves, 0);
const finalStats = built.stats.set("merkle_levels", tree.levels);

export const main: Main = print(tree.root.hex(), vectorsOk, formatSummary(finalStats));
