// Protocol Buffers binary wire-format encoder, decoder, unknown-field skipper,
// validation & transform (JavaScript twin of protobuf_varint.ts).
"use strict";

const textEncoder = new TextEncoder();
const textDecoder = new TextDecoder("utf-8", { fatal: true });
const MASK64 = 0xffffffffffffffffn;

function zigzagEncode(n) {
  const b = BigInt(n);
  return ((b << 1n) ^ (b < 0n ? -1n : 0n)) & MASK64;
}

function zigzagDecode(u) {
  const shifted = BigInt.asIntN(64, u >> 1n);
  return (u & 1n) !== 0n ? (shifted ^ -1n) : shifted;
}

function pushVarintU64(v, out) {
  let u = v & MASK64;
  while (true) {
    const rest = u >> 7n;
    if (rest === 0n) {
      out.push(Number(u & 127n));
      break;
    }
    out.push(Number((u & 127n) | 128n));
    u = rest;
  }
}

function pushVarintInt(v, out) {
  pushVarintU64(BigInt.asUintN(64, BigInt(v)), out);
}

function pushTag(fnum, wt, out) {
  pushVarintInt((fnum << 3) | wt, out);
}

function pushFixed32(v, out) {
  const u = v >>> 0;
  out.push(u & 0xff, (u >>> 8) & 0xff, (u >>> 16) & 0xff, (u >>> 24) & 0xff);
}

function pushFixed64(v, out) {
  let u = v & MASK64;
  for (let k = 0; k < 8; k++) {
    out.push(Number(u & 0xffn));
    u >>= 8n;
  }
}

function pushLenDelim(fnum, payload, out) {
  pushTag(fnum, 2, out);
  pushVarintInt(payload.length, out);
  for (let i = 0; i < payload.length; i++) out.push(payload[i]);
}

function pushString(fnum, s, out) {
  pushLenDelim(fnum, textEncoder.encode(s), out);
}

function encodeHeader(h) {
  const out = [];
  pushTag(1, 0, out); pushVarintInt(h.seq, out);
  pushTag(2, 1, out); pushFixed64(h.traceId, out);
  pushString(3, h.host, out);
  pushTag(4, 5, out); pushFixed32(h.ipHash, out);
  return out;
}

function encodeMetrics(m) {
  const packed = [];
  for (let i = 0; i < m.samples.length; i++) pushVarintInt(m.samples[i], packed);
  const out = [];
  pushTag(1, 0, out); pushVarintU64(zigzagEncode(m.deltaUs), out);
  pushTag(2, 5, out); pushFixed32(m.crc, out);
  pushLenDelim(3, packed, out);
  pushTag(4, 1, out); pushFixed64(m.bitmap, out);
  return out;
}

function encodeTelemetry(msg, withUnknown) {
  const packedDeltas = [];
  for (let i = 0; i < msg.deltas.length; i++) pushVarintU64(zigzagEncode(msg.deltas[i]), packedDeltas);
  const out = [];
  pushLenDelim(1, encodeHeader(msg.header), out);
  pushLenDelim(2, encodeMetrics(msg.metrics), out);
  pushTag(3, 0, out); pushVarintInt(msg.severity, out);
  pushString(4, msg.service, out);
  pushTag(5, 0, out); pushVarintU64(zigzagEncode(msg.clockSkewNs), out);
  pushTag(6, 5, out); pushFixed32(msg.flags, out);
  pushTag(7, 1, out); pushFixed64(msg.epochNs, out);
  pushLenDelim(8, packedDeltas, out);
  if (withUnknown) {
    pushTag(99, 0, out); pushVarintInt(1234567, out);
    pushTag(100, 1, out); pushFixed64(msg.epochNs ^ 1n, out);
    pushString(101, "unknown-extension-payload", out);
    pushTag(102, 5, out); pushFixed32((msg.flags ^ 255) >>> 0, out);
  }
  return Uint8Array.from(out);
}

function decodeVarint(buf, pos, end) {
  let acc = 0n;
  let shift = 0n;
  while (true) {
    if (shift >= 64n) return { ok: false, tag: "varintOverflow" };
    if (pos >= end) return { ok: false, tag: "eof" };
    const b = buf[pos++];
    acc |= (BigInt(b & 127) << shift) & MASK64;
    if ((b & 128) === 0) return { ok: true, value: acc, next: pos };
    shift += 7n;
  }
}

