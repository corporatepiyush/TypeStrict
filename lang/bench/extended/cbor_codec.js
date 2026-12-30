// Full RFC 8949 CBOR Binary Encoder & Decoder (JavaScript twin of cbor_codec.ts).
"use strict";

const textEncoder = new TextEncoder();
const textDecoder = new TextDecoder("utf-8", { fatal: true });

function encodeHead(major, arg, out) {
  const mt = major << 5;
  if (arg < 24n) {
    out.push(mt | Number(arg));
  } else if (arg <= 255n) {
    out.push(mt | 24, Number(arg));
  } else if (arg <= 65535n) {
    const v = Number(arg);
    out.push(mt | 25, (v >>> 8) & 0xff, v & 0xff);
  } else if (arg <= 4294967295n) {
    const v = Number(arg);
    out.push(mt | 26, (v >>> 24) & 0xff, (v >>> 16) & 0xff, (v >>> 8) & 0xff, v & 0xff);
  } else {
    const hi = Number((arg >> 32n) & 0xffffffffn);
    const lo = Number(arg & 0xffffffffn);
    out.push(
      mt | 27,
      (hi >>> 24) & 0xff, (hi >>> 16) & 0xff, (hi >>> 8) & 0xff, hi & 0xff,
      (lo >>> 24) & 0xff, (lo >>> 16) & 0xff, (lo >>> 8) & 0xff, lo & 0xff,
    );
  }
}

function encodeInto(v, out) {
  switch (v.tag) {
    case "uint":
      encodeHead(0, v.value, out);
      break;
    case "nint":
      encodeHead(1, -1n - v.value, out);
      break;
    case "bytes":
      encodeHead(2, BigInt(v.value.length), out);
      for (let i = 0; i < v.value.length; i++) out.push(v.value[i]);
      break;
    case "text": {
      const raw = textEncoder.encode(v.value);
      encodeHead(3, BigInt(raw.length), out);
      for (let i = 0; i < raw.length; i++) out.push(raw[i]);
      break;
    }
    case "array":
      encodeHead(4, BigInt(v.items.length), out);
      for (let i = 0; i < v.items.length; i++) encodeInto(v.items[i], out);
      break;
    case "map":
      encodeHead(5, BigInt(v.entries.length), out);
      for (let i = 0; i < v.entries.length; i++) {
        encodeInto(v.entries[i].key, out);
        encodeInto(v.entries[i].value, out);
      }
      break;
    case "bool":
      out.push(v.value ? 245 : 244);
      break;
    case "null":
      out.push(246);
      break;
  }
}

function encodeCbor(v) {
  const out = [];
  encodeInto(v, out);
  return Uint8Array.from(out);
}

function readArg(buf, pos, ai) {
  if (ai < 24) return { ok: true, arg: BigInt(ai), next: pos };
  if (ai === 24) {
    if (pos + 1 > buf.length) return { ok: false, tag: "eof" };
    return { ok: true, arg: BigInt(buf[pos]), next: pos + 1 };
  }
  if (ai === 25) {
    if (pos + 2 > buf.length) return { ok: false, tag: "eof" };
    return { ok: true, arg: BigInt((buf[pos] << 8) | buf[pos + 1]), next: pos + 2 };
  }
  if (ai === 26) {
    if (pos + 4 > buf.length) return { ok: false, tag: "eof" };
    const v = ((buf[pos] << 24) | (buf[pos + 1] << 16) | (buf[pos + 2] << 8) | buf[pos + 3]) >>> 0;
    return { ok: true, arg: BigInt(v), next: pos + 4 };
  }
  if (ai === 27) {
    if (pos + 8 > buf.length) return { ok: false, tag: "eof" };
    const hi = ((buf[pos] << 24) | (buf[pos + 1] << 16) | (buf[pos + 2] << 8) | buf[pos + 3]) >>> 0;
    const lo = ((buf[pos + 4] << 24) | (buf[pos + 5] << 16) | (buf[pos + 6] << 8) | buf[pos + 7]) >>> 0;
    if (hi >= 2147483648) return { ok: false, tag: "badHeader" };
    return { ok: true, arg: (BigInt(hi) << 32n) | BigInt(lo), next: pos + 8 };
  }
  return { ok: false, tag: "badHeader" };
}

