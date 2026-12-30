// Regression test: passing non-arrow function values (declarations and bindings)
// to Result.mapError, IO.mapError, and IO.recover.
type Low = { tag: "low"; msg: string };
type High = { tag: "high"; label: string };

const liftErr = (e: Low): High =>
  match(e, { low: (l) => ({ tag: "high", label: "wrapped:" + l.msg }) });

const recoverHigh = (e: High): IO<Int, never> =>
  match(e, { high: (h) => pure(h.label.length()) });

const showRes = (r: Result<Int, High>): string =>
  match(r, {
    ok: (o) => "ok:" + o.value.show(),
    err: (e) => match(e.error, { high: (h) => "err:" + h.label }),
  });

const r1: Result<Int, Low> = err<Low>({ tag: "low", msg: "bad" });
const r2: Result<Int, High> = r1.mapError(liftErr);
const r3: Result<Int, Low> = ok<Int>(7);
const r4: Result<Int, High> = r3.mapError(liftErr);
const io1: IO<Int, never> = fail<Low>({ tag: "low", msg: "boom" })
  .mapError(liftErr)
  .recover(recoverHigh);

export const main: Main = io1.andThen((n) =>
  print(showRes(r2), showRes(r4), n.show())
);