function decodeFixed32(buf, pos, end) {
  if (pos + 4 > end) return { ok: false, tag: "eof" };
  const v = (buf[pos] | (buf[pos + 1] << 8) | (buf[pos + 2] << 16) | (buf[pos + 3] << 24)) >>> 0;
  return { ok: true, value: v, next: pos + 4 };
}

function decodeFixed64(buf, pos, end) {
  if (pos + 8 > end) return { ok: false, tag: "eof" };
  const lo = (buf[pos] | (buf[pos + 1] << 8) | (buf[pos + 2] << 16) | (buf[pos + 3] << 24)) >>> 0;
  const hi = (buf[pos + 4] | (buf[pos + 5] << 8) | (buf[pos + 6] << 16) | (buf[pos + 7] << 24)) >>> 0;
  return { ok: true, value: BigInt(lo) | (BigInt(hi) << 32n), next: pos + 8 };
}

function decodeLenDelim(buf, pos, end) {
  const l = decodeVarint(buf, pos, end);
  if (!l.ok) return l;
  const n = Number(BigInt.asIntN(64, l.value));
  if (n < 0 || l.next + n > end) return { ok: false, tag: "badLength" };
  return { ok: true, data: buf.subarray(l.next, l.next + n), next: l.next + n };
}

function skipUnknown(buf, pos, end, wt) {
  if (wt === 0) {
    const r = decodeVarint(buf, pos, end);
    return r.ok ? { ok: true, next: r.next } : r;
  }
  if (wt === 1) return pos + 8 > end ? { ok: false, tag: "eof" } : { ok: true, next: pos + 8 };
  if (wt === 2) {
    const r = decodeLenDelim(buf, pos, end);
    return r.ok ? { ok: true, next: r.next } : r;
  }
  if (wt === 5) return pos + 4 > end ? { ok: false, tag: "eof" } : { ok: true, next: pos + 4 };
  return { ok: false, tag: "badWireType" };
}

function decodeHeader(buf, start, end, h) {
  let pos = start;
  while (pos < end) {
    const tag = decodeVarint(buf, pos, end);
    if (!tag.ok) return tag;
    pos = tag.next;
    const raw = Number(BigInt.asIntN(64, tag.value));
    const fnum = raw >> 3;
    const wt = raw & 7;
    if (fnum === 1 && wt === 0) {
      const r = decodeVarint(buf, pos, end); if (!r.ok) return r;
      h.seq = Number(BigInt.asIntN(64, r.value)); pos = r.next;
    } else if (fnum === 2 && wt === 1) {
      const r = decodeFixed64(buf, pos, end); if (!r.ok) return r;
      h.traceId = r.value; pos = r.next;
    } else if (fnum === 3 && wt === 2) {
      const d = decodeLenDelim(buf, pos, end); if (!d.ok) return d;
      try { h.host = textDecoder.decode(d.data); } catch { return { ok: false, tag: "invalidUtf8" }; }
      pos = d.next;
    } else if (fnum === 4 && wt === 5) {
      const r = decodeFixed32(buf, pos, end); if (!r.ok) return r;
      h.ipHash = r.value; pos = r.next;
    } else {
      const sk = skipUnknown(buf, pos, end, wt); if (!sk.ok) return sk;
      pos = sk.next;
    }
  }
  return { ok: true, value: h };
}

function decodeMetrics(buf, start, end, m) {
  let pos = start;
  while (pos < end) {
    const tag = decodeVarint(buf, pos, end);
    if (!tag.ok) return tag;
    pos = tag.next;
    const raw = Number(BigInt.asIntN(64, tag.value));
    const fnum = raw >> 3;
    const wt = raw & 7;
    if (fnum === 1 && wt === 0) {
      const r = decodeVarint(buf, pos, end); if (!r.ok) return r;
      m.deltaUs = Number(zigzagDecode(r.value)); pos = r.next;
    } else if (fnum === 2 && wt === 5) {
      const r = decodeFixed32(buf, pos, end); if (!r.ok) return r;
      m.crc = r.value; pos = r.next;
    } else if (fnum === 3 && wt === 2) {
      const d = decodeLenDelim(buf, pos, end); if (!d.ok) return d;
      let p = 0;
      while (p < d.data.length) {
        const v = decodeVarint(d.data, p, d.data.length); if (!v.ok) return v;
        m.samples.push(Number(BigInt.asIntN(64, v.value)));
        p = v.next;
      }
      pos = d.next;
    } else if (fnum === 4 && wt === 1) {
      const r = decodeFixed64(buf, pos, end); if (!r.ok) return r;
      m.bitmap = r.value; pos = r.next;
    } else {
      const sk = skipUnknown(buf, pos, end, wt); if (!sk.ok) return sk;
      pos = sk.next;
    }
  }
  return { ok: true, value: m };
}