function decodeAt(buf, pos) {
  if (pos >= buf.length) return { ok: false, tag: "eof" };
  const head = buf[pos++];
  const major = head >> 5;
  const ai = head & 31;
  if (major === 0) {
    const a = readArg(buf, pos, ai);
    if (!a.ok) return a;
    return { ok: true, value: { tag: "uint", value: a.arg }, next: a.next };
  }
  if (major === 1) {
    const a = readArg(buf, pos, ai);
    if (!a.ok) return a;
    return { ok: true, value: { tag: "nint", value: -1n - a.arg }, next: a.next };
  }
  if (major === 2) {
    const a = readArg(buf, pos, ai);
    if (!a.ok) return a;
    const n = Number(a.arg);
    if (a.next + n > buf.length) return { ok: false, tag: "eof" };
    return { ok: true, value: { tag: "bytes", value: buf.subarray(a.next, a.next + n) }, next: a.next + n };
  }
  if (major === 3) {
    const a = readArg(buf, pos, ai);
    if (!a.ok) return a;
    const n = Number(a.arg);
    if (a.next + n > buf.length) return { ok: false, tag: "eof" };
    let s;
    try {
      s = textDecoder.decode(buf.subarray(a.next, a.next + n));
    } catch {
      return { ok: false, tag: "invalidUtf8" };
    }
    return { ok: true, value: { tag: "text", value: s }, next: a.next + n };
  }
  if (major === 4) {
    const a = readArg(buf, pos, ai);
    if (!a.ok) return a;
    const n = Number(a.arg);
    const items = new Array(n);
    let cur = a.next;
    for (let i = 0; i < n; i++) {
      const item = decodeAt(buf, cur);
      if (!item.ok) return item;
      items[i] = item.value;
      cur = item.next;
    }
    return { ok: true, value: { tag: "array", items }, next: cur };
  }
  if (major === 5) {
    const a = readArg(buf, pos, ai);
    if (!a.ok) return a;
    const n = Number(a.arg);
    const entries = new Array(n);
    let cur = a.next;
    for (let i = 0; i < n; i++) {
      const k = decodeAt(buf, cur);
      if (!k.ok) return k;
      const v = decodeAt(buf, k.next);
      if (!v.ok) return v;
      entries[i] = { key: k.value, value: v.value };
      cur = v.next;
    }
    return { ok: true, value: { tag: "map", entries }, next: cur };
  }
  if (major === 7) {
    if (ai === 20) return { ok: true, value: { tag: "bool", value: false }, next: pos };
    if (ai === 21) return { ok: true, value: { tag: "bool", value: true }, next: pos };
    if (ai === 22) return { ok: true, value: { tag: "null" }, next: pos };
    return { ok: false, tag: "badHeader" };
  }
  return { ok: false, tag: "badHeader" };
}

function decodeCbor(buf) {
  const res = decodeAt(buf, 0);
  if (!res.ok) return res;
  if (res.next !== buf.length) return { ok: false, tag: "badHeader" };
  return res;
}

function cborEqual(a, b) {
  if (a.tag !== b.tag) return false;
  switch (a.tag) {
    case "uint":
    case "nint":
    case "text":
    case "bool":
      return a.value === b.value;
    case "null":
      return true;
    case "bytes": {
      if (a.value.length !== b.value.length) return false;
      for (let i = 0; i < a.value.length; i++) {
        if (a.value[i] !== b.value[i]) return false;
      }
      return true;
    }
    case "array":
      if (a.items.length !== b.items.length) return false;
      for (let i = 0; i < a.items.length; i++) {
        if (!cborEqual(a.items[i], b.items[i])) return false;
      }
      return true;
    case "map":
      if (a.entries.length !== b.entries.length) return false;
      for (let i = 0; i < a.entries.length; i++) {
        if (!cborEqual(a.entries[i].key, b.entries[i].key) || !cborEqual(a.entries[i].value, b.entries[i].value)) {
          return false;
        }
      }
      return true;
  }
  return false;
}

function walkStats(v, s) {
  s.nodes++;
  switch (v.tag) {
    case "uint": s.uintSum += v.value; break;
    case "nint": s.nintSum += v.value; break;
    case "bytes": s.byteCount += v.value.length; break;
    case "text": s.byteCount += v.value.length; break;
    case "array":
      for (let i = 0; i < v.items.length; i++) walkStats(v.items[i], s);
      break;
    case "map":
      for (let i = 0; i < v.entries.length; i++) {
        walkStats(v.entries[i].key, s);
        walkStats(v.entries[i].value, s);
      }
      break;
  }
}

const regions = ["us-east", "us-west", "eu-central", "ap-south", "ca-central"];
const services = ["ingest", "router", "storage", "billing", "auth-α", "search-β"];

const ops = ["db.query", "rpc.call", "cache.get", "auth.verify", "queue.push"];

