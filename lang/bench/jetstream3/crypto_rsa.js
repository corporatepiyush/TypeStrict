// JetStream 3.0: Octane/crypto (Node twin — Tom Wu's jsbn base-2^28 BigInteger,
// Montgomery reduction, sliding-window modPow, Arcfour PRNG, PKCS#1 v1.5 RSA encrypt & CRT decrypt).
"use strict";

const BI_DB = 28;
const BI_DM = (1 << BI_DB) - 1;
const BI_DV = 1 << BI_DB;
const BI_FP = 52;
const BI_FV = Math.pow(2, BI_FP);
const BI_F1 = BI_FP - BI_DB;
const BI_F2 = 2 * BI_DB - BI_FP;

function BigInteger(a, b) {
  this.array = [];
  this.t = 0;
  this.s = 0;
  if (a != null) {
    if (b === 16) this.fromHex(a);
    else this.fromBytes(a);
  }
}

function nbi() { return new BigInteger(null); }

function am3(i, x, w, j, c, n) {
  const thisArr = this.array;
  const wArr = w.array;
  const xl = x & 0x3fff;
  const xh = x >> 14;
  while (--n >= 0) {
    const l0 = thisArr[i] & 0x3fff;
    const h = thisArr[i++] >> 14;
    const m = xh * l0 + h * xl;
    const l = xl * l0 + ((m & 0x3fff) << 14) + wArr[j] + c;
    c = (l >> 28) + (m >> 14) + xh * h;
    wArr[j++] = l & 0xfffffff;
  }
  return c;
}

BigInteger.prototype.am = am3;

function nbits(x) {
  let r = 1, t;
  if ((t = x >>> 16) !== 0) { x = t; r += 16; }
  if ((t = x >> 8) !== 0) { x = t; r += 8; }
  if ((t = x >> 4) !== 0) { x = t; r += 4; }
  if ((t = x >> 2) !== 0) { x = t; r += 2; }
  if ((t = x >> 1) !== 0) { x = t; r += 1; }
  return r;
}

function hexVal(ch) {
  if (ch >= 48 && ch <= 57) return ch - 48;
  if (ch >= 97 && ch <= 102) return ch - 87;
  if (ch >= 65 && ch <= 70) return ch - 55;
  return -1;
}

BigInteger.prototype.clamp = function () {
  const c = this.s & BI_DM;
  while (this.t > 0 && this.array[this.t - 1] === c) --this.t;
};

BigInteger.prototype.copyTo = function (r) {
  for (let i = this.t - 1; i >= 0; --i) r.array[i] = this.array[i];
  r.t = this.t;
  r.s = this.s;
};

BigInteger.prototype.fromInt = function (x) {
  this.t = 1;
  this.s = x < 0 ? -1 : 0;
  if (x > 0) this.array[0] = x;
  else if (x < -1) this.array[0] = x + BI_DV;
  else this.t = 0;
};

function nbv(i) { const r = nbi(); r.fromInt(i); return r; }

BigInteger.prototype.fromHex = function (s) {
  this.t = 0;
  this.s = 0;
  let sh = 0;
  for (let i = s.length - 1; i >= 0; --i) {
    const x = hexVal(s.charCodeAt(i));
    if (x < 0) continue;
    if (sh === 0) this.array[this.t++] = x;
    else this.array[this.t - 1] |= x << sh;
    sh += 4;
    if (sh >= BI_DB) sh -= BI_DB;
  }
  this.clamp();
};

BigInteger.prototype.fromBytes = function (ba) {
  this.t = 0;
  this.s = 0;
  let sh = 0;
  for (let i = ba.length - 1; i >= 0; --i) {
    const x = ba[i] & 0xff;
    if (sh === 0) {
      this.array[this.t++] = x;
    } else if (sh + 8 > BI_DB) {
      this.array[this.t - 1] |= (x & ((1 << (BI_DB - sh)) - 1)) << sh;
      this.array[this.t++] = x >> (BI_DB - sh);
    } else {
      this.array[this.t - 1] |= x << sh;
    }
    sh += 8;
    if (sh >= BI_DB) sh -= BI_DB;
  }
  this.clamp();
};

