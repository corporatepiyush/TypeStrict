// End-to-end CSV parser -> Partitioned Columnar Binary Table Encoder/Decoder
// -> Analytical Query Engine (JavaScript twin of csv_parquet_col.ts).
"use strict";

const textEncoder = new TextEncoder();
const textDecoder = new TextDecoder("utf-8", { fatal: true });
const MASK64 = 0xffffffffffffffffn;

// IEEE CRC32 table
const crcTable = new Uint32Array(256);
for (let i = 0; i < 256; i++) {
  let c = i >>> 0;
  for (let bit = 0; bit < 8; bit++) {
    c = (c & 1) !== 0 ? ((c >>> 1) ^ 0xedb88320) >>> 0 : (c >>> 1);
  }
  crcTable[i] = c;
}

function crc32Range(buf, start, end) {
  let crc = 0xffffffff;
  for (let i = start; i < end; i++) {
    crc = (crcTable[(crc ^ buf[i]) & 255] ^ (crc >>> 8)) >>> 0;
  }
  return (crc ^ 0xffffffff) >>> 0;
}

const regions = [
  "us-east", "us-west", "eu-central", "eu-west",
  "ap-south", "ap-northeast", "sa-east", "ca-central",
];

function buildCsv(n) {
  const lines = new Array(n + 1);
  lines[0] = "region,timestamp,amount,latency,active";
  for (let i = 0; i < n; i++) {
    const reg = regions[(i * 5 + Math.trunc(i / 13)) % 8];
    const ts = 1700000000 + i * 7 + ((i * 19) % 21) - 10;
    const amount = (100 + ((i * 73 + (i % 11) * 29) % 19900)) / 4.0;
    const latency = 0.125 + ((i * 53 + (i % 17) * 19) % 799) * 0.25;
    const active = (Math.trunc(i / 7) + Math.trunc(i / 19)) % 3 !== 0;
    lines[i + 1] = `${reg},${ts},${amount.toFixed(2)},${latency.toFixed(3)},${active}`;
  }
  return lines.join("\n");
}

function parseCsv(csv) {
  const lines = csv.split("\n");
  if (lines.length < 1 || lines[0] !== "region,timestamp,amount,latency,active") {
    return { ok: false, tag: "badCsv" };
  }
  const rows = new Array(lines.length - 1);
  for (let i = 1; i < lines.length; i++) {
    const cols = lines[i].split(",");
    if (cols.length !== 5) return { ok: false, tag: "badCsv" };
    const ts = Number.parseInt(cols[1], 10);
    const amt = Number.parseFloat(cols[2]);
    const lat = Number.parseFloat(cols[3]);
    let act;
    if (cols[4] === "true") act = true;
    else if (cols[4] === "false") act = false;
    else return { ok: false, tag: "badCsv" };
    rows[i - 1] = { region: cols[0], timestamp: ts, amount: amt, latency: lat, active: act };
  }
  return { ok: true, value: rows };
}

function zigzagEncode(n) {
  const b = BigInt(n);
  return ((b << 1n) ^ (b < 0n ? -1n : 0n)) & MASK64;
}

function zigzagDecode(u) {
  const s = BigInt.asIntN(64, u >> 1n);
  return Number((u & 1n) !== 0n ? (s ^ -1n) : s);
}

function pushVarint(v, out) {
  let u = v & MASK64;
  while (true) {
    const rest = u >> 7n;
    if (rest === 0n) { out.push(Number(u & 127n)); break; }
    out.push(Number((u & 127n) | 128n));
    u = rest;
  }
}

function pushU16Be(v, out) {
  out.push((v >>> 8) & 255, v & 255);
}

function pushU32Be(v, out) {
  out.push((v >>> 24) & 255, (v >>> 16) & 255, (v >>> 8) & 255, v & 255);
}

