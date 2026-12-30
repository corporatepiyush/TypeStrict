// Evaluation, not just checking: the query RESULT is a type. There is no run-time code here at all.
// SELECT cols FROM table [WHERE col =|<|> literal [AND ...]]; numbers are non-negative integers.
type Comma<S extends string, A extends string[] = []> =
  S extends `${infer H}, ${infer T}` ? Comma<T, [...A, H]> : [...A, S];
type And<S extends string, A extends string[] = []> =
  S extends `${infer H} AND ${infer T}` ? And<T, [...A, H]> : [...A, S];

// Comparing numbers as digit strings: longer wins, then the first differing digit.
type LenCmp<A extends string, B extends string> =
  A extends `${string}${infer AR}`
    ? B extends `${string}${infer BR}` ? LenCmp<AR, BR> : "gt"
    : B extends "" ? "eq" : "lt";
type DigitGt<A extends string, B extends string> =
  "0123456789" extends `${string}${B}${string}${A}${string}` ? true : false;
type LexGt<A extends string, B extends string> =
  A extends `${infer AH}${infer AT}`
    ? B extends `${infer BH}${infer BT}` ? (AH extends BH ? LexGt<AT, BT> : DigitGt<AH, BH>) : false
    : false;
type Gt<A extends string, B extends string> =
  LenCmp<A, B> extends "gt" ? true : LenCmp<A, B> extends "lt" ? false : LexGt<A, B>;

type Show<V> = V extends string ? `'${V}'` : V extends number | boolean ? `${V}` : never;
type Holds<Row, C extends string> =
  C extends `${infer Col} ${infer Op} ${infer Lit}`
    ? Col extends keyof Row
      ? Op extends "=" ? (Show<Row[Col]> extends Lit ? true : false)
        : Op extends ">" ? Gt<Show<Row[Col]>, Lit>
        : Op extends "<" ? Gt<Lit, Show<Row[Col]>>
        : never
      : never
    : never;
type All<Row, W extends string[]> =
  W extends [infer H extends string, ...infer T extends string[]]
    ? Holds<Row, H> extends true ? All<Row, T> : false
    : true;

type Project<Row, C extends string[]> = { [K in C[number] & keyof Row]: Row[K] };
type Scan<Rows, C extends string[], W extends string[], Out extends unknown[] = []> =
  Rows extends readonly [infer R, ...infer Rest]
    ? Scan<Rest, C, W, All<R, W> extends true ? [...Out, Project<R, C>] : Out>
    : Out;

export type Run<Q extends string, DB> =
  Q extends `SELECT ${infer C} FROM ${infer Rest}`
    ? Rest extends `${infer T} WHERE ${infer W}`
      ? T extends keyof DB ? Scan<DB[T], Comma<C>, And<W>> : never
      : Rest extends keyof DB ? Scan<DB[Rest], Comma<C>, []> : never
    : never;