const HEX_CHARS = "0123456789abcdef";

BigInteger.prototype.toHex = function () {
  let out = "";
  let started = false;
  for (let i = this.t - 1; i >= 0; --i) {
    const limb = this.array[i];
    for (let k = 6; k >= 0; --k) {
      const nib = (limb >> (k * 4)) & 0xf;
      if (nib > 0) started = true;
      if (started) out += HEX_CHARS[nib];
    }
  }
  return started ? out : "0";
};

BigInteger.prototype.bitLength = function () {
  if (this.t <= 0) return 0;
  return BI_DB * (this.t - 1) + nbits(this.array[this.t - 1] ^ (this.s & BI_DM));
};

BigInteger.prototype.toBytes = function () {
  const bl = this.bitLength();
  if (bl === 0) return Buffer.alloc(0);
  const nb = (bl + 7) >> 3;
  const out = Buffer.alloc(nb);
  for (let idx = 0; idx < nb; idx++) {
    const bitPos = (nb - 1 - idx) * 8;
    const li = Math.floor(bitPos / 28);
    const bo = bitPos % 28;
    let v = this.array[li] >> bo;
    if (bo > 20 && li + 1 < this.t) v |= this.array[li + 1] << (28 - bo);
    out[idx] = v & 0xff;
  }
  return out;
};

BigInteger.prototype.isEven = function () {
  return ((this.t > 0 ? this.array[0] & 1 : this.s) === 0);
};

BigInteger.prototype.compareTo = function (a) {
  let r = this.s - a.s;
  if (r !== 0) return r;
  let i = this.t;
  r = i - a.t;
  if (r !== 0) return r;
  while (--i >= 0) if ((r = this.array[i] - a.array[i]) !== 0) return r;
  return 0;
};

BigInteger.prototype.negate = function () { const r = nbi(); BigInteger.ZERO.subTo(this, r); return r; };
BigInteger.prototype.abs = function () { return this.s < 0 ? this.negate() : this; };

BigInteger.prototype.dlShiftTo = function (n, r) {
  for (let i = this.t - 1; i >= 0; --i) r.array[i + n] = this.array[i];
  for (let i = n - 1; i >= 0; --i) r.array[i] = 0;
  r.t = this.t + n;
  r.s = this.s;
};

BigInteger.prototype.drShiftTo = function (n, r) {
  for (let i = n; i < this.t; ++i) r.array[i - n] = this.array[i];
  r.t = Math.max(this.t - n, 0);
  r.s = this.s;
};

BigInteger.prototype.lShiftTo = function (n, r) {
  const bs = n % BI_DB;
  const cbs = BI_DB - bs;
  const bm = (1 << cbs) - 1;
  const ds = Math.floor(n / BI_DB);
  let c = (this.s << bs) & BI_DM;
  for (let i = this.t - 1; i >= 0; --i) {
    r.array[i + ds + 1] = (this.array[i] >> cbs) | c;
    c = (this.array[i] & bm) << bs;
  }
  for (let i = ds - 1; i >= 0; --i) r.array[i] = 0;
  r.array[ds] = c;
  r.t = this.t + ds + 1;
  r.s = this.s;
  r.clamp();
};

BigInteger.prototype.rShiftTo = function (n, r) {
  r.s = this.s;
  const ds = Math.floor(n / BI_DB);
  if (ds >= this.t) { r.t = 0; return; }
  const bs = n % BI_DB;
  const cbs = BI_DB - bs;
  const bm = (1 << bs) - 1;
  r.array[0] = this.array[ds] >> bs;
  for (let i = ds + 1; i < this.t; ++i) {
    r.array[i - ds - 1] |= (this.array[i] & bm) << cbs;
    r.array[i - ds] = this.array[i] >> bs;
  }
  if (bs > 0) r.array[this.t - ds - 1] |= (this.s & bm) << cbs;
  r.t = this.t - ds;
  r.clamp();
};