function encodePartition(rows, start, end, out) {
  const count = end - start;
  // Col 0: string dictionary
  const dictMap = new Map();
  const dictEntries = [];
  const ids = new Array(count);
  for (let i = 0; i < count; i++) {
    const reg = rows[start + i].region;
    let id = dictMap.get(reg);
    if (id === undefined) {
      id = dictEntries.length;
      dictMap.set(reg, id);
      dictEntries.push(reg);
    }
    ids[i] = id;
  }
  const c0 = [];
  pushU16Be(dictEntries.length, c0);
  for (let i = 0; i < dictEntries.length; i++) {
    const raw = textEncoder.encode(dictEntries[i]);
    pushU16Be(raw.length, c0);
    for (let j = 0; j < raw.length; j++) c0.push(raw[j]);
  }
  for (let i = 0; i < count; i++) c0.push(ids[i]);

  // Col 1: delta+zigzag int64 timestamps
  const c1 = [];
  if (count > 0) {
    let prev = rows[start].timestamp;
    pushVarint(zigzagEncode(prev), c1);
    for (let i = 1; i < count; i++) {
      const cur = rows[start + i].timestamp;
      pushVarint(zigzagEncode(cur - prev), c1);
      prev = cur;
    }
  }

  // Col 2: scaled int32 amounts (*100)
  const c2 = [];
  for (let i = 0; i < count; i++) {
    pushU32Be(Math.round(rows[start + i].amount * 100.0) | 0, c2);
  }

  // Col 3: scaled uint32 latencies (*1000)
  const c3 = [];
  for (let i = 0; i < count; i++) {
    pushU32Be(Math.round(rows[start + i].latency * 1000.0) >>> 0, c3);
  }

  // Col 4: RLE booleans
  const c4 = [];
  if (count > 0) {
    let curVal = rows[start].active;
    let curLen = 1;
    for (let i = 1; i < count; i++) {
      const v = rows[start + i].active;
      if (v === curVal && curLen < 255) {
        curLen++;
      } else {
        c4.push(curLen, curVal ? 1 : 0);
        curVal = v;
        curLen = 1;
      }
    }
    c4.push(curLen, curVal ? 1 : 0);
  }

  pushU32Be(count, out);
  pushU32Be(c0.length, out);
  pushU32Be(c1.length, out);
  pushU32Be(c2.length, out);
  pushU32Be(c3.length, out);
  pushU32Be(c4.length, out);
  for (let i = 0; i < c0.length; i++) out.push(c0[i]);
  for (let i = 0; i < c1.length; i++) out.push(c1[i]);
  for (let i = 0; i < c2.length; i++) out.push(c2[i]);
  for (let i = 0; i < c3.length; i++) out.push(c3[i]);
  for (let i = 0; i < c4.length; i++) out.push(c4[i]);
}

function encodeTable(rows) {
  const chunkSize = 3000;
  const numParts = Math.ceil(rows.length / chunkSize);
  const out = [0x43, 0x4f, 0x4c, 0x54]; // "COLT"
  pushU16Be(1, out);
  pushU32Be(rows.length, out);
  pushU16Be(numParts, out);
  for (let start = 0; start < rows.length; start += chunkSize) {
    encodePartition(rows, start, Math.min(start + chunkSize, rows.length), out);
  }
  const buf = new Uint8Array(out.length + 4);
  for (let i = 0; i < out.length; i++) buf[i] = out[i];
  const crc = crc32Range(buf, 0, out.length);
  buf[out.length] = (crc >>> 24) & 255;
  buf[out.length + 1] = (crc >>> 16) & 255;
  buf[out.length + 2] = (crc >>> 8) & 255;
  buf[out.length + 3] = crc & 255;
  return buf;
}

function readU16Be(buf, pos) {
  return (buf[pos] << 8) | buf[pos + 1];
}

function readU32Be(buf, pos) {
  return ((buf[pos] << 24) | (buf[pos + 1] << 16) | (buf[pos + 2] << 8) | buf[pos + 3]) >>> 0;
}

function readI32Be(buf, pos) {
  return (buf[pos] << 24) | (buf[pos + 1] << 16) | (buf[pos + 2] << 8) | buf[pos + 3];
}

function decodeVarint(buf, pos, end) {
  let acc = 0n;
  let shift = 0n;
  while (true) {
    if (shift >= 64n || pos >= end) return { ok: false, tag: "truncated" };
    const b = buf[pos++];
    acc |= (BigInt(b & 127) << shift) & MASK64;
    if ((b & 128) === 0) return { ok: true, value: acc, next: pos };
    shift += 7n;
  }
}

