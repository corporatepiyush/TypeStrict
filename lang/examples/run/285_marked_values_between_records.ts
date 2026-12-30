// A number or list that is known to be more, not zero or not empty, goes wherever the plain one
// does: through records written, inferred and updated, and through functions over them.
type Plain = { n: Int; xs: List<Int> };
type Strict = { n: NonZero; xs: NonEmptyList<Int> };
const plainOf = (p: Plain): Int => p.n + p.xs.len();
const bare = (p: { n: Int; xs: List<Int> }): Int => p.n * 10 + p.xs.len();
const strictOf = (s: Strict): Int => s.n + s.xs.head();
const strict: Strict = { n: 2, xs: nonEmpty(3, 4) };
const p: Plain = { n: 0, xs: list<Int>() };
const loose = { n: strict.n, xs: strict.xs };
const grown = { ...p, xs: p.xs.append(1) };
const again = { ...strict, xs: strict.xs.append(5) };
const made: Plain = { n: strict.n, xs: nonEmpty(9) };
const anonymous = { only: strict.n, more: nonEmpty("a") };
const take = (x: { only: Int; more: List<string> }): string => `${x.only}${x.more.len()}`;
const pick = <A>(a: A, b: A): A => b;
export const main: Main = print(
  plainOf(strict), bare(strict), strictOf(strict), plainOf(loose), bare(grown), strictOf(again),
  plainOf(made), take(anonymous), show(pick<Plain>(p, strict)), show(list<Plain>(p, strict, grown)),
  p === grown, made === p, show(loose),
);