BigInteger.prototype.addTo = function (a, r) {
  let i = 0, c = 0;
  const m = Math.min(a.t, this.t);
  while (i < m) {
    c += this.array[i] + a.array[i];
    r.array[i++] = c & BI_DM;
    c >>= BI_DB;
  }
  if (a.t < this.t) {
    c += a.s;
    while (i < this.t) {
      c += this.array[i];
      r.array[i++] = c & BI_DM;
      c >>= BI_DB;
    }
    c += this.s;
  } else {
    c += this.s;
    while (i < a.t) {
      c += a.array[i];
      r.array[i++] = c & BI_DM;
      c >>= BI_DB;
    }
    c += a.s;
  }
  r.s = c < 0 ? -1 : 0;
  if (c > 0) r.array[i++] = c;
  else if (c < -1) r.array[i++] = BI_DV + c;
  r.t = i;
  r.clamp();
};

BigInteger.prototype.subTo = function (a, r) {
  let i = 0, c = 0;
  const m = Math.min(a.t, this.t);
  while (i < m) {
    c += this.array[i] - a.array[i];
    r.array[i++] = c & BI_DM;
    c >>= BI_DB;
  }
  if (a.t < this.t) {
    c -= a.s;
    while (i < this.t) {
      c += this.array[i];
      r.array[i++] = c & BI_DM;
      c >>= BI_DB;
    }
    c += this.s;
  } else {
    c += this.s;
    while (i < a.t) {
      c -= a.array[i];
      r.array[i++] = c & BI_DM;
      c >>= BI_DB;
    }
    c -= a.s;
  }
  r.s = c < 0 ? -1 : 0;
  if (c < -1) r.array[i++] = BI_DV + c;
  else if (c > 0) r.array[i++] = c;
  r.t = i;
  r.clamp();
};

BigInteger.prototype.add = function (a) { const r = nbi(); this.addTo(a, r); return r; };
BigInteger.prototype.subtract = function (a) { const r = nbi(); this.subTo(a, r); return r; };

BigInteger.prototype.multiplyTo = function (a, r) {
  const x = this.abs(), y = a.abs();
  let i = x.t;
  r.t = i + y.t;
  while (--i >= 0) r.array[i] = 0;
  for (i = 0; i < y.t; ++i) r.array[i + x.t] = x.am(0, y.array[i], r, i, 0, x.t);
  r.s = 0;
  r.clamp();
  if (this.s !== a.s) BigInteger.ZERO.subTo(r, r);
};

BigInteger.prototype.multiply = function (a) { const r = nbi(); this.multiplyTo(a, r); return r; };

BigInteger.prototype.squareTo = function (r) {
  const x = this.abs();
  let i = r.t = 2 * x.t;
  while (--i >= 0) r.array[i] = 0;
  for (i = 0; i < x.t - 1; ++i) {
    const c = x.am(i, x.array[i], r, 2 * i, 0, 1);
    if ((r.array[i + x.t] += x.am(i + 1, 2 * x.array[i], r, 2 * i + 1, c, x.t - i - 1)) >= BI_DV) {
      r.array[i + x.t] -= BI_DV;
      r.array[i + x.t + 1] = 1;
    }
  }
  if (r.t > 0) r.array[r.t - 1] += x.am(i, x.array[i], r, 2 * i, 0, 1);
  r.s = 0;
  r.clamp();
};