function decodeTable(buf) {
  if (buf.length < 16) return { ok: false, tag: "truncated" };
  if (buf[0] !== 0x43 || buf[1] !== 0x4f || buf[2] !== 0x4c || buf[3] !== 0x54) {
    return { ok: false, tag: "badMagic" };
  }
  const bodyEnd = buf.length - 4;
  const expectedCrc = readU32Be(buf, bodyEnd);
  if (crc32Range(buf, 0, bodyEnd) !== expectedCrc) return { ok: false, tag: "badCrc" };

  const totalRows = readU32Be(buf, 6);
  const partCnt = readU16Be(buf, 10);
  let pos = 12;
  const rows = [];

  for (let p = 0; p < partCnt; p++) {
    if (pos + 24 > bodyEnd) return { ok: false, tag: "truncated" };
    const rc = readU32Be(buf, pos);
    const l0 = readU32Be(buf, pos + 4);
    const l1 = readU32Be(buf, pos + 8);
    const l2 = readU32Be(buf, pos + 12);
    const l3 = readU32Be(buf, pos + 16);
    const l4 = readU32Be(buf, pos + 20);
    const s0 = pos + 24;
    const s1 = s0 + l0;
    const s2 = s1 + l1;
    const s3 = s2 + l2;
    const s4 = s3 + l3;
    const s5 = s4 + l4;
    if (s5 > bodyEnd) return { ok: false, tag: "truncated" };

    // Col 0
    if (s0 + 2 > s1) return { ok: false, tag: "truncated" };
    const dCnt = readU16Be(buf, s0);
    let dp = s0 + 2;
    const dictEntries = new Array(dCnt);
    for (let i = 0; i < dCnt; i++) {
      if (dp + 2 > s1) return { ok: false, tag: "truncated" };
      const sl = readU16Be(buf, dp);
      dp += 2;
      if (dp + sl > s1) return { ok: false, tag: "truncated" };
      try { dictEntries[i] = textDecoder.decode(buf.subarray(dp, dp + sl)); }
      catch { return { ok: false, tag: "badUtf8" }; }
      dp += sl;
    }
    if (dp + rc > s1) return { ok: false, tag: "truncated" };
    const regs = new Array(rc);
    for (let i = 0; i < rc; i++) {
      const id = buf[dp++];
      if (id >= dCnt) return { ok: false, tag: "badDictIdx" };
      regs[i] = dictEntries[id];
    }

    // Col 1
    const tss = new Array(rc);
    let tp = s1;
    if (rc > 0) {
      const r0 = decodeVarint(buf, tp, s2);
      if (!r0.ok) return r0;
      let cur = zigzagDecode(r0.value);
      tss[0] = cur;
      tp = r0.next;
      for (let i = 1; i < rc; i++) {
        const rd = decodeVarint(buf, tp, s2);
        if (!rd.ok) return rd;
        cur += zigzagDecode(rd.value);
        tss[i] = cur;
        tp = rd.next;
      }
    }

    // Col 2
    if (s2 + rc * 4 > s3) return { ok: false, tag: "truncated" };
    const amts = new Array(rc);
    for (let i = 0; i < rc; i++) amts[i] = readI32Be(buf, s2 + i * 4) / 100.0;

    // Col 3
    if (s3 + rc * 4 > s4) return { ok: false, tag: "truncated" };
    const lats = new Array(rc);
    for (let i = 0; i < rc; i++) lats[i] = readU32Be(buf, s3 + i * 4) / 1000.0;

    // Col 4
    const acts = [];
    let ap = s4;
    while (ap < s5) {
      if (ap + 2 > s5) return { ok: false, tag: "truncated" };
      const cnt = buf[ap++];
      const val = buf[ap++] !== 0;
      for (let k = 0; k < cnt; k++) acts.push(val);
    }
    if (acts.length !== rc) return { ok: false, tag: "truncated" };

    for (let i = 0; i < rc; i++) {
      rows.push({ region: regs[i], timestamp: tss[i], amount: amts[i], latency: lats[i], active: acts[i] });
    }
    pos = s5;
  }

  if (pos !== bodyEnd || rows.length !== totalRows) return { ok: false, tag: "truncated" };
  return { ok: true, value: rows };
}