function decodeTelemetry(buf) {
  const msg = {
    header: { seq: 0, traceId: 0n, host: "", ipHash: 0 },
    metrics: { deltaUs: 0, crc: 0, samples: [], bitmap: 0n },
    severity: 0,
    service: "",
    clockSkewNs: 0,
    flags: 0,
    epochNs: 0n,
    deltas: [],
  };
  let pos = 0;
  const end = buf.length;
  let skipped = 0;
  while (pos < end) {
    const tag = decodeVarint(buf, pos, end);
    if (!tag.ok) return tag;
    pos = tag.next;
    const raw = Number(BigInt.asIntN(64, tag.value));
    const fnum = raw >> 3;
    const wt = raw & 7;
    if (fnum === 1 && wt === 2) {
      const d = decodeLenDelim(buf, pos, end); if (!d.ok) return d;
      const hr = decodeHeader(d.data, 0, d.data.length, msg.header); if (!hr.ok) return hr;
      pos = d.next;
    } else if (fnum === 2 && wt === 2) {
      const d = decodeLenDelim(buf, pos, end); if (!d.ok) return d;
      const mr = decodeMetrics(d.data, 0, d.data.length, msg.metrics); if (!mr.ok) return mr;
      pos = d.next;
    } else if (fnum === 3 && wt === 0) {
      const r = decodeVarint(buf, pos, end); if (!r.ok) return r;
      msg.severity = Number(BigInt.asIntN(64, r.value)); pos = r.next;
    } else if (fnum === 4 && wt === 2) {
      const d = decodeLenDelim(buf, pos, end); if (!d.ok) return d;
      try { msg.service = textDecoder.decode(d.data); } catch { return { ok: false, tag: "invalidUtf8" }; }
      pos = d.next;
    } else if (fnum === 5 && wt === 0) {
      const r = decodeVarint(buf, pos, end); if (!r.ok) return r;
      msg.clockSkewNs = Number(zigzagDecode(r.value)); pos = r.next;
    } else if (fnum === 6 && wt === 5) {
      const r = decodeFixed32(buf, pos, end); if (!r.ok) return r;
      msg.flags = r.value; pos = r.next;
    } else if (fnum === 7 && wt === 1) {
      const r = decodeFixed64(buf, pos, end); if (!r.ok) return r;
      msg.epochNs = r.value; pos = r.next;
    } else if (fnum === 8 && wt === 2) {
      const d = decodeLenDelim(buf, pos, end); if (!d.ok) return d;
      let p = 0;
      while (p < d.data.length) {
        const v = decodeVarint(d.data, p, d.data.length); if (!v.ok) return v;
        msg.deltas.push(Number(zigzagDecode(v.value)));
        p = v.next;
      }
      pos = d.next;
    } else {
      const sk = skipUnknown(buf, pos, end, wt); if (!sk.ok) return sk;
      pos = sk.next;
      skipped++;
    }
  }
  return { ok: true, msg, skipped };
}

function msgEqual(a, b) {
  if (
    a.header.seq !== b.header.seq || a.header.traceId !== b.header.traceId ||
    a.header.host !== b.header.host || a.header.ipHash !== b.header.ipHash ||
    a.metrics.deltaUs !== b.metrics.deltaUs || a.metrics.crc !== b.metrics.crc ||
    a.metrics.bitmap !== b.metrics.bitmap || a.severity !== b.severity ||
    a.service !== b.service || a.clockSkewNs !== b.clockSkewNs ||
    a.flags !== b.flags || a.epochNs !== b.epochNs ||
    a.metrics.samples.length !== b.metrics.samples.length ||
    a.deltas.length !== b.deltas.length
  ) return false;
  for (let i = 0; i < a.metrics.samples.length; i++) {
    if (a.metrics.samples[i] !== b.metrics.samples[i]) return false;
  }
  for (let i = 0; i < a.deltas.length; i++) {
    if (a.deltas[i] !== b.deltas[i]) return false;
  }
  return true;
}