BigInteger.prototype.divRemTo = function (m, q, r) {
  const pm = m.abs();
  if (pm.t <= 0) return;
  const pt = this.abs();
  if (pt.t < pm.t) {
    if (q != null) q.fromInt(0);
    if (r != null) this.copyTo(r);
    return;
  }
  if (r == null) r = nbi();
  const y = nbi();
  const ts = this.s, ms = m.s;
  const nsh = BI_DB - nbits(pm.array[pm.t - 1]);
  if (nsh > 0) { pm.lShiftTo(nsh, y); pt.lShiftTo(nsh, r); }
  else { pm.copyTo(y); pt.copyTo(r); }
  const ys = y.t;
  const y0 = y.array[ys - 1];
  if (y0 === 0) return;
  const yt = y0 * (1 << BI_F1) + (ys > 1 ? y.array[ys - 2] >> BI_F2 : 0);
  const d1 = BI_FV / yt, d2 = (1 << BI_F1) / yt, e = 1 << BI_F2;
  let i = r.t, j = i - ys;
  const t = q == null ? nbi() : q;
  y.dlShiftTo(j, t);
  if (r.compareTo(t) >= 0) {
    r.array[r.t++] = 1;
    r.subTo(t, r);
  }
  BigInteger.ONE.dlShiftTo(ys, t);
  t.subTo(y, y);
  while (y.t < ys) y.array[y.t++] = 0;
  while (--j >= 0) {
    let qd = r.array[--i] === y0 ? BI_DM : Math.floor(r.array[i] * d1 + (r.array[i - 1] + e) * d2);
    if ((r.array[i] += y.am(0, qd, r, j, 0, ys)) < qd) {
      y.dlShiftTo(j, t);
      r.subTo(t, r);
      while (r.array[i] < --qd) r.subTo(t, r);
    }
  }
  if (q != null) {
    r.drShiftTo(ys, q);
    if (ts !== ms) BigInteger.ZERO.subTo(q, q);
  }
  r.t = ys;
  r.clamp();
  if (nsh > 0) r.rShiftTo(nsh, r);
  if (ts < 0) BigInteger.ZERO.subTo(r, r);
};

BigInteger.prototype.mod = function (a) {
  const r = nbi();
  this.abs().divRemTo(a, null, r);
  if (this.s < 0 && r.compareTo(BigInteger.ZERO) > 0) a.subTo(r, r);
  return r;
};

BigInteger.prototype.invDigit = function () {
  if (this.t < 1) return 0;
  const x = this.array[0];
  if ((x & 1) === 0) return 0;
  let y = x & 3;
  y = (y * (2 - (x & 0xf) * y)) & 0xf;
  y = (y * (2 - (x & 0xff) * y)) & 0xff;
  y = (y * (2 - (((x & 0xffff) * y) & 0xffff))) & 0xffff;
  y = (y * (2 - (x * y) % BI_DV)) % BI_DV;
  return y > 0 ? BI_DV - y : -y;
};

function Montgomery(m) {
  this.m = m;
  this.mp = m.invDigit();
  this.mpl = this.mp & 0x7fff;
  this.mph = this.mp >> 15;
  this.um = (1 << (BI_DB - 15)) - 1;
  this.mt2 = 2 * m.t;
}
Montgomery.prototype.convert = function (x) {
  const r = nbi();
  x.abs().dlShiftTo(this.m.t, r);
  r.divRemTo(this.m, null, r);
  if (x.s < 0 && r.compareTo(BigInteger.ZERO) > 0) this.m.subTo(r, r);
  return r;
};
Montgomery.prototype.revert = function (x) {
  const r = nbi();
  x.copyTo(r);
  this.reduce(r);
  return r;
};
Montgomery.prototype.reduce = function (x) {
  while (x.t <= this.mt2) x.array[x.t++] = 0;
  for (let i = 0; i < this.m.t; ++i) {
    let j = x.array[i] & 0x7fff;
    const u0 = (j * this.mpl + (((j * this.mph + (x.array[i] >> 15) * this.mpl) & this.um) << 15)) & BI_DM;
    j = i + this.m.t;
    x.array[j] += this.m.am(0, u0, x, i, 0, this.m.t);
    while (x.array[j] >= BI_DV) { x.array[j] -= BI_DV; x.array[++j]++; }
  }
  x.clamp();
  x.drShiftTo(this.m.t, x);
  if (x.compareTo(this.m) >= 0) x.subTo(this.m, x);
};
Montgomery.prototype.sqrTo = function (x, r) { x.squareTo(r); this.reduce(r); };
Montgomery.prototype.mulTo = function (x, y, r) { x.multiplyTo(y, r); this.reduce(r); };

BigInteger.prototype.modPowInt = function (e, m) {
  const z = new Montgomery(m);
  let r = nbi(), r2 = nbi();
  const g = z.convert(this);
  let i = nbits(e) - 1;
  g.copyTo(r);
  while (--i >= 0) {
    z.sqrTo(r, r2);
    if ((e & (1 << i)) > 0) z.mulTo(r2, g, r);
    else { const t = r; r = r2; r2 = t; }
  }
  return z.revert(r);
};

