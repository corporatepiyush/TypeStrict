// Idris linear types (`Once<T>`, `once`, `.take()` consumed once along every control branch)
// + ML-sealed abstract newtypes (`Abstract<Int, "OrderId">`, `newtype`)
// + Information-flow security (`Secret<string>`, `reveal`, `matches`)
// + Haskell `Do(function* () { ... })` over `IO`/`Result`/`STM` (`Ref`, `atomically`, `scoped`, `parallel`, `together`)
// + Typed effect services (`service<AuditLog, "audit">`, `provide`) + `validate`.
// Deterministic transactional clearinghouse over 8,000 orders across 4 concurrent `parallel` partitions.

import { Secret, secret } from "std/secrets";

type OrderId = Abstract<Int, "OrderId">;
const orderId = newtype<Int, "OrderId">("OrderId");

type RawOrder = {
  readonly id: OrderId;
  readonly account: Int;
  readonly amount: Int;
  readonly fee: Int;
  readonly sig: string;
};

type AuthCap = {
  readonly id: OrderId;
  readonly account: Int;
  readonly amount: Int;
  readonly fee: Int;
};

type ValErr =
  | { readonly tag: "badAccount" }
  | { readonly tag: "badAmount" }
  | { readonly tag: "badFee" }
  | { readonly tag: "feeExceedsAmount" };

type OrderDecision =
  | { readonly tag: "settled"; readonly id: OrderId; readonly account: Int; readonly net: Int; readonly fee: Int }
  | { readonly tag: "rejected"; readonly id: OrderId; readonly errCount: Int; readonly errMask: Int }
  | { readonly tag: "fraud"; readonly id: OrderId; readonly account: Int };

type AuditLog = {
  readonly recordSettled: (id: OrderId, net: Int, fee: Int) => IO<Unit, never, "task">;
  readonly recordRejected: (id: OrderId, errCount: Int) => IO<Unit, never, "task">;
  readonly recordFraud: (id: OrderId, account: Int) => IO<Unit, never, "task">;
};

const audit = service<AuditLog, "audit">("audit");

const MOD: Positive = 1000000007;

// Deterministic secret-keyed MAC computed inside `Secret<string>` so the raw key never leaks.
const masterKey = (acc: Int): Secret<string> =>
  acc === 0 ? secret("clearing-k0-alpha-91")
  : acc === 1 ? secret("clearing-k1-bravo-73")
  : acc === 2 ? secret("clearing-k2-charlie-59")
  : acc === 3 ? secret("clearing-k3-delta-43")
  : acc === 4 ? secret("clearing-k4-echo-37")
  : acc === 5 ? secret("clearing-k5-foxtrot-29")
  : acc === 6 ? secret("clearing-k6-golf-19")
  : secret("clearing-k7-hotel-13");

const mixHash = (h: Int, x: Int): Int => ((h * 131 + x + 17) % MOD);

// Iterative keyed MAC compression loop (240 rounds per signature, staying safely below 2^50).
const macRounds = (rounds: Int, h1: Int, h2: Int, salt: Int): Int =>
  rounds <= 0
    ? h1.xor(h2)
    : macRounds(
        rounds - 1,
        (h1 * 131 + h2.xor(salt + rounds * 17)) % MOD,
        (h2 * 73 + h1 + rounds * 29) % MOD,
        (salt + 19) % 65521,
      );

const deriveMac = (keyText: string, oid: Int, acc: Int, amt: Int, fee: Int): string => {
  const h0 = mixHash(keyText.length() * 997 + 5381, oid);
  const h1 = mixHash(h0, acc * 31 + amt);
  const h2 = mixHash(h1, fee * 73 + oid % 97);
  const tag1 = macRounds(1100, h1, h2, oid % 997);
  const tag2 = macRounds(550, tag1, h0, (acc + fee) % 997);
  return `mac-${tag1.show()}-${(tag2 % 9973).show()}`;
};

const checkAccount = (a: Int): Result<Int, ValErr> =>
  a >= 0 && a < 8 ? ok(a) : err({ tag: "badAccount" });

const checkAmount = (amt: Int): Result<Int, ValErr> =>
  amt >= 10 && amt <= 50000 ? ok(amt) : err({ tag: "badAmount" });

const checkFee = (fee: Int): Result<Int, ValErr> =>
  fee >= 1 && fee <= 500 ? ok(fee) : err({ tag: "badFee" });