function transformMessage(m) {
  const errs = [];
  if (!(m.header.seq >= 0 && m.header.seq < 10000000)) errs.push("badSeq");
  if (!(m.severity >= 0 && m.severity <= 5)) errs.push("badSeverity");
  if (!(m.header.host.length >= 3)) errs.push("badHost");
  if (!(m.metrics.samples.length > 0)) errs.push("emptySamples");
  if (errs.length > 0) return { ok: false, errs };
  return {
    ok: true,
    value: {
      header: { ...m.header, seq: m.header.seq + 1, host: `${m.header.host}.v2` },
      metrics: { ...m.metrics, deltaUs: m.metrics.deltaUs - 37 },
      severity: (m.severity + 1) % 6,
      service: m.service,
      clockSkewNs: m.clockSkewNs + 125,
      flags: m.flags,
      epochNs: m.epochNs,
      deltas: m.deltas,
    },
  };
}

const hosts = ["edge-01", "edge-02", "core-01", "core-02", "gw-eu01", "gw-ap01"];
const svcs = ["telemetry", "payments", "catalog", "indexer", "auth-svc"];

function makeMsg(i) {
  const hiTrace = BigInt(1000 + (i % 997)) << 32n;
  const loTrace = BigInt((2654435761 + i * 17) >>> 0);
  const ipHash = (167772161 + i * 257) >>> 0;
  const crc = (305419896 + i * 4099) >>> 0;
  const hiBmp = BigInt((i * 73) % 65536) << 32n;
  const loBmp = BigInt(((i * 9973 + 12345) % 4294967295) >>> 0);
  const epochNs = BigInt(1700000000 + i) * 1000000n;
  const samples = new Array(56);
  for (let j = 0; j < 56; j++) samples[j] = 10 + ((i * 17 + j * 131) % 8192);
  const deltas = new Array(44);
  for (let j = 0; j < 44; j++) deltas[j] = ((i * 29 + j * 97) % 2001) - 1000;
  return {
    header: { seq: i, traceId: hiTrace | loTrace, host: hosts[i % 6], ipHash },
    metrics: { deltaUs: ((i * 313) % 40001) - 20000, crc, samples, bitmap: hiBmp | loBmp },
    severity: i % 250 === 249 ? 99 : i % 6,
    service: svcs[(i * 3) % 5],
    clockSkewNs: ((i * 919) % 2000001) - 1000000,
    flags: (i * 131071 + 42) >>> 0,
    epochNs,
    deltas,
  };
}

function fnvUpdate(buf, h) {
  for (let i = 0; i < buf.length; i++) h = Math.imul(h ^ buf[i], 16777619) >>> 0;
  return h;
}

let wire1Bytes = 0;
let wire2Bytes = 0;
let validCount = 0;
let invalidCount = 0;
let skippedFields = 0;
let roundTripOk = 0;
let sampleSum = 0n;
let deltaSum = 0n;
let checksum = 2166136261 >>> 0;

for (let i = 0; i < 6000; i++) {
  const orig = makeMsg(i);
  const wire1 = encodeTelemetry(orig, i % 3 === 0);
  const d1 = decodeTelemetry(wire1);
  if (!d1.ok) continue;
  const same1 = msgEqual(d1.msg, orig);
  const tx = transformMessage(d1.msg);
  wire1Bytes += wire1.length;
  skippedFields += d1.skipped;
  if (tx.ok) {
    validCount++;
    const wire2 = encodeTelemetry(tx.value, false);
    wire2Bytes += wire2.length;
    checksum = fnvUpdate(wire2, checksum);
    const d2 = decodeTelemetry(wire2);
    if (d2.ok) {
      if (same1 && msgEqual(d2.msg, tx.value)) roundTripOk++;
      for (let j = 0; j < d2.msg.metrics.samples.length; j++) sampleSum += BigInt(d2.msg.metrics.samples[j]);
      for (let j = 0; j < d2.msg.deltas.length; j++) deltaSum += BigInt(d2.msg.deltas[j]);
      deltaSum += BigInt(d2.msg.metrics.deltaUs) + BigInt(d2.msg.clockSkewNs);
    }
  } else {
    invalidCount += tx.errs.length;
    if (same1) roundTripOk++;
  }
}

const errs = [
  decodeTelemetry(Uint8Array.from([48, 1, 2])),
  decodeTelemetry(Uint8Array.from([24, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 1])),
  decodeTelemetry(Uint8Array.from([11])),
].map((r) => (r.ok ? "ok" : r.tag)).join(",");

console.log(
  `msgs=6000 wire1=${wire1Bytes} wire2=${wire2Bytes} valid=${validCount} invalid=${invalidCount} skipped=${skippedFields} ok=${roundTripOk} sampleSum=${sampleSum} deltaSum=${deltaSum} checksum=${checksum} errs=${errs}`,
);
