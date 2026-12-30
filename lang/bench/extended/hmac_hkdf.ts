// Extended crypto benchmark: RFC 2104 HMAC-SHA256 (Bytes.xor + sha256) +
// RFC 5869 HKDF-Extract & HKDF-Expand + 2,048-leaf Merkle proof generation & verification,
// combining Secret<string>, Once<T>, Do-notation Result error checking, and validate.
import { Secret, secret } from "std/secrets";

const zeroByte: Byte = 0;
const oneByte: Byte = 1;
const ipadByte: Byte = 0x36;
const opadByte: Byte = 0x5c;

const ipadBlock: Bytes = packBytes(filled(64, ipadByte));
const opadBlock: Bytes = packBytes(filled(64, opadByte));
const zeroSalt32: Bytes = packBytes(filled(32, zeroByte));
const leafPrefix: Bytes = byteOf(zeroByte);
const nodePrefix: Bytes = byteOf(oneByte);

type KdfErr =
  | { readonly tag: "shortPrk"; readonly len: Int }
  | { readonly tag: "badLength"; readonly len: Int }
  | { readonly tag: "emptyInfo" }
  | { readonly tag: "shortSecret"; readonly len: Int }
  | { readonly tag: "validationFailed"; readonly count: Int }
  | { readonly tag: "badProof"; readonly index: Int };

type DerivationSeed = {
  readonly salt: Bytes;
  readonly domain: string;
};

type ProofStep = {
  readonly sibling: Bytes;
  readonly isRight: boolean;
};

// ---- RFC 2104 HMAC-SHA256 via Bytes.xor + sha256 ----
const padKey64 = (key: Bytes): Bytes => {
  const k0 = key.length() > 64 ? sha256(key) : key;
  const padLen = (64 - k0.length()).natural().orElse(0);
  return k0.concat(packBytes(filled(padLen, zeroByte)));
};

const rfc2104HmacSha256 = (key: Bytes, data: Bytes): Bytes => {
  const kBlock = padKey64(key);
  const inner = sha256(kBlock.xor(ipadBlock).concat(data));
  return sha256(kBlock.xor(opadBlock).concat(inner));
};

// ---- RFC 5869 HKDF-Extract & HKDF-Expand ----
const hkdfExtract = (salt: Bytes, ikm: Bytes): Bytes =>
  rfc2104HmacSha256(salt.length() === 0 ? zeroSalt32 : salt, ikm);

const checkPrk = (prk: Bytes): Result<Bytes, KdfErr> =>
  prk.length() < 32 ? err({ tag: "shortPrk", len: prk.length() }) : ok(prk);

const checkOkmLen = (len: Int): Result<Int, KdfErr> =>
  len <= 0 || len > 8160 ? err({ tag: "badLength", len }) : ok(len);

const checkInfo = (info: Bytes): Result<Bytes, KdfErr> =>
  info.length() === 0 ? err({ tag: "emptyInfo" }) : ok(info);

const checkSecretBytes = (raw: Bytes): Result<Bytes, KdfErr> =>
  raw.length() < 8 ? err({ tag: "shortSecret", len: raw.length() }) : ok(raw);

const makeValidationErr = (errs: List<KdfErr>): KdfErr => ({ tag: "validationFailed", count: errs.len() });

const expandStep = (prk: Bytes, info: Bytes, blocks: Int, i: Int, prev: Bytes, acc: List<Bytes>): List<Bytes> => {
  const nextT = hmacSha256(prk, joinBytes(list(prev, info, byteOf(i.toByteWrapping()))));
  return expandLoop(prk, info, blocks, i + 1, nextT, acc.append(nextT));
};

const expandLoop = (prk: Bytes, info: Bytes, blocks: Int, i: Int, prev: Bytes, acc: List<Bytes>): List<Bytes> =>
  i > blocks ? acc : expandStep(prk, info, blocks, i, prev, acc);

const hkdfExpand = (prk: Bytes, info: Bytes, okmLen: Int): Result<Bytes, KdfErr> => Do(function* () {
  const checked = yield* match(validate({
    prk: checkPrk(prk),
    len: checkOkmLen(okmLen),
  }), {
    ok: (v) => ok(v.value),
    err: (e) => err(makeValidationErr(e.error)),
  });
  const blocks = (checked.len + 31) / 32;
  const raw = joinBytes(expandLoop(checked.prk, info, blocks, 1, noBytes, list<Bytes>()));
  return raw.slice(0, checked.len);
});

