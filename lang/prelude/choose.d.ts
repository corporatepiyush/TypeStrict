// Pattern matching as ML has it: nested patterns, literals, alternatives, guards, and a
// check that every value is handled and no case is dead. All of that is in these types.
//   match(expr)
//     .case({ tag: "add", l: { tag: "lit", n: 0 } }, ({ r }) => r)
//     .when({ tag: "lit" }, (v) => v.n.lt(0), (v) => v)   // a guard handles nothing for sure
//     .case(either({ tag: "lit" }, { tag: "neg" }), (v) => v)
//     .case({ tag: "add" }, (v) => v)
//     .end();                                                  // refused if a value is left over
// [transpiler] turns the chain into `if` statements.
declare const wildBrand: unique symbol;
interface Wild { readonly [wildBrand]: "wild" }
declare const anything: Wild;
declare const orBrand: unique symbol;
interface Or<P> { readonly [orBrand]: P }
declare function either<const A extends readonly AnyPattern[]>(...options: A): Or<A>;

type Literal = string | number | boolean;
type AnyPattern = Wild | Or<unknown> | Literal | { readonly [field: string]: AnyPattern } | readonly AnyPattern[];
// the parts a pattern names: of a tuple's, `[0, anything]`, the positions and not what an array has
type Parts__<P> = P extends readonly unknown[] ? Extract<keyof P, `${number}`> : keyof P;
// values of T that match P
type Matched<T, P> =
  P extends Wild ? T
  : P extends Or<infer A extends readonly unknown[]> ? Matched<T, A[number]>
  : T extends unknown ? (P extends Literal ? MatchLit<T, P> : MatchObj<T, P>) : never;
// A number pattern may meet a whole integer, never another literal: in an editor, where an
// integer is a marked `number`, `404` would otherwise count as one that `200` might match.
type MatchLit<T, P> = T extends P ? T : P extends T ? P : P extends number
  ? (T extends Integer<infer _S> ? (T extends number ? (`${number}` extends `${T}` ? T : never) : T) : never) : never;
type MatchObj<T, P> =
  false extends { [K in Parts__<P>]: K extends keyof T ? [Matched<T[K], P[K & keyof P]>] extends [never] ? false : true : false }[Parts__<P>]
    ? never
    : { readonly [K in keyof T]: K extends Parts__<P> ? Matched<T[K], P[K & keyof P]> : T[K] };
// values of T that P does not match
type Rest<T, P> =
  P extends Wild ? never
  : P extends Or<infer A> ? RestEach<T, A>
  : T extends unknown ? (P extends Literal ? RestLit<T, P> : RestObj<T, P>) : never;
// one alternative after another: what neither matches
type RestEach<T, A> = A extends readonly [infer H, ...infer More] ? RestEach<Rest<T, H>, More> : T;
type RestLit<T, P> = T extends P ? never : T;
type RestObj<T, P> =
  [MatchObj<T, P>] extends [never] ? T
  : { [K in Parts__<P>]: K extends keyof T
      ? [Rest<T[K], P[K & keyof P]>] extends [never] ? never : { readonly [J in keyof T]: J extends K ? Rest<T[K], P[K & keyof P]> : T[J] }
      : never }[Parts__<P>];

// a few words naming a value that nothing handles, for the message
type Describe<T, D extends 0[] = []> =
  D["length"] extends 2 ? "…"
  : T extends string | boolean ? `${T}`
  : T extends Integer<infer _S> ? "some number"
  : T extends { readonly tag: infer G extends string } ? G
  : T extends object ? DescribeFields<T, Extract<keyof T, string>, D> : "…";
type DescribeFields<T, K, D extends 0[]> = K extends keyof T & string ? `${K}=${Describe<T[K], [...D, 0]>}` : never;
type NotHandled<R> = CompileError<`a case is not handled: ${Describe<R>}`>;
interface Choosing<R, Out> {
  case<const P extends AnyPattern, O>(
    pattern: P & ([Matched<R, NoInfer<P>>] extends [never] ? CompileError<"this case can never match: it is covered above, or is not a shape of the value"> : unknown),
    then: (value: Matched<R, P>) => O,
  ): Choosing<Rest<R, P>, Out | O>;
  when<const P extends AnyPattern, O>(pattern: P, holds: (value: Matched<R, P>) => boolean, then: (value: Matched<R, P>) => O): Choosing<R, Out | O>;
  else<O>(then: ((value: R) => O) & ([R] extends [never] ? CompileError<"every case is already handled"> : unknown)): Out | O;
  end(this: [R] extends [never] ? Choosing<R, Out> : NotHandled<R>): Out;
}
declare function match<T>(value: T): Choosing<T, never>;