function makeSpan(docIdx, spanIdx) {
  const seed = docIdx * 7 + spanIdx * 13;
  const plen = 10 + (seed % 12);
  const payload = new Uint8Array(plen);
  for (let j = 0; j < plen; j++) payload[j] = (seed * 31 + j * 17 + 7) % 256;
  return {
    tag: "map",
    entries: [
      { key: { tag: "text", value: "spanId" }, value: { tag: "uint", value: BigInt(10000 + seed * 37) } },
      { key: { tag: "text", value: "skew" }, value: { tag: "nint", value: BigInt(-1 - ((seed * 89) % 4096)) } },
      { key: { tag: "text", value: "op" }, value: { tag: "text", value: ops[seed % 5] } },
      { key: { tag: "text", value: "ok" }, value: { tag: "bool", value: seed % 7 !== 0 } },
      { key: { tag: "text", value: "payload" }, value: { tag: "bytes", value: payload } },
      {
        key: { tag: "text", value: "attrs" },
        value: {
          tag: "map",
          entries: [
            { key: { tag: "text", value: "code" }, value: { tag: "uint", value: BigInt(200 + (seed % 5) * 100) } },
            { key: { tag: "text", value: "retry" }, value: { tag: "uint", value: BigInt(seed % 4) } },
            {
              key: { tag: "text", value: "hist" },
              value: {
                tag: "array",
                items: [
                  { tag: "uint", value: BigInt(seed % 23) },
                  { tag: "nint", value: BigInt(-1 - (seed % 100)) },
                  { tag: "uint", value: BigInt(500 + (seed % 2000)) },
                ],
              },
            },
          ],
        },
      },
    ],
  };
}

function makeDoc(i) {
  const blobLen = 8 + (i % 16);
  const blob = new Uint8Array(blobLen);
  for (let j = 0; j < blobLen; j++) blob[j] = (i * 31 + j * 17 + 7) % 256;
  const svc = services[i % services.length];
  const reg = regions[(i * 3) % regions.length];
  const negDelta = BigInt(-1 - ((i * 131 + 19) % 70000));
  const negSmall = BigInt(-1 - (i % 24));
  const ts = 1700000000000n + BigInt(i) * 1000n;
  const note = i % 5 === 0 ? { tag: "null" } : { tag: "text", value: `evt-${i}-${svc}` };
  const meta = {
    tag: "map",
    entries: [
      { key: { tag: "text", value: "region" }, value: { tag: "text", value: reg } },
      { key: { tag: "text", value: "retries" }, value: { tag: "uint", value: BigInt(i % 7) } },
      {
        key: { tag: "text", value: "flags" },
        value: {
          tag: "array",
          items: [
            { tag: "uint", value: BigInt(i % 256) },
            { tag: "nint", value: BigInt(-1 - (i % 300)) },
            { tag: "bool", value: i % 2 === 0 },
          ],
        },
      },
    ],
  };
  const readings = {
    tag: "array",
    items: [
      { tag: "uint", value: BigInt(i % 24) },
      { tag: "uint", value: BigInt(1000 + (i * 97) % 60000) },
      { tag: "nint", value: negSmall },
      { tag: "nint", value: negDelta },
      { tag: "bool", value: i % 3 !== 0 },
      { tag: "text", value: `tag:${i % 41}` },
    ],
  };
  const spans = new Array(8);
  for (let j = 0; j < 8; j++) spans[j] = makeSpan(i, j);
  return {
    tag: "map",
    entries: [
      { key: { tag: "text", value: "id" }, value: { tag: "uint", value: BigInt(100000 + i * 7919) } },
      { key: { tag: "text", value: "ts" }, value: { tag: "uint", value: ts } },
      { key: { tag: "text", value: "delta" }, value: { tag: "nint", value: negDelta } },
      { key: { tag: "text", value: "service" }, value: { tag: "text", value: svc } },
      { key: { tag: "text", value: "ok" }, value: { tag: "bool", value: i % 4 !== 0 } },
      { key: { tag: "text", value: "note" }, value: note },
      { key: { tag: "text", value: "blob" }, value: { tag: "bytes", value: blob } },
      { key: { tag: "text", value: "readings" }, value: readings },
      { key: { tag: "text", value: "meta" }, value: meta },
      { key: { tag: "text", value: "spans" }, value: { tag: "array", items: spans } },
    ],
  };
}

function fnvUpdate(buf, h) {
  for (let i = 0; i < buf.length; i++) {
    h = Math.imul(h ^ buf[i], 16777619) >>> 0;
  }
  return h;
}

let encodedBytes = 0;
let matched = 0;
let checksum = 2166136261 >>> 0;
const stats = { nodes: 0, uintSum: 0n, nintSum: 0n, byteCount: 0 };

for (let i = 0; i < 2500; i++) {
  const doc = makeDoc(i);
  const wire = encodeCbor(doc);
  checksum = fnvUpdate(wire, checksum);
  encodedBytes += wire.length;
  const dec = decodeCbor(wire);
  if (dec.ok) {
    if (cborEqual(doc, dec.value)) matched++;
    walkStats(dec.value, stats);
  }
}

const errs = [
  decodeCbor(Uint8Array.from([26, 0, 1])),
  decodeCbor(Uint8Array.from([98, 255, 254])),
  decodeCbor(Uint8Array.from([255])),
].map((r) => (r.ok ? "ok" : r.tag)).join(",");

console.log(
  `docs=2500 encodedBytes=${encodedBytes} nodes=${stats.nodes} matched=${matched} uintSum=${stats.uintSum} nintSum=${stats.nintSum} byteCount=${stats.byteCount} checksum=${checksum} errs=${errs}`,
);
