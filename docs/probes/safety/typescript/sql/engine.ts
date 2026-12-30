// A small SQL engine whose parser and checker run inside the type checker.
// Supports: SELECT cols|* FROM table [WHERE col =|<|> value|? [AND ...]]
type Space = " " | "\n" | "\t";
type Trim<S extends string> =
  S extends `${Space}${infer R}` ? Trim<R> : S extends `${infer R}${Space}` ? Trim<R> : S;
type Comma<S extends string, A extends string[] = []> =
  S extends `${infer H},${infer T}` ? Comma<T, [...A, Trim<H>]> : [...A, Trim<S>];
type And<S extends string, A extends string[] = []> =
  S extends `${infer H} AND ${infer T}` ? And<T, [...A, Trim<H>]> : [...A, Trim<S>];

type Parse<Q extends string> =
  Trim<Q> extends `SELECT ${infer C} FROM ${infer Rest}`
    ? Trim<Rest> extends `${infer T} WHERE ${infer W}`
      ? { cols: Comma<C>; table: Trim<T>; where: And<W> }
      : { cols: Comma<C>; table: Trim<Rest>; where: [] }
    : never;

export type SqlError<M extends string> = { readonly sqlError: M };

type LiteralType<V extends string> =
  V extends `'${string}'` ? string : V extends `${number}` ? number : V extends "true" | "false" ? boolean : never;

type CheckCond<C extends string, Row> =
  C extends `${infer Col} ${infer Op} ${infer V}`
    ? Op extends "=" | "<" | ">"
      ? Col extends keyof Row
        ? V extends "?" ? never
          : [LiteralType<V>] extends [never] ? `bad value ${V}`
          : LiteralType<V> extends Row[Col] ? never : `type mismatch: ${C}`
        : `unknown column ${Col}`
      : `unknown operator ${Op}`
    : `bad condition: ${C}`;

type CheckConds<W extends string[], Row> = { [K in keyof W]: CheckCond<W[K] & string, Row> }[number];
type CheckCols<C extends string[], Row> =
  C extends ["*"] ? never : Exclude<C[number], keyof Row> extends infer U extends string ? `unknown column ${U}` : never;

type Errors<Q extends string, DB> =
  [Parse<Q>] extends [never] ? "expected SELECT ... FROM ..."
  : Parse<Q> extends { cols: infer C extends string[]; table: infer T extends string; where: infer W extends string[] }
    ? T extends keyof DB ? CheckCols<C, DB[T]> | CheckConds<W, DB[T]> : `unknown table ${T}`
    : never;

export type Validate<Q extends string, DB> =
  string extends Q ? SqlError<"the query must be a literal known at compile time">
  : [Errors<Q, DB>] extends [never] ? unknown : SqlError<Errors<Q, DB>>;

export type Row<Q extends string, DB> =
  Parse<Q> extends { cols: infer C extends string[]; table: infer T extends keyof DB }
    ? C extends ["*"] ? DB[T] : Pick<DB[T], C[number] & keyof DB[T]>
    : never;

// One argument per `?`, typed by the column it is compared with.
type ParamsOf<W extends string[], R, A extends unknown[] = []> =
  W extends [infer H extends string, ...infer T extends string[]]
    ? H extends `${infer Col} ${string} ?`
      ? ParamsOf<T, R, [...A, R[Col & keyof R]]>
      : ParamsOf<T, R, A>
    : A;
export type Params<Q extends string, DB> =
  Parse<Q> extends { table: infer T extends keyof DB; where: infer W extends string[] } ? ParamsOf<W, DB[T]> : [];

type Value = string | number | boolean;
export type Tables = Record<string, Record<string, Value>[]>;
type Schema<D extends Tables> = { [T in keyof D]: D[T][number] };

export function database<D extends Tables>(data: D) {
  return function query<Q extends string>(
    sql: Q & Validate<Q, Schema<D>>,
    ...params: Params<Q, Schema<D>>
  ): Row<Q, Schema<D>>[] {
    // The run-time half is ordinary code. The cast below is where the types are simply believed.
    const m = /^\s*SELECT\s+(.+?)\s+FROM\s+(\w+)(?:\s+WHERE\s+(.+))?\s*$/s.exec(sql as string)!;
    const [, cols = "", table = "", where] = m;
    let next = 0;
    const tests = (where ? where.split(" AND ") : []).map((c) => {
      const [col = "", op, raw = ""] = c.trim().split(" ");
      const v: unknown = raw === "?" ? params[next++] : raw.startsWith("'") ? raw.slice(1, -1) : JSON.parse(raw);
      return (r: Record<string, Value>) =>
        op === "=" ? r[col] === v : op === "<" ? r[col]! < (v as Value) : r[col]! > (v as Value);
    });
    const names = cols.split(",").map((s) => s.trim());
    return data[table]!
      .filter((r) => tests.every((t) => t(r)))
      .map((r) => (cols.trim() === "*" ? r : Object.fromEntries(names.map((n) => [n, r[n]!])))) as Row<Q, Schema<D>>[];
  };
}
