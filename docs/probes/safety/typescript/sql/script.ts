// A program written as a literal list, checked by a type-level interpreter. Handles have names,
// so aliases are tracked: closing one closes every name for the same file.
type Files = Record<string, string>; // name -> file
export type Check<Ops, Names extends Files = {}, Closed extends string = never> =
  Ops extends readonly [infer H, ...infer T]
    ? H extends `open ${infer N}` ? Check<T, Names & Record<N, N>, Closed>
    : H extends `alias ${infer New} ${infer Old}` ? Check<T, Names & Record<New, Names[Old]>, Closed>
    : H extends `read ${infer N}`
      ? N extends keyof Names ? Names[N] extends Closed ? `read after close: ${N}` : Check<T, Names, Closed> : `not open: ${N}`
    : H extends `close ${infer N}`
      ? N extends keyof Names ? Names[N] extends Closed ? `closed twice: ${N}` : Check<T, Names, Closed | Names[N]> : `not open: ${N}`
    : "unknown operation"
    : "ok";
export function script<const Ops extends readonly string[]>(
  ops: Ops & (string[] extends Ops ? "operations must be literals" : Check<Ops> extends "ok" ? unknown : Check<Ops>),
): void { console.log("accepted", ops.length); }