const checkRatio = (amt: Int, fee: Int): Result<Int, ValErr> =>
  fee * 5 <= amt ? ok(amt - fee) : err({ tag: "feeExceedsAmount" });

// Result Do-block computing net settlement after reserve holdback.
const computeSettlement = (amt: Int, fee: Int): Result<Int, { readonly tag: "underflow" }> => Do(function* () {
  const gross = yield* (amt >= fee ? ok(amt - fee) : err({ tag: "underflow" }));
  const reserve = gross / 20;
  const net = yield* (gross >= reserve ? ok(gross - reserve) : err({ tag: "underflow" }));
  return net;
});

const errBit = (e: ValErr): Int => match(e, {
  badAccount: () => 1,
  badAmount: () => 2,
  badFee: () => 4,
  feeExceedsAmount: () => 8,
});

// Linear capability consumers: every path consumes `Once<AuthCap>` exactly once.
const spendRejected = (cap: Once<AuthCap>, errs: List<ValErr>): OrderDecision => {
  const token = cap.take();
  const mask = errs.fold(0, (acc, e) => acc.or(errBit(e)));
  return { tag: "rejected", id: token.id, errCount: errs.len(), errMask: mask };
};

const spendFraud = (cap: Once<AuthCap>): OrderDecision => {
  const token = cap.take();
  return { tag: "fraud", id: token.id, account: token.account };
};

const spendSettled = (cap: Once<AuthCap>, net: Int): OrderDecision => {
  const token = cap.take();
  return { tag: "settled", id: token.id, account: token.account, net, fee: token.fee };
};

// State-machine transition combining `validate`, `Secret.matches`, `Result` Do, and linear `Once<AuthCap>`.
const processOrderLinear = (raw: RawOrder, cap: Once<AuthCap>): OrderDecision => {
  const v = validate({
    account: checkAccount(raw.account),
    amount: checkAmount(raw.amount),
    fee: checkFee(raw.fee),
    ratio: checkRatio(raw.amount, raw.fee),
  });
  return match(v, {
    err: (e) => spendRejected(cap, e.error),
    ok: (valid) => {
      const oid = orderId.unwrap(raw.id);
      const expected = masterKey(valid.value.account).map((k) =>
        deriveMac(k, oid, valid.value.account, valid.value.amount, valid.value.fee),
      );
      return expected.matches(raw.sig)
        ? match(computeSettlement(valid.value.amount, valid.value.fee), {
            ok: (s) => spendSettled(cap, s.value),
            err: (_) => spendRejected(cap, list({ tag: "feeExceedsAmount" })),
          })
        : spendFraud(cap);
    },
  });
};

type Ledger = {
  readonly settledCount: Ref<Int>;
  readonly settledVolume: Ref<Int>;
  readonly feePool: Ref<Int>;
  readonly rejectedCount: Ref<Int>;
  readonly errTotal: Ref<Int>;
  readonly errMaskSum: Ref<Int>;
  readonly fraudCount: Ref<Int>;
  readonly checksumXor: Ref<Int>;
  readonly acct0: Ref<Int>;
  readonly acct1: Ref<Int>;
  readonly acct2: Ref<Int>;
  readonly acct3: Ref<Int>;
  readonly acct4: Ref<Int>;
  readonly acct5: Ref<Int>;
  readonly acct6: Ref<Int>;
  readonly acct7: Ref<Int>;
};

const creditAccountSTM = (ledger: Ledger, acc: Int, delta: Int): STM<Unit> =>
  acc === 0 ? ledger.acct0.update((v) => v + delta)
  : acc === 1 ? ledger.acct1.update((v) => v + delta)
  : acc === 2 ? ledger.acct2.update((v) => v + delta)
  : acc === 3 ? ledger.acct3.update((v) => v + delta)
  : acc === 4 ? ledger.acct4.update((v) => v + delta)
  : acc === 5 ? ledger.acct5.update((v) => v + delta)
  : acc === 6 ? ledger.acct6.update((v) => v + delta)
  : ledger.acct7.update((v) => v + delta);

