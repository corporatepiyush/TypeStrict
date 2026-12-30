// Idris linear Once<T> + Secret<string> + ML-sealed Abstract newtype combined with
// Haskell Do(IO/Result/STM), typed effect Services (service/provide), parallel/together, and validate.
import { Secret, secret } from "std/secrets";

type AcctId = Abstract<Int, "AcctId297">;
const acctNew = newtype<Int, "AcctId297">("AcctId297");

type Audit = { readonly record: (delta: Int) => IO<Unit, never, "task"> };
const audit = service<Audit, "audit297">("audit297");

type AuthCap = { readonly id: AcctId; readonly amount: Between<1, 500> };

const checkAuth = (pin: Secret<string>, rawId: Int, rawAmt: Int): Result<{ readonly id: AcctId; readonly amt: Between<1, 500> }, List<string>> =>
  validate({
    pin: pin.matches("s3cr3t") ? ok<boolean, string>(true) : err("badPin"),
    id: rawId > 0 ? ok<AcctId, string>(acctNew.wrap(rawId)) : err("badId"),
    amt: match(between<1, 500>(rawAmt), {
      some: (s) => ok<Between<1, 500>, string>(s.value),
      none: () => err("badAmt"),
    }),
  }).map((v) => ({ id: v.id, amt: v.amt }));

const applyTransfer = (ledger: Ref<Int>, cap: Once<AuthCap>): IO<Int, never, "task" | Uses<"audit297", Audit>> => {
  const { id, amount } = cap.take();
  return Do(function* () {
    const svc = yield* audit.use;
    yield* atomically(ledger.update((bal) => bal + amount));
    yield* svc.record(amount);
    return acctNew.unwrap(id) + amount;
  });
};

const workflow = (ledger: Ref<Int>, pin: Secret<string>): IO<string, never, "task" | Uses<"audit297", Audit>> =>
  Do(function* () {
    const bad = checkAuth(pin, -1, 999);
    const badCount = match(bad, { ok: () => 0, err: (e) => e.error.len() });
    const batch = yield* parallel(range(1, 9), (i) =>
      match(checkAuth(pin, i, i * 10), {
        ok: (v) => applyTransfer(ledger, once<AuthCap>({ id: v.value.id, amount: v.value.amt })),
        err: () => pure(0),
      }),
    );
    const pair = yield* together({
      bal: atomically(ledger.read()),
      sumIds: pure(batch.sum()),
    });
    return `${badCount.show()} ${pair.bal.show()} ${pair.sumIds.show()}`;
  });

export const main: Main = Do(function* () {
  const ledger = yield* atomically(ref(100));
  const auditSum = yield* atomically(ref(0));
  const pin = secret("s3cr3t");
  const summary = yield* audit.provide(
    { record: (d) => atomically(auditSum.update((n) => n + d)) },
    workflow(ledger, pin),
  );
  const audited = yield* atomically(auditSum.read());
  yield* print(summary, audited.show(), pin.reveal("audit check").length().show());
  return unit;
});
