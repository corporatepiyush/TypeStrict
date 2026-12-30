// GADT part 2: matching a tag does not refine the type parameter.
type Expr<T> =
  | (T extends number ? { tag: "int"; n: number } : never)
  | (T extends boolean ? { tag: "bool"; b: boolean } : never);
type E<T> = { tag: "int"; n: number; _t?: T } | { tag: "bool"; b: boolean; _t?: T };
function evaluate<T extends number | boolean>(e: E<T>): T {
  switch (e.tag) {
    case "int": return e.n;
    case "bool": return e.b;
  }
}
export { evaluate };
export type { Expr };