const commitDecisionSTM = (ledger: Ledger, d: OrderDecision): STM<Unit> => Do(function* () {
  return yield* match(d, {
    settled: (s) => Do(function* () {
      const oid = orderId.unwrap(s.id);
      const prevCount = yield* ledger.settledCount.read();
      yield* ledger.settledCount.write(prevCount + 1);
      yield* ledger.settledVolume.update((v) => v + s.net);
      yield* ledger.feePool.update((f) => f + s.fee);
      yield* creditAccountSTM(ledger, s.account, s.net);
      yield* ledger.checksumXor.update((c) => c.xor(mixHash(oid * 17, s.net + s.account * 13)));
      return unit;
    }),
    rejected: (r) => Do(function* () {
      const oid = orderId.unwrap(r.id);
      yield* ledger.rejectedCount.update((n) => n + 1);
      yield* ledger.errTotal.update((n) => n + r.errCount);
      yield* ledger.errMaskSum.update((n) => n + r.errMask);
      yield* ledger.checksumXor.update((c) => c.xor(mixHash(oid * 23, r.errMask * 7 + r.errCount)));
      return unit;
    }),
    fraud: (f) => Do(function* () {
      const oid = orderId.unwrap(f.id);
      yield* ledger.fraudCount.update((n) => n + 1);
      yield* ledger.checksumXor.update((c) => c.xor(mixHash(oid * 29, f.account * 41 + 99)));
      return unit;
    }),
  });
});

const auditDecision = (d: OrderDecision): IO<Unit, never, Uses<"audit", AuditLog> | "task"> => Do(function* () {
  const log = yield* audit.use;
  return yield* match(d, {
    settled: (s) => log.recordSettled(s.id, s.net, s.fee),
    rejected: (r) => log.recordRejected(r.id, r.errCount),
    fraud: (f) => log.recordFraud(f.id, f.account),
  });
});

const makeOrder = (idx: Int): RawOrder => {
  const oid = idx + 1;
  const id = orderId.wrap(oid);
  const badAcc = idx % 41 === 0;
  const acc = badAcc ? 9 : (idx * 7 + 3) % 8;
  const badAmt = idx % 29 === 0;
  const amt = badAmt ? 5 : 50 + ((idx * 37 + 19) % 4000);
  const badFee = idx % 37 === 0;
  const fee = badFee ? 600 : 2 + ((idx * 13 + 5) % 40);
  const forged = idx % 17 === 0;
  const sig = forged
    ? `mac-forged-${oid.show()}`
    : masterKey(acc < 8 ? acc : 0).map((k) => deriveMac(k, oid, acc, amt, fee)).reveal("clearinghouse test order signer");
  return { id, account: acc, amount: amt, fee, sig };
};

type PartSummary = {
  readonly part: Int;
  readonly settled: Int;
  readonly rejected: Int;
  readonly fraud: Int;
  readonly minSettledId: Int;
  readonly maxSettledId: Int;
};

const runPartitionLoop = (
  ledger: Ledger,
  i: Int,
  end: Int,
  settled: Int,
  rejected: Int,
  fraud: Int,
  settledIds: List<OrderId>,
): IO<PartSummary, never, Uses<"audit", AuditLog> | "task"> =>
  i >= end
    ? pure({
        part: end / 2000 - 1,
        settled,
        rejected,
        fraud,
        minSettledId: match(settledIds.sortBy(orderId.order(intOrd)).get(0), {
          some: (x) => orderId.unwrap(x.value),
          none: () => 0,
        }),
        maxSettledId: match(settledIds.sortBy(orderId.order(intOrd)).last(), {
          some: (x) => orderId.unwrap(x.value),
          none: () => 0,
        }),
      })
    : Do(function* () {
        const raw = makeOrder(i);
        const cap = once<AuthCap>({ id: raw.id, account: raw.account, amount: raw.amount, fee: raw.fee });
        const dec = processOrderLinear(raw, cap);
        yield* atomically(commitDecisionSTM(ledger, dec));
        yield* auditDecision(dec);
        const nextSettled = match(dec, { settled: () => settled + 1, _: () => settled });
        const nextRejected = match(dec, { rejected: () => rejected + 1, _: () => rejected });
        const nextFraud = match(dec, { fraud: () => fraud + 1, _: () => fraud });
        const nextIds = match(dec, {
          settled: (s) => (i % 100 === 0 ? settledIds.append(s.id) : settledIds),
          _: () => settledIds,
        });
        return yield* runPartitionLoop(ledger, i + 1, end, nextSettled, nextRejected, nextFraud, nextIds);
      });