function rowsEqual(a, b) {
  if (a.length !== b.length) return false;
  for (let i = 0; i < a.length; i++) {
    const x = a[i], y = b[i];
    if (x.region !== y.region || x.timestamp !== y.timestamp || x.amount !== y.amount || x.latency !== y.latency || x.active !== y.active) {
      return false;
    }
  }
  return true;
}

function runAnalytics(rows) {
  const groups = new Map();
  for (let i = 0; i < rows.length; i++) {
    const r = rows[i];
    let g = groups.get(r.region);
    if (!g) { g = []; groups.set(r.region, g); }
    g.push(r);
  }
  const keys = Array.from(groups.keys()).sort();
  const regLines = keys.map((k) => {
    const grp = groups.get(k);
    let amtSum = 0.0, latMin = Infinity, latMax = -Infinity, actCnt = 0;
    for (let i = 0; i < grp.length; i++) {
      amtSum += grp[i].amount;
      if (grp[i].latency < latMin) latMin = grp[i].latency;
      if (grp[i].latency > latMax) latMax = grp[i].latency;
      if (grp[i].active) actCnt++;
    }
    const amtMean = amtSum / grp.length;
    return `${k}:${grp.length}/${actCnt}/${amtSum.toFixed(2)}/${amtMean.toFixed(2)}/${latMin.toFixed(3)}..${latMax.toFixed(3)}`;
  });

  const hist = new Array(10).fill(0);
  const allLats = new Array(rows.length);
  let latSum = 0.0;
  let runCents = 0n;
  let runCheck = 0n;
  let runEnd = 0.0;
  for (let i = 0; i < rows.length; i++) {
    const lat = rows[i].latency;
    allLats[i] = lat;
    latSum += lat;
    if (lat >= 0.0 && lat < 200.0) {
      const bin = Math.min(9, Math.floor((lat / 200.0) * 10));
      hist[bin]++;
    }
    runCents += BigInt(Math.round(rows[i].amount * 100.0));
    if (i % 100 === 0) runCheck += runCents;
    runEnd += rows[i].amount;
  }
  allLats.sort((a, b) => a - b);
  const p50 = allLats[7500];
  const p95 = allLats[14250];
  const latMean = latSum / rows.length;
  return `hist=[${hist.join(",")}] latMean=${latMean.toFixed(3)} p50=${p50.toFixed(3)} p95=${p95.toFixed(3)} runEnd=${runEnd.toFixed(2)} runChk=${runCheck} regions=[${regLines.join(";")}]`;
}

const csv = buildCsv(15000);
const csvBytes = Buffer.byteLength(csv, "utf8");
let rowsLen = 0, colBytes = 0, crc = 0, losslessCount = 0, lastQuery = "";
let sampleBin = null;

for (let r = 0; r < 4; r++) {
  const parsed = parseCsv(csv);
  if (!parsed.ok) throw new Error(parsed.tag);
  const bin = encodeTable(parsed.value);
  sampleBin = bin;
  crc = crc32Range(bin, 0, bin.length - 4);
  colBytes = bin.length;
  const decoded = decodeTable(bin);
  if (!decoded.ok) throw new Error(decoded.tag);
  rowsLen = decoded.value.length;
  if (rowsEqual(decoded.value, parsed.value)) losslessCount++;
  lastQuery = runAnalytics(decoded.value);
}

const badMagic = sampleBin.slice();
badMagic[0] = 0x4e; badMagic[1] = 0x4f; badMagic[2] = 0x50; badMagic[3] = 0x45;
const trunc = sampleBin.subarray(0, 10);
const badCrc = sampleBin.slice();
badCrc[badCrc.length - 1] ^= 255;
const errs = [badMagic, trunc, badCrc].map((b) => { const r = decodeTable(b); return r.ok ? "ok" : r.tag; }).join(",");

console.log(`rows=${rowsLen} csvBytes=${csvBytes} colBytes=${colBytes} lossless=${losslessCount}/4 crc32=${crc} errs=${errs} ${lastQuery}`);
