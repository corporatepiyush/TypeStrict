// SQL checked while type-checking: SELECT cols|* FROM table [WHERE col =|<|> literal|? [AND ...]]
// Imported by name: `import { ... } from "std/sql"`.
declare module "std/sql" {
  type SqlTrim<S extends string> = S extends ` ${infer R}` ? SqlTrim<R> : S extends `${infer R} ` ? SqlTrim<R> : S;
  type SqlComma<S extends string, A extends string[] = []> =
    S extends `${infer H},${infer T}` ? SqlComma<T, [...A, SqlTrim<H>]> : [...A, SqlTrim<S>];
  type SqlAnd<S extends string, A extends string[] = []> =
    S extends `${infer H} AND ${infer T}` ? SqlAnd<T, [...A, SqlTrim<H>]> : [...A, SqlTrim<S>];
  type SqlParse<Q extends string> =
    SqlTrim<Q> extends `SELECT ${infer C} FROM ${infer Rest}`
      ? SqlTrim<Rest> extends `${infer T} WHERE ${infer W}`
        ? { cols: SqlComma<C>; table: SqlTrim<T>; where: SqlAnd<W> }
        : { cols: SqlComma<C>; table: SqlTrim<Rest>; where: [] }
      : never;
  interface SqlError<M extends string> { readonly sqlError: M }
  type SqlLiteral<V extends string> =
    V extends `'${string}'` ? string : V extends `${number}` ? Int : V extends "true" | "false" ? boolean : never;
  type SqlCheckCond<C extends string, Row> =
    C extends `${infer Col} ${infer Op} ${infer V}`
      ? Op extends "=" | "<" | ">"
        ? Col extends keyof Row
          ? V extends "?" ? never
            : [SqlLiteral<V>] extends [never] ? `bad value ${V}`
            : SqlLiteral<V> extends Row[Col] ? never : `type mismatch: ${C}`
          : `unknown column ${Col}`
        : `unknown operator ${Op}`
      : `bad condition: ${C}`;
  type SqlCheckConds<W extends string[], Row> = { [K in keyof W]: SqlCheckCond<W[K] & string, Row> }[number];
  type SqlCheckCols<C extends string[], Row> =
    C extends ["*"] ? never : Exclude<C[number], keyof Row> extends infer U extends string ? `unknown column ${U}` : never;
  type SqlErrors<Q extends string, DB> =
    [SqlParse<Q>] extends [never] ? "expected SELECT ... FROM ..."
    : SqlParse<Q> extends { cols: infer C extends string[]; table: infer T extends string; where: infer W extends string[] }
      ? T extends keyof DB ? SqlCheckCols<C, DB[T]> | SqlCheckConds<W, DB[T]> : `unknown table ${T}`
      : never;
  type SqlValid<Q extends string, DB> =
    string extends Q ? SqlError<"the query must be a literal">
    : [LiteralSeveral<Q>] extends [false] ? ([SqlErrors<Q, DB>] extends [never] ? unknown : SqlError<SqlErrors<Q, DB>>)
    : SqlError<"one query literal is required, not a choice of several">;
  type QueryRow<Q extends string, DB> =
    SqlParse<Q> extends { cols: infer C extends string[]; table: infer T extends keyof DB }
      ? C extends ["*"] ? DB[T] : Pick<DB[T], C[number] & keyof DB[T]>
      : never;
  type SqlParamsOf<W extends string[], R, A extends unknown[] = []> =
    W extends [infer H extends string, ...infer T extends string[]]
      ? H extends `${infer Col} ${string} ?` ? SqlParamsOf<T, R, [...A, R[Col & keyof R]]> : SqlParamsOf<T, R, A>
      : A;
  type QueryParams<Q extends string, DB> =
    SqlParse<Q> extends { table: infer T extends keyof DB; where: infer W extends string[] } ? SqlParamsOf<W, DB[T]> : [];

  type DbError = { readonly tag: "database"; readonly reason: string };
  interface Database<DB> extends Inert {
    query<Q extends string>(sql: Q & SqlValid<Q, DB>, ...params: QueryParams<Q, DB>): IO<List<QueryRow<Q, DB>>, DbError, "fs">;
  }
  // A file holding tables as JSON: {"table": [{...}, ...]}.
  function database<DB>(path: string): Database<DB>;
}