export const main: Main = Do(function* () {
  const ledger: Ledger = {
    settledCount: yield* atomically(ref(0)),
    settledVolume: yield* atomically(ref(0)),
    feePool: yield* atomically(ref(0)),
    rejectedCount: yield* atomically(ref(0)),
    errTotal: yield* atomically(ref(0)),
    errMaskSum: yield* atomically(ref(0)),
    fraudCount: yield* atomically(ref(0)),
    checksumXor: yield* atomically(ref(0)),
    acct0: yield* atomically(ref(0)),
    acct1: yield* atomically(ref(0)),
    acct2: yield* atomically(ref(0)),
    acct3: yield* atomically(ref(0)),
    acct4: yield* atomically(ref(0)),
    acct5: yield* atomically(ref(0)),
    acct6: yield* atomically(ref(0)),
    acct7: yield* atomically(ref(0)),
  };

  const auditEvents = yield* atomically(ref(0));
  const auditChecksum = yield* atomically(ref(0));

  const auditImpl: AuditLog = {
    recordSettled: (id, net, fee) => atomically(Do(function* () {
      yield* auditEvents.update((n) => n + 1);
      yield* auditChecksum.update((c) => c.xor(mixHash(orderId.unwrap(id), net + fee * 3)));
      return unit;
    })),
    recordRejected: (id, errCount) => atomically(Do(function* () {
      yield* auditEvents.update((n) => n + 1);
      yield* auditChecksum.update((c) => c.xor(mixHash(orderId.unwrap(id), errCount * 11 + 5)));
      return unit;
    })),
    recordFraud: (id, account) => atomically(Do(function* () {
      yield* auditEvents.update((n) => n + 1);
      yield* auditChecksum.update((c) => c.xor(mixHash(orderId.unwrap(id), account * 19 + 7)));
      return unit;
    })),
  };

  // Run 4 concurrent partitions of 2,000 orders each (8,000 total) inside a structured scope.
  const summaries = yield* audit.provide(
    auditImpl,
    scoped((scope) => Do(function* () {
      const workFiber = yield* scope.fork(
        parallel(list(0, 1, 2, 3), (p) =>
          runPartitionLoop(ledger, p * 2000, (p + 1) * 2000, 0, 0, 0, list<OrderId>()),
        ),
      );
      return yield* workFiber.join();
    })),
  );

  // Read ledger, account balances, and audit snapshots concurrently with `together`.
  const snap = yield* together({
    settled: atomically(ledger.settledCount.read()),
    volume: atomically(ledger.settledVolume.read()),
    fees: atomically(ledger.feePool.read()),
    rejected: atomically(ledger.rejectedCount.read()),
    errs: atomically(ledger.errTotal.read()),
    errMask: atomically(ledger.errMaskSum.read()),
    fraud: atomically(ledger.fraudCount.read()),
    ledgerXor: atomically(ledger.checksumXor.read()),
    audits: atomically(auditEvents.read()),
    auditXor: atomically(auditChecksum.read()),
    acctTotal: atomically(Do(function* () {
      const a0 = yield* ledger.acct0.read();
      const a1 = yield* ledger.acct1.read();
      const a2 = yield* ledger.acct2.read();
      const a3 = yield* ledger.acct3.read();
      const a4 = yield* ledger.acct4.read();
      const a5 = yield* ledger.acct5.read();
      const a6 = yield* ledger.acct6.read();
      const a7 = yield* ledger.acct7.read();
      return a0 + a1 + a2 + a3 + a4 + a5 + a6 + a7;
    })),
  });

  // Deterministic key-length audit via `Secret.map` + `reveal`.
  const keyAuditLen = range(0, 8).fold(0, (acc, k) =>
    acc + masterKey(k).map((s) => s.length()).reveal("master key length audit"),
  );

  const partLines = join(
    summaries.map((s) =>
      `p${s.part.show()}:s=${s.settled.show()},r=${s.rejected.show()},f=${s.fraud.show()},id=${s.minSettledId.show()}..${s.maxSettledId.show()}`,
    ),
    " ",
  );

  yield* print(
    `ledger settled=${snap.settled.show()} volume=${snap.volume.show()} acctTotal=${snap.acctTotal.show()} fees=${snap.fees.show()} rejected=${snap.rejected.show()} errs=${snap.errs.show()} mask=${snap.errMask.show()} fraud=${snap.fraud.show()}`,
  );
  yield* print(
    `audit events=${snap.audits.show()} ledgerXor=${snap.ledgerXor.show()} auditXor=${snap.auditXor.show()} keyLen=${keyAuditLen.show()}`,
  );
  yield* print(`parts ${partLines}`);
  return unit;
});
