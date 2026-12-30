// A do-block collects the errors of its steps into one union with no annotation, and
// `match` must then handle every one of them.
type Refused = { tag: "refused"; amount: Int };
const charge = (amount: Int): IO<Int, Refused> =>
  amount <= 100 ? pure(amount) : fail({ tag: "refused", amount });

const receipt = (amount: Int) => Do(function* () {
  const paid = yield* charge(amount);
  yield* writing("receipt.txt", (f) => f.write(paid.show()));
  return yield* reading("receipt.txt", (f) => f.readText());
});

const report = (amount: Int): IO<Unit, never, "console" | "fs"> => Do(function* () {
  const outcome = yield* receipt(amount).attempt();
  yield* match(outcome, {
    ok: (o) => print("receipt", o.value),
    err: (e) => match(e.error, {
      refused: (r) => print("refused", r.amount.show()),
      notFound: () => print("no file"),
      denied: () => print("denied"),
      io: (f) => print("broken", f.reason),
    }),
  });
  return unit;
});

export const main: Main = Do(function* () {
  yield* report(40);
  yield* report(400);
  return unit;
});
