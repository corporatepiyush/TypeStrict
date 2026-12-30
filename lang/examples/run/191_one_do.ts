// One notation: what a block's steps are, or what is expected of it, says which kind it is.
type Fault = { tag: "odd" };
const halve = (n: Int): Result<Int, Fault> => n % 2 === 0 ? ok(n / 2) : err({ tag: "odd" });
const quarter = (n: Int): Result<Int, Fault> => Do(function* () {
  const half = yield* halve(n);
  return yield* halve(half + 0);
});
// only `Result` steps, and an `IO` expected: an `IO`
const lifted = (n: Int): IO<Int, Fault> => Do(function* () {
  return yield* halve(n);
});
const both_ = (a: Option<Int>, b: Option<Int>): Option<Int> => Do(function* () {
  const x = yield* a;
  const y = yield* b;
  return x + y;
});
const constant: IO<Int> = Do(function* () {
  return 41 + 1;
});
const show = (r: Result<Int, Fault>): string => match(r, { ok: (v) => v.value.show(), err: () => "odd" });

export const main: Main = Do(function* () {
  const result = yield* constant; // `result`, `option` and `io` are ordinary names now
  const option = yield* lifted(result).attempt();
  const io = both_(some(result), some(1)).orElse(0);
  const nested = yield* Do(function* () {
    const inner = yield* pure(io + result);
    return inner * 2;
  });
  const cell = yield* atomically(ref(1));
  const bumped = yield* atomically(Do(function* () {
    const held = yield* cell.read();
    yield* cell.write(held + nested);
    return yield* cell.read();
  }));
  // text that looks like a block is still text: Do(function* () {})
  yield* print("Do(function* () {})", `${"Do(function"} stays`);
  return yield* print(show(quarter(8)), show(quarter(6)), show(option), nested.show(), bumped.show(), both_(none(), some(1)).orElse(-1).show());
});