const deriveMasterPrk = (
  master: Secret<string>,
  seedCap: Once<DerivationSeed>,
): Result<{ readonly prk: Bytes; readonly domain: Bytes }, KdfErr> => {
  const seed = seedCap.take();
  return Do(function* () {
    const ikm = utf8(master.reveal("hkdf master extraction"));
    const info = utf8(seed.domain);
    const checked = yield* match(validate({
      ikm: checkSecretBytes(ikm),
      info: checkInfo(info),
    }), {
      ok: (v) => ok(v.value),
      err: (e) => err(makeValidationErr(e.error)),
    });
    const prk = hkdfExtract(seed.salt, checked.ikm);
    return { prk, domain: checked.info };
  });
};

// ---- Subkey derivation (4,000 subkeys) ----
type SubkeyBatch = {
  readonly leafHashes: List<Bytes>;
  readonly xorFold: Bytes;
  readonly count: Int;
};

const deriveSubkeyStep = (
  prk: Bytes,
  domain: Bytes,
  i: Int,
  total: Int,
  leafLimit: Int,
  leaves: List<Bytes>,
  xorAcc: Bytes,
): Result<SubkeyBatch, KdfErr> => Do(function* () {
  const info = domain.concat(word32be(i.toU32Wrapping()));
  // Derive 128-byte key material (4 RFC 5869 blocks) and authenticate via RFC 2104 HMAC-SHA256.
  const okm = yield* hkdfExpand(prk, info, 128);
  const authKey = okm.slice(0, 32);
  const payload = okm.slice(32, 128);
  const tag = rfc2104HmacSha256(authKey, payload);
  const nextLeaves = i < leafLimit ? leaves.append(sha256(leafPrefix.concat(tag))) : leaves;
  return yield* deriveSubkeys(prk, domain, i + 1, total, leafLimit, nextLeaves, xorAcc.xor(tag));
});

const deriveSubkeys = (
  prk: Bytes,
  domain: Bytes,
  i: Int,
  total: Int,
  leafLimit: Int,
  leaves: List<Bytes>,
  xorAcc: Bytes,
): Result<SubkeyBatch, KdfErr> =>
  i >= total
    ? ok({ leafHashes: leaves, xorFold: xorAcc, count: total })
    : deriveSubkeyStep(prk, domain, i, total, leafLimit, leaves, xorAcc);

// ---- 2,048-leaf SHA-256 Merkle tree + proof generation & verification ----
const hashPair = (left: Bytes, right: Bytes): Bytes =>
  sha256(joinBytes(list(nodePrefix, left, right)));

const buildParentLevel = (nodes: List<Bytes>, idx: Int, out: List<Bytes>): List<Bytes> =>
  idx < nodes.len()
    ? buildParentLevel(nodes, idx + 2, out.append(hashPair(nodes.at(idx), nodes.at(idx + 1))))
    : out;

const buildTreeLevels = (current: List<Bytes>, acc: List<List<Bytes>>): List<List<Bytes>> => {
  const nextAcc = acc.append(current);
  return current.len() <= 1
    ? nextAcc
    : buildTreeLevels(buildParentLevel(current, 0, list<Bytes>()), nextAcc);
};

const generateProofStep = (
  levels: List<List<Bytes>>,
  lvl: Int,
  maxLvl: Int,
  idx: Int,
  acc: List<ProofStep>,
): List<ProofStep> => {
  const isRight = idx % 2 === 0;
  const sibIdx = isRight ? idx + 1 : idx - 1;
  const sibling = levels.at(lvl).at(sibIdx);
  return generateProofLoop(levels, lvl + 1, maxLvl, idx / 2, acc.append({ sibling, isRight }));
};

const generateProofLoop = (
  levels: List<List<Bytes>>,
  lvl: Int,
  maxLvl: Int,
  idx: Int,
  acc: List<ProofStep>,
): List<ProofStep> =>
  lvl >= maxLvl ? acc : generateProofStep(levels, lvl, maxLvl, idx, acc);

const generateProof = (levels: List<List<Bytes>>, leafIdx: Int): List<ProofStep> =>
  generateProofLoop(levels, 0, levels.len() - 1, leafIdx, list<ProofStep>());

const foldProofStep = (cur: Bytes, proof: List<ProofStep>, pos: Int): Bytes => {
  const step = proof.at(pos);
  const next = step.isRight ? hashPair(cur, step.sibling) : hashPair(step.sibling, cur);
  return foldProof(next, proof, pos + 1);
};

const foldProof = (cur: Bytes, proof: List<ProofStep>, pos: Int): Bytes =>
  pos >= proof.len() ? cur : foldProofStep(cur, proof, pos);

