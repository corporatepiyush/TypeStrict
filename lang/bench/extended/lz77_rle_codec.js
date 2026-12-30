// Binary framing + LZ77 sliding-window & RLE hybrid compressor/decompressor
// with IEEE CRC32 integrity footer (JavaScript twin of lz77_rle_codec.ts).
"use strict";

const textEncoder = new TextEncoder();

// Precompute IEEE CRC32 table
const crcTable = new Uint32Array(256);
for (let i = 0; i < 256; i++) {
  let c = i >>> 0;
  for (let bit = 0; bit < 8; bit++) {
    c = (c & 1) !== 0 ? ((c >>> 1) ^ 0xedb88320) >>> 0 : (c >>> 1);
  }
  crcTable[i] = c;
}

function crc32Bytes(buf) {
  let crc = 0xffffffff;
  for (let i = 0; i < buf.length; i++) {
    crc = (crcTable[(crc ^ buf[i]) & 255] ^ (crc >>> 8)) >>> 0;
  }
  return (crc ^ 0xffffffff) >>> 0;
}

function hash4(buf, pos) {
  const v = (buf[pos] | (buf[pos + 1] << 8) | (buf[pos + 2] << 16) | (buf[pos + 3] << 24)) >>> 0;
  return (Math.imul(v, 2654435761) >>> 20);
}

function flushLits(out, src, litStart, litEnd) {
  let s = litStart;
  while (s < litEnd) {
    const chunk = Math.min(255, litEnd - s);
    out.push(0, chunk);
    for (let k = 0; k < chunk; k++) out.push(src[s + k]);
    s += chunk;
  }
}

function compressFrame(input) {
  const n = input.length;
  const limit = n - 4;
  const head = new Int32Array(4096).fill(-1);
  const prev = new Int32Array(4096).fill(-1);
  const out = [];
  let rleTokens = 0;
  let lzTokens = 0;
  let litTokens = 0;
  let pos = 0;
  let litStart = 0;

  while (pos < n) {
    const b0 = input[pos];
    let rleLen = 1;
    while (rleLen < 255 && pos + rleLen < n && input[pos + rleLen] === b0) rleLen++;
    if (rleLen >= 4) {
      if (pos > litStart) {
        flushLits(out, input, litStart, pos);
        litTokens++;
      }
      out.push(1, rleLen, b0);
      rleTokens++;
      if (pos <= limit) {
        const endH = Math.min(pos + rleLen, limit + 1);
        for (let p = pos; p < endH; p++) {
          const h = hash4(input, p);
          prev[p & 4095] = head[h];
          head[h] = p;
        }
      }
      pos += rleLen;
      litStart = pos;
      continue;
    }

    if (pos <= limit) {
      const h = hash4(input, pos);
      let cand = head[h];
      prev[pos & 4095] = cand;
      head[h] = pos;

      let bestDist = 0;
      let bestLen = 0;
      let probes = 8;
      const maxLen = Math.min(255, n - pos);
      while (cand >= 0 && probes > 0) {
        const dist = pos - cand;
        if (dist <= 0 || dist > 4095) break;
        if (
          input[cand] === b0 &&
          input[cand + 1] === input[pos + 1] &&
          input[cand + 2] === input[pos + 2] &&
          input[cand + 3] === input[pos + 3]
        ) {
          let k = 4;
          while (k < maxLen && input[cand + k] === input[pos + k]) k++;
          if (k > bestLen) {
            bestLen = k;
            bestDist = dist;
            if (bestLen >= 64) break;
          }
        }
        cand = prev[cand & 4095];
        probes--;
      }

      if (bestLen >= 4) {
        if (pos > litStart) {
          flushLits(out, input, litStart, pos);
          litTokens++;
        }
        out.push(2, (bestDist >> 8) & 255, bestDist & 255, bestLen);
        lzTokens++;
        const endH = Math.min(pos + bestLen, limit + 1);
        for (let p = pos + 1; p < endH; p++) {
          const hh = hash4(input, p);
          prev[p & 4095] = head[hh];
          head[hh] = p;
        }
        pos += bestLen;
        litStart = pos;
        continue;
      }
    }
    pos++;
  }

  if (pos > litStart) {
    flushLits(out, input, litStart, pos);
    litTokens++;
  }

  const crc = crc32Bytes(input);
  const bodyLen = out.length;
  const frame = new Uint8Array(12 + bodyLen + 4);
  frame[0] = 0x4c; frame[1] = 0x5a; frame[2] = 0x54; frame[3] = 0x53; // "LZTS"
  frame[4] = (n >>> 24) & 255; frame[5] = (n >>> 16) & 255; frame[6] = (n >>> 8) & 255; frame[7] = n & 255;
  frame[8] = (bodyLen >>> 24) & 255; frame[9] = (bodyLen >>> 16) & 255; frame[10] = (bodyLen >>> 8) & 255; frame[11] = bodyLen & 255;
  for (let i = 0; i < bodyLen; i++) frame[12 + i] = out[i];
  const foff = 12 + bodyLen;
  frame[foff] = (crc >>> 24) & 255; frame[foff + 1] = (crc >>> 16) & 255; frame[foff + 2] = (crc >>> 8) & 255; frame[foff + 3] = crc & 255;
  return { frame, rleTokens, lzTokens, litTokens, crc };
}

function readU32Be(buf, pos) {
  return ((buf[pos] << 24) | (buf[pos + 1] << 16) | (buf[pos + 2] << 8) | buf[pos + 3]) >>> 0;
}