BigInteger.prototype.modPow = function (e, m) {
  const bits = e.bitLength();
  if (bits <= 0) return nbv(1);
  const k = bits < 18 ? 1 : bits < 48 ? 3 : bits < 144 ? 4 : bits < 768 ? 5 : 6;
  const z = new Montgomery(m);
  const g = [];
  const k1 = k - 1, km = (1 << k) - 1;
  g[1] = z.convert(this);
  if (k > 1) {
    const g2 = nbi();
    z.sqrTo(g[1], g2);
    for (let n = 3; n <= km; n += 2) {
      g[n] = nbi();
      z.mulTo(g2, g[n - 2], g[n]);
    }
  }
  let j = e.t - 1, is1 = true;
  let r = nbv(1), r2 = nbi();
  let i = nbits(e.array[j]) - 1;
  while (j >= 0) {
    let w;
    if (i >= k1) w = (e.array[j] >> (i - k1)) & km;
    else {
      w = (e.array[j] & ((1 << (i + 1)) - 1)) << (k1 - i);
      if (j > 0) w |= e.array[j - 1] >> (BI_DB + i - k1);
    }
    let n = k;
    while ((w & 1) === 0) { w >>= 1; --n; }
    if ((i -= n) < 0) { i += BI_DB; --j; }
    if (is1) { g[w].copyTo(r); is1 = false; }
    else {
      while (n > 1) { z.sqrTo(r, r2); z.sqrTo(r2, r); n -= 2; }
      if (n > 0) z.sqrTo(r, r2);
      else { const t = r; r = r2; r2 = t; }
      z.mulTo(r2, g[w], r);
    }
    while (j >= 0 && (e.array[j] & (1 << i)) === 0) {
      z.sqrTo(r, r2);
      const t = r; r = r2; r2 = t;
      if (--i < 0) { i = BI_DB - 1; --j; }
    }
  }
  return z.revert(r);
};

BigInteger.ZERO = nbv(0);
BigInteger.ONE = nbv(1);

// ---- Arcfour (RC4) PRNG with deterministic pool ----
function Arcfour(pool) {
  this.S = new Array(256);
  for (let i = 0; i < 256; i++) this.S[i] = i;
  let j = 0;
  for (let i = 0; i < 256; i++) {
    j = (j + this.S[i] + pool[i % pool.length]) & 255;
    const t = this.S[i]; this.S[i] = this.S[j]; this.S[j] = t;
  }
  this.i = 0;
  this.j = 0;
}
Arcfour.prototype.next = function () {
  this.i = (this.i + 1) & 255;
  this.j = (this.j + this.S[this.i]) & 255;
  const t = this.S[this.i];
  this.S[this.i] = this.S[this.j];
  this.S[this.j] = t;
  return this.S[(t + this.S[this.i]) & 255];
};
Arcfour.prototype.nextNonZero = function () {
  let b = 0;
  while (b === 0) b = this.next();
  return b;
};

function makeInitialRng() {
  const pool = new Array(256).fill(0);
  let st = 0x12345678;
  for (let i = 0; i < 256; i += 2) {
    st = (Math.imul(st, 1664525) + 1013904223) >>> 0;
    pool[i] = (st >>> 16) & 255;
    pool[i + 1] = (st >>> 8) & 255;
  }
  const seed = 1122926989487;
  const seedLo = seed >>> 0;
  for (let k = 0; k < 2; k++) {
    const off = k * 4;
    pool[off] ^= seedLo & 255;
    pool[off + 1] ^= (seedLo >>> 8) & 255;
    pool[off + 2] ^= (seedLo >>> 16) & 255;
    pool[off + 3] ^= (seedLo >>> 24) & 255;
  }
  return new Arcfour(pool);
}

