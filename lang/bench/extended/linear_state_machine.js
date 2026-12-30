// JavaScript twin for linear_state_machine:
// Deterministic transactional clearinghouse processing 8,000 orders across 4 partitions
// with linear capability tokens, applicative validation, constant-time secret MAC verification,
// ledger + per-account balances, and audit service recording.

const MOD = 1000000007;

const MASTER_KEYS = [
  "clearing-k0-alpha-91",
  "clearing-k1-bravo-73",
  "clearing-k2-charlie-59",
  "clearing-k3-delta-43",
  "clearing-k4-echo-37",
  "clearing-k5-foxtrot-29",
  "clearing-k6-golf-19",
  "clearing-k7-hotel-13",
];

const masterKey = (acc) => MASTER_KEYS[acc >= 0 && acc < 8 ? acc : 7];

const mixHash = (h, x) => (h * 131 + x + 17) % MOD;

const macRounds = (rounds, h1, h2, salt) => {
  for (let r = rounds; r > 0; r--) {
    const nh1 = (h1 * 131 + (h2 ^ (salt + r * 17))) % MOD;
    const nh2 = (h2 * 73 + h1 + r * 29) % MOD;
    h1 = nh1;
    h2 = nh2;
    salt = (salt + 19) % 65521;
  }
  return h1 ^ h2;
};

const deriveMac = (keyText, oid, acc, amt, fee) => {
  const h0 = mixHash(keyText.length * 997 + 5381, oid);
  const h1 = mixHash(h0, acc * 31 + amt);
  const h2 = mixHash(h1, fee * 73 + (oid % 97));
  const tag1 = macRounds(1100, h1, h2, oid % 997);
  const tag2 = macRounds(550, tag1, h0, (acc + fee) % 997);
  return `mac-${tag1}-${tag2 % 9973}`;
};

const constantTimeMatches = (a, b) => {
  const len = Math.max(a.length, b.length);
  let diff = a.length ^ b.length;
  for (let i = 0; i < len; i++) {
    diff |= (a.charCodeAt(i) || 0) ^ (b.charCodeAt(i) || 0);
  }
  return diff === 0;
};

const makeOrder = (idx) => {
  const oid = idx + 1;
  const badAcc = idx % 41 === 0;
  const acc = badAcc ? 9 : (idx * 7 + 3) % 8;
  const badAmt = idx % 29 === 0;
  const amt = badAmt ? 5 : 50 + ((idx * 37 + 19) % 4000);
  const badFee = idx % 37 === 0;
  const fee = badFee ? 600 : 2 + ((idx * 13 + 5) % 40);
  const forged = idx % 17 === 0;
  const sig = forged
    ? `mac-forged-${oid}`
    : deriveMac(masterKey(acc < 8 ? acc : 0), oid, acc, amt, fee);
  return { id: oid, account: acc, amount: amt, fee, sig };
};

const validateOrder = (raw) => {
  let errCount = 0;
  let errMask = 0;
  if (!(raw.account >= 0 && raw.account < 8)) { errCount++; errMask |= 1; }
  if (!(raw.amount >= 10 && raw.amount <= 50000)) { errCount++; errMask |= 2; }
  if (!(raw.fee >= 1 && raw.fee <= 500)) { errCount++; errMask |= 4; }
  if (!(raw.fee * 5 <= raw.amount)) { errCount++; errMask |= 8; }
  return { ok: errCount === 0, errCount, errMask };
};

const ledger = {
  settledCount: 0,
  settledVolume: 0,
  feePool: 0,
  rejectedCount: 0,
  errTotal: 0,
  errMaskSum: 0,
  fraudCount: 0,
  checksumXor: 0,
  accts: [0, 0, 0, 0, 0, 0, 0, 0],
};

let auditEvents = 0;
let auditChecksum = 0;

const processPartition = (part) => {
  const start = part * 2000;
  const end = (part + 1) * 2000;
  let settled = 0;
  let rejected = 0;
  let fraud = 0;
  const settledIds = [];

  for (let i = start; i < end; i++) {
    const raw = makeOrder(i);
    // Linear one-shot capability token
    let spent = false;
    const takeCap = () => {
      if (spent) throw new Error("linear cap reused");
      spent = true;
      return raw;
    };

    const val = validateOrder(raw);
    let dec;
    if (!val.ok) {
      const tok = takeCap();
      dec = { tag: "rejected", id: tok.id, errCount: val.errCount, errMask: val.errMask };
    } else {
      const expected = deriveMac(masterKey(raw.account), raw.id, raw.account, raw.amount, raw.fee);
      if (!constantTimeMatches(expected, raw.sig)) {
        const tok = takeCap();
        dec = { tag: "fraud", id: tok.id, account: tok.account };
      } else {
        const gross = raw.amount - raw.fee;
        const reserve = Math.trunc(gross / 20);
        const net = gross - reserve;
        const tok = takeCap();
        dec = { tag: "settled", id: tok.id, account: tok.account, net, fee: tok.fee };
      }
    }

    if (dec.tag === "settled") {
      ledger.settledCount++;
      ledger.settledVolume += dec.net;
      ledger.feePool += dec.fee;
      ledger.accts[dec.account] += dec.net;
      ledger.checksumXor ^= mixHash(dec.id * 17, dec.net + dec.account * 13);
      auditEvents++;
      auditChecksum ^= mixHash(dec.id, dec.net + dec.fee * 3);
      settled++;
      if (i % 100 === 0) settledIds.push(dec.id);
    } else if (dec.tag === "rejected") {
      ledger.rejectedCount++;
      ledger.errTotal += dec.errCount;
      ledger.errMaskSum += dec.errMask;
      ledger.checksumXor ^= mixHash(dec.id * 23, dec.errMask * 7 + dec.errCount);
      auditEvents++;
      auditChecksum ^= mixHash(dec.id, dec.errCount * 11 + 5);
      rejected++;
    } else {
      ledger.fraudCount++;
      ledger.checksumXor ^= mixHash(dec.id * 29, dec.account * 41 + 99);
      auditEvents++;
      auditChecksum ^= mixHash(dec.id, dec.account * 19 + 7);
      fraud++;
    }
  }

  settledIds.sort((a, b) => a - b);
  return {
    part,
    settled,
    rejected,
    fraud,
    minSettledId: settledIds.length > 0 ? settledIds[0] : 0,
    maxSettledId: settledIds.length > 0 ? settledIds[settledIds.length - 1] : 0,
  };
};

const summaries = [0, 1, 2, 3].map(processPartition);
const acctTotal = ledger.accts.reduce((a, b) => a + b, 0);
const keyAuditLen = MASTER_KEYS.reduce((acc, k) => acc + k.length, 0);

const partLines = summaries
  .map((s) => `p${s.part}:s=${s.settled},r=${s.rejected},f=${s.fraud},id=${s.minSettledId}..${s.maxSettledId}`)
  .join(" ");

console.log(
  `ledger settled=${ledger.settledCount} volume=${ledger.settledVolume} acctTotal=${acctTotal} fees=${ledger.feePool} rejected=${ledger.rejectedCount} errs=${ledger.errTotal} mask=${ledger.errMaskSum} fraud=${ledger.fraudCount}`,
);
console.log(
  `audit events=${auditEvents} ledgerXor=${ledger.checksumXor} auditXor=${auditChecksum} keyLen=${keyAuditLen}`,
);
console.log(`parts ${partLines}`);