function decompressFrame(frame) {
  if (frame.length < 16) return { ok: false, tag: "truncated" };
  if (frame[0] !== 0x4c || frame[1] !== 0x5a || frame[2] !== 0x54 || frame[3] !== 0x53) {
    return { ok: false, tag: "badMagic" };
  }
  const origLen = readU32Be(frame, 4);
  const bodyLen = readU32Be(frame, 8);
  const bodyEnd = 12 + bodyLen;
  if (bodyEnd + 4 !== frame.length) return { ok: false, tag: "truncated" };
  const expectedCrc = readU32Be(frame, bodyEnd);

  const out = [];
  let pos = 12;
  while (pos < bodyEnd) {
    const tag = frame[pos++];
    if (tag === 0) {
      if (pos >= bodyEnd) return { ok: false, tag: "truncated" };
      const len = frame[pos++];
      if (len < 1) return { ok: false, tag: "badLength" };
      if (pos + len > bodyEnd) return { ok: false, tag: "truncated" };
      for (let k = 0; k < len; k++) out.push(frame[pos++]);
    } else if (tag === 1) {
      if (pos + 2 > bodyEnd) return { ok: false, tag: "truncated" };
      const len = frame[pos++];
      if (len < 1) return { ok: false, tag: "badLength" };
      const b = frame[pos++];
      for (let k = 0; k < len; k++) out.push(b);
    } else if (tag === 2) {
      if (pos + 3 > bodyEnd) return { ok: false, tag: "truncated" };
      const dist = (frame[pos] << 8) | frame[pos + 1];
      const len = frame[pos + 2];
      pos += 3;
      if (len < 1) return { ok: false, tag: "badLength" };
      if (dist < 1 || dist > out.length) return { ok: false, tag: "badDistance" };
      for (let k = 0; k < len; k++) out.push(out[out.length - dist]);
    } else {
      return { ok: false, tag: "badToken" };
    }
  }
  const raw = Uint8Array.from(out);
  if (raw.length !== origLen) return { ok: false, tag: "badLength" };
  if (crc32Bytes(raw) !== expectedCrc) return { ok: false, tag: "badCrc" };
  return { ok: true, value: raw };
}

const levels = ["INFO ", "WARN ", "DEBUG", "ERROR"];
const routes = ["/api/v1/orders", "/api/v1/events", "/api/v1/users/profile", "/api/v2/telemetry/ingest"];
const hexDigits = "0123456789abcdef";

function hex8(v) {
  let s = "";
  let x = v;
  for (let k = 0; k < 8; k++) {
    s = hexDigits[x & 15] + s;
    x = Math.floor(x / 16);
  }
  return s;
}

function buildPayload(target) {
  const chunks = [];
  let total = 0;
  let i = 0;
  while (total < target) {
    const s1 = Number((BigInt(i) * 1103515245n + 12345n) & 2147483647n);
    const s2 = Number((BigInt(s1) * 1103515245n + 12345n) & 2147483647n);
    const lvl = levels[i % 4];
    const rt = routes[(i * 3) % 4];
    const pad = i % 3 === 0 ? "000000000000" : i % 3 === 1 ? "------------" : "            ";
    const line = `{"ts":${1700000000 + i * 5},"lvl":"${lvl}","route":"${rt}","status":${200 + (i % 5) * 100},"ms":${1 + (s1 % 250)},"trace":"${hex8(s1)}","span":"${hex8(s2)}","pad":"${pad}","ok":${i % 7 !== 0}}\n`;
    const enc = textEncoder.encode(line);
    chunks.push(enc);
    total += enc.length;
    i++;
  }
  const buf = new Uint8Array(target);
  let off = 0;
  for (const c of chunks) {
    const take = Math.min(c.length, target - off);
    buf.set(c.subarray(0, take), off);
    off += take;
    if (off >= target) break;
  }
  return buf;
}

function bytesEqual(a, b) {
  if (a.length !== b.length) return false;
  for (let i = 0; i < a.length; i++) if (a[i] !== b[i]) return false;
  return true;
}

const payload = buildPayload(81920);
const enc0 = compressFrame(payload);

let compLen = 0, rle = 0, lz = 0, lit = 0, crc = 0, verified = 0;
for (let r = 0; r < 18; r++) {
  const enc = compressFrame(payload);
  compLen = enc.frame.length;
  rle = enc.rleTokens;
  lz = enc.lzTokens;
  lit = enc.litTokens;
  crc = enc.crc;
  const dec = decompressFrame(enc.frame);
  if (dec.ok && bytesEqual(dec.value, payload)) verified++;
}

const badMagic = enc0.frame.slice();
badMagic[0] = 0x4e; badMagic[1] = 0x4f; badMagic[2] = 0x50; badMagic[3] = 0x45;
const trunc = enc0.frame.subarray(0, 10);
const badTok = Uint8Array.from([0x4c, 0x5a, 0x54, 0x53, 0, 0, 0, 4, 0, 0, 0, 1, 9, 0, 0, 0, 0]);
const badDist = Uint8Array.from([0x4c, 0x5a, 0x54, 0x53, 0, 0, 0, 4, 0, 0, 0, 4, 2, 0, 5, 4, 0, 0, 0, 0]);
const badCrc = enc0.frame.slice();
badCrc[badCrc.length - 1] ^= 255;

const errs = [badMagic, trunc, badTok, badDist, badCrc]
  .map((f) => { const r = decompressFrame(f); return r.ok ? "ok" : r.tag; })
  .join(",");

const ratio = ((compLen * 100.0) / payload.length).toFixed(2);
console.log(
  `orig=${payload.length} comp=${compLen} ratio=${ratio}% rle=${rle} lz=${lz} lit=${lit} verified=${verified}/18 crc32=${crc} errs=${errs}`,
);