function pkcs1Pad2(msg, nBytes, rng) {
  const ba = Buffer.alloc(nBytes);
  let n = nBytes;
  for (let i = msg.length - 1; i >= 0; i--) ba[--n] = msg[i];
  ba[--n] = 0;
  while (n > 2) ba[--n] = rng.nextNonZero();
  ba[--n] = 2;
  ba[--n] = 0;
  return new BigInteger(ba);
}

function pkcs1Unpad2(d, nBytes) {
  const b = d.toBytes();
  if (b.length !== nBytes - 1 || b[0] !== 2) return null;
  let i = 1;
  while (i < b.length && b[i] !== 0) i++;
  if (i >= b.length) return null;
  return b.subarray(i + 1);
}

const nHex = "a5261939975948bb7a58dffe5ff54e65f0498f9175f5a09288810b8975871e99af3b5dd94057b0fc07535f5f97444504fa35169d461d0d30cf0192e307727c065168c788771c561a9400fb49175e9e6aa4e23fe11af69e9412dd23b0cb6684c4c2429bce139e848ab26d0829073351f4acd36074eafd036a5eb83359d2a698d3";
const pHex = "d090ce58a92c75233a6486cb0a9209bf3583b64f540c76f5294bb97d285eed33aec220bde14b2417951178ac152ceab6da7090905b478195498b352048f15e7d";
const qHex = "cab575dc652bb66df15a0359609d51d1db184750c00c6698b90ef3465c99655103edbf0d54c56aec0ce3c4d22592338092a126a0cc49f65a4a30d222b411e58f";
const dmp1Hex = "1a24bca8e273df2f0e47c199bbf678604e7df7215480c77c8db39f49b000ce2cf7500038acfff5433b7d582a01f1826e6f4d42e1c57f5e1fef7b12aabc59fd25";
const dmq1Hex = "3d06982efbbe47339e1f6d36b1216b8a741d410b0c662f54f7118b27b9a4ec9d914337eb39841d8666f3034408cf94f5b62f11c402fc994fe15a05493150d9fd";
const coeffHex = "3a3e731acd8960b7ff9eb81a7ff93bd1cfa74cbd56987db58b4594fb09c09084db1734c8143f98b602b981aaa9243ca28deb69b5b280ee8dcee0fd2625e53250";

const rsaKey = {
  n: new BigInteger(nHex, 16),
  e: 0x10001,
  p: new BigInteger(pHex, 16),
  q: new BigInteger(qHex, 16),
  dmp1: new BigInteger(dmp1Hex, 16),
  dmq1: new BigInteger(dmq1Hex, 16),
  coeff: new BigInteger(coeffHex, 16),
};
rsaKey.nBytes = (rsaKey.n.bitLength() + 7) >> 3;

function rsaEncrypt(key, msg, rng) {
  const m = pkcs1Pad2(msg, key.nBytes, rng);
  const c = m.modPowInt(key.e, key.n);
  const h = c.toHex();
  return (h.length & 1) === 0 ? h : "0" + h;
}

function rsaDecrypt(key, cipherHex) {
  const c = new BigInteger(cipherHex, 16);
  let xp = c.mod(key.p).modPow(key.dmp1, key.p);
  const xq = c.mod(key.q).modPow(key.dmq1, key.q);
  while (xp.compareTo(xq) < 0) xp = xp.add(key.p);
  const m = xp.subtract(xq).multiply(key.coeff).mod(key.p).multiply(key.q).add(xq);
  return pkcs1Unpad2(m, key.nBytes);
}

const plainBytes = Buffer.from(
  "The quick brown fox jumped over the extremely lazy frog! " +
  "Now is the time for all good men to come to the party.",
  "utf8",
);

const rng = makeInitialRng();
let matched = 0;
let firstPrefix = "";
let lastPrefix = "";

for (let iter = 0; iter < 30; iter++) {
  const hex = rsaEncrypt(rsaKey, plainBytes, rng);
  const dec = rsaDecrypt(rsaKey, hex);
  if (dec != null && dec.equals(plainBytes)) matched++;
  const prefix = hex.slice(0, 32);
  if (iter === 0) firstPrefix = prefix;
  lastPrefix = prefix;
}

console.log(firstPrefix, lastPrefix, matched, matched === 30);
