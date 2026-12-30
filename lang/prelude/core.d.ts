// The language's standard library. Programs are checked with `noLib`: nothing from
// JavaScript exists unless it is declared in this folder.
// [transpiler] marks a rule tsc cannot enforce; the transpiler must.

// Names the TypeScript compiler insists on. Array needs an index for `...rest` parameters.
// iterable, which is what `tsc` asks before a tuple is taken apart with `[a, b]`
interface Array<T> { readonly [index: number]: T; readonly length: number; [Symbol.iterator](): Iterator<T, undefined, undefined> }
interface Boolean {}
interface CallableFunction extends Function {}
declare const functionBrand: unique symbol;
interface Function { readonly [functionBrand]: true } // not empty, or every object could be called
interface IArguments {}
interface NewableFunction extends Function {}
interface Object {}
interface RegExp {}

type NoInfer<T> = intrinsic;
type Extract<T, U> = T extends U ? T : never;
type Exclude<T, U> = T extends U ? never : T;
type Pick<T, K extends keyof T> = { readonly [P in K]: T[P] };
type Readonly<T> = { readonly [P in keyof T]: T[P] };

// A function with nothing to say returns Unit, never void or undefined.
// P2: brand Unit so `{ tag: "unit", r: file }` cannot impersonate Unit in LeakOne/OpaqueOne.
declare const unitBrand: unique symbol;
interface Unit { readonly [unitBrand]: true; readonly tag: "unit" }
declare const unit: Unit;
// Throwing a value away is something a program has to say.
declare function ignore(value: {}): Unit;

// The only way to take a union apart: one arm per case, no more, no less.
type Arms<U extends { readonly tag: string }, R> = {
  readonly [K in U["tag"]]: (found: Extract<U, { readonly tag: K }>) => R;
};
// The result is computed from the arms themselves: TypeScript cannot infer a result type
// through the mapped type above, so the arms are inferred whole and then taken apart.
// A literal in the contextual type keeps `tag: "green"` from widening to string.
type AnyTag = "" | (string & {});
interface Tagged { readonly tag: AnyTag; readonly [field: string]: ArmValue }
// `{} | null | undefined` lets an arm give a type parameter, which `tsc` holds could be anything
type ArmValue = Tagged | string | number | boolean | object | {} | null | undefined; // nested literals stay literal
type ResultOf<A> = { [K in keyof A]: A[K] extends (found: never) => infer R ? R : never }[keyof A];
// Some of the cases, and `_` for the rest.
type SomeArms<U extends { readonly tag: string }, R> = {
  readonly [K in U["tag"]]?: (found: Extract<U, { readonly tag: K }>) => R;
} & { readonly _: (found: U) => R };
// `match` with a `_` arm is read as this, so that each form has one signature and its
// mistakes are reported against it.
declare function __match<U extends { readonly tag: string }, A extends SomeArms<U, ArmValue>>(
  value: U, arms: A & { readonly [K in Exclude<keyof A, U["tag"] | "_">]: never }
    & (string extends U["tag"] ? CompileError<"`match` needs a union whose `tag` values are literals"> : unknown),
): ResultOf<A>;
declare function match<U extends { readonly tag: string }, A extends Arms<U, ArmValue>>(
  value: U, arms: A & { readonly [K in Exclude<keyof A, U["tag"]>]: never }
    & (string extends U["tag"] ? CompileError<"`match` needs a union whose `tag` values are literals"> : unknown),
): ResultOf<A>;
declare function absurd(impossible: never): never;