const verifyProof = (leaf: Bytes, proof: List<ProofStep>, root: Bytes, index: Int): Result<Bytes, KdfErr> => {
  const computed = foldProof(leaf, proof, 0);
  return computed === root ? ok(computed) : err({ tag: "badProof", index });
};

const verifyBatchStep = (
  levels: List<List<Bytes>>,
  leaves: List<Bytes>,
  root: Bytes,
  i: Int,
  total: Int,
  verified: Int,
): Result<Int, KdfErr> => Do(function* () {
  const leafIdx = (i * 131 + 17) % 2048;
  const proof = generateProof(levels, leafIdx);
  const checked = yield* verifyProof(leaves.at(leafIdx), proof, root, leafIdx);
  return yield* verifyBatch(levels, leaves, root, i + 1, total, checked === root ? verified + 1 : verified);
});

const verifyBatch = (
  levels: List<List<Bytes>>,
  leaves: List<Bytes>,
  root: Bytes,
  i: Int,
  total: Int,
  verified: Int,
): Result<Int, KdfErr> =>
  i >= total ? ok(verified) : verifyBatchStep(levels, leaves, root, i, total, verified);

// ---- RFC 5869 Appendix A.1 Test Case 1 ----
const byte0b: Byte = 0x0b;
const tc1Ikm: Bytes = packBytes(filled(22, byte0b));
const tc1Salt: Bytes = packBytes(list<Byte>(
  0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c,
));
const tc1Info: Bytes = packBytes(list<Byte>(
  0xf0, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9,
));
const expectedTc1Prk = "077709362c2e32df0ddc3f0dc47bba6390b6c73bb50f9c3122ec844ad7c2b3e5";
const expectedTc1Okm = "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865";

type RunOutput = {
  readonly prkHex: string;
  readonly okmHex: string;
  readonly rootHex: string;
  readonly xorHex: string;
  readonly verified: Int;
  readonly valid: boolean;
};

const runBenchmark = (): Result<RunOutput, KdfErr> => Do(function* () {
  const tc1Prk = hkdfExtract(tc1Salt, tc1Ikm);
  const hmacParity = tc1Prk === hmacSha256(tc1Salt, tc1Ikm);
  const tc1Okm = yield* hkdfExpand(tc1Prk, tc1Info, 42);

  // Confirm validate collects all 3 independent failures at once.
  const badCheck = validate({
    prk: checkPrk(utf8("tiny")),
    len: checkOkmLen(0),
    info: checkInfo(noBytes),
  });
  const badCheckCount = match(badCheck, {
    ok: (_) => 0,
    err: (e) => e.error.len(),
  });

  const master: Secret<string> = secret("typestrict-hkdf-merkle-root-secret-2026");
  const seed = once<DerivationSeed>({
    salt: utf8("typestrict-rfc5869-salt-v1"),
    domain: "subkey-v1:",
  });
  const derived = yield* deriveMasterPrk(master, seed);
  const batch = yield* deriveSubkeys(derived.prk, derived.domain, 0, 4000, 2048, list<Bytes>(), zeroSalt32);

  const levels = buildTreeLevels(batch.leafHashes, list<List<Bytes>>());
  const root = levels.at(levels.len() - 1).at(0);
  const verified = yield* verifyBatch(levels, batch.leafHashes, root, 0, 24000, 0);

  // Confirm tampered leaf fails proof verification cleanly.
  const tamperedProof = generateProof(levels, 42);
  const tamperedRejected = match(verifyProof(batch.leafHashes.at(43), tamperedProof, root, 42), {
    ok: (_) => false,
    err: (e) => match(e.error, {
      badProof: (b) => b.index === 42,
      _: (_) => false,
    }),
  });

  const prkHex = tc1Prk.hex();
  const okmHex = tc1Okm.hex();
  const valid =
    hmacParity &&
    prkHex === expectedTc1Prk &&
    okmHex === expectedTc1Okm &&
    badCheckCount === 3 &&
    verified === 24000 &&
    batch.count === 4000 &&
    tamperedRejected;

  return {
    prkHex,
    okmHex,
    rootHex: root.hex(),
    xorHex: batch.xorFold.hex(),
    verified,
    valid,
  };
});

const rendered = match(runBenchmark(), {
  ok: (r) => `${r.value.prkHex} ${r.value.okmHex} ${r.value.rootHex} ${r.value.xorHex} ${r.value.verified.show()} ${text(r.value.valid)}`,
  err: (e) => `error:${e.error.tag}`,
});

export const main: Main = print(rendered);
