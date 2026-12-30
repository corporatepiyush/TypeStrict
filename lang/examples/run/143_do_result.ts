// `result` is the early return of Rust's `?`: the first failure leaves the block.
type Bad = { tag: "negative"; n: Int } | { tag: "odd"; n: Int };
const positive = (n: Int): Result<Int, Bad> => n < 0 ? err({ tag: "negative", n }) : ok(n);
const even = (n: Int): Result<Int, Bad> => n % 2 === 0 ? ok(n) : err({ tag: "odd", n });
const added = (a: Int, b: Int): Result<Int, Bad> => Do(function* () {
  const x = yield* positive(a);
  const y = yield* even(b);
  return x + y;
});
const show = (r: Result<Int, Bad>): string => match(r, {
  ok: (v) => v.value.show(),
  err: (f) => `${f.error.tag} ${f.error.n.show()}`,
});
export const main: Main = print(show(added(1, 2)), show(added(-1, 3)), show(added(1, 3)));
