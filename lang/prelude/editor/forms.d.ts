// Two forms the compiler rewrites before its checker sees them, typed for plain `tsc`.
//
// `Do(function* () { ... })`: what the block is, and what it can fail with and uses, `tsc` reads
// from its steps.
// The mistakes the compiler reports are types here, so that an editor shows them where the block is used.
type DoMark = DoIO<unknown, Effect> | DoFail<unknown> | DoAbsent | DoSTM;
type Block<Y, A> = [Y] extends [never] ? any
  : [Exclude<Y, DoMark>] extends [never] ? BlockOf<Y, A>
  : CompileError<"a step is written `yield* e`, with the star">;
type BlockOf<Y, A> = [Extract<Y, DoSTM>] extends [never]
  ? [Extract<Y, DoAbsent>] extends [never]
    ? [Y] extends [DoFail<unknown>] ? Result<A, DoErrors<Y>> & IO<A, DoErrors<Y>, never> // an `IO` where one is expected
    : IO<A, DoErrors<Y>, DoEffects<Y>>
    : [Y] extends [DoAbsent] ? Option<A>
    : CompileError<"a step that may be absent stands only among its own kind; turn the `Option` into a `Result` or `match` it">
  // P9: STM blocks only accept DoSTM steps (never Result/DoFail, which would drop the error type).
  : [Exclude<Y, DoSTM>] extends [never] ? STM<A>
  : CompileError<"an effect cannot run inside a transaction, which may be retried">;
// Overloads, not a test of the result type, say a block has no `return`: a test would not be
// settled inside a generic function. A block that only fails gives `never`, and comes first.
declare function Do<Y>(body: () => Generator<Y, never, unknown>): Block<Y, never>;
declare function Do<Y>(body: () => Generator<Y, void, unknown>): CompileError<"a `Do` block ends with `return`">;
declare function Do<Y, A>(body: () => Generator<Y, A, unknown>): Block<Y, A>;

// `match` with a `_` arm (P9: also refuse non-literal `string` tag unions).
declare function match<U extends { readonly tag: string }, A extends SomeArms<U, ArmValue>>(
  value: U, arms: A & { readonly [K in Exclude<keyof A, U["tag"] | "_">]: CompileError<"there is no such case"> }
    & (string extends U["tag"] ? CompileError<"`match` needs a union whose `tag` values are literals"> : unknown),
): ResultOf<A>;

interface Promise<T> {}

// A cell started with one bare literal holds any value of that kind, not only that one.
type Widened<T> = [LiteralSeveral<T>] extends [false]
  ? T extends string ? (string extends T ? T : keyof T extends keyof string ? string : T)
  : T extends number ? (number extends T ? T : keyof T extends keyof number ? number : T)
  : T extends boolean ? boolean : T
  : T;
declare function ref<T>(initial: T & NoInfer<PlainData<T>>): STM<Ref<Widened<T>>>;
