// New types from old ones, and abstractions over types.

// ---- checked types: a value of one has passed its check. ----
declare const refinedBrand: unique symbol;
interface Refined<Base, Name extends string> {
  readonly [refinedBrand]: (name: Name) => Name;
  unwrap(): Base;
}
interface Refinement<Base, Name extends string> extends Inert { readonly parse: (value: Base) => Option<Refined<Base, Name>> }
// `newtype<Int, "Even">("Even", (n) => n % 2 === 0)` makes them; `schema<T>()` runs the check
// on what it reads. [transpiler] each Name is defined exactly once, so a weaker check cannot
// forge it.
declare function newtype<Base, Name extends string>(name: Name, holds: (value: Base) => boolean): Refinement<Base, Name>;

// ---- abstract types, as ML seals them ----
// A module exports the type and the functions that make and read it, and keeps the `newtype`
// to itself: outside, nothing else can build one or look inside. Nothing exists at run time.
//   export type UserId = Abstract<string, "UserId">;
//   const id = newtype<string, "UserId">("UserId");               // not exported
//   export const userId = (text: string): Option<UserId> => ...id.wrap(text)...
declare const abstractBrand: unique symbol;
interface Abstract<Repr, Name extends string> { readonly [abstractBrand]: (name: Name, repr: Repr) => [Name, Repr] }
interface Newtype<Repr, Name extends string> extends Inert {
  readonly wrap: (value: Repr) => Abstract<Repr, Name>;
  readonly unwrap: (value: Abstract<Repr, Name>) => Repr;
  readonly order: (of: Ord<Repr>) => Ord<Abstract<Repr, Name>>;
}
// [transpiler] each Name is defined exactly once, so another module cannot forge the type.
declare function newtype<Repr, Name extends string>(name: Name): Newtype<Repr, Name>;

// ---- type classes, as explicit dictionaries ----
// A member that takes a T is written as a function property, never as a method: tsc checks
// method parameters loosely, which would let an Ord<Int> pass as an Ord<Int | string>.
type Ordering = { readonly tag: "less" } | { readonly tag: "equal" } | { readonly tag: "greater" };
interface Eq<T> { readonly equals: (a: T, b: T) => boolean }
interface Ord<T> extends Eq<T> { readonly compare: (a: T, b: T) => Ordering }
interface Show<T> { readonly show: (value: T) => string }
declare const intOrd: Ord<Int>;
declare const textOrd: Ord<string>;
// [transpiler] generates these from the structure of T; T may not contain functions.
declare function derive<T>(
  ...unable: [Opaque<T>] extends [never] ? [] : [CompileError<"`derive` needs a type made of data only, without functions">]
): Ord<T> & Show<T>;

// What `===` means between records, lists, options and the like: equal all the way down.
// The compiler reads `a === b` so where neither side is text, a float or a boolean.
// Operands of a type parameter bounded by flat values: the form below decides by a condition on
// T, which `tsc` cannot while T is open.
type FlatValue__ = string | number | boolean | { [S in Size]: Integer<S> }[Size];
declare function __flat<T extends FlatValue__>(one: T, other: T): boolean;
declare function __same<T>(
  // T is read from both sides, so a constant the checker knows to be one case still compares with
	// a value of the whole union; two unrelated types are refused as before.
	// `[T]`, not `T`: over a union the condition would be asked of each case, and one that is data,
  // such as `none`, would let in the case that holds a secret
  one: T, other: T & ([T] extends [Bytes] ? unknown // compared byte by byte
    : [Opaque<T>] extends [never] ? unknown : CompileError<"these cannot be compared: a value that may hold a function has no equality; bound the type parameter, or take an `Eq<T>`">),
): boolean;
// The second form reads T from the right side, for a left side that `tsc` knows to be one case of
// it: `const e: E = { tag: "lit" }` compared with a value of `E`.
declare function __same<T>(
  one: NoInfer<T>, other: T & ([T] extends [Bytes] ? unknown
    : [Opaque<T>] extends [never] ? unknown : CompileError<"these cannot be compared: a value that may hold a function has no equality; bound the type parameter, or take an `Eq<T>`">),
): boolean;


// ---- higher-kinded types, as a type-level function ----
// `Apply` says case by case what the library's kinds give. A program's own kind says what it gives
// with `this["arg"]`, and `Apply` marks it with a function of A to A: without that mark `tsc`
// would take `Apply<F, Int>` for any other argument inside a generic function.
type KindName = "option" | "list" | "id" | "const" | "own";
declare const atKind: unique symbol;
// `interface StateKind extends OwnKind { readonly out: State<this["arg"]> }`
interface OwnKind extends Kind { readonly is: "own"; readonly arg: unknown; readonly out: unknown }
interface Kind { readonly is: KindName }
// A literal stands for its type in the mark: in a generic function `pure(1)` gives an
// `Apply<F, number>`. What is known of a marked number (`NonZero`) stays.
type Keyed<K extends string | number> = { readonly [P in K]: 1 };
type Marked<A> =
  A extends boolean ? boolean
  : A extends string ? ({} extends Keyed<A> ? A : string)
  : A extends number ? ({} extends Keyed<A> ? A : number)
  : A;
type Apply<F extends Kind, A> =
  F extends { readonly is: "option" } ? Option<A>
  : F extends { readonly is: "list" } ? List<A>
  : F extends { readonly is: "id" } ? A
  : F extends { readonly is: "const"; readonly holds: infer X } ? X
  : F extends OwnKind ? (F & { readonly arg: A })["out"] & { readonly [atKind]?: (a: Marked<A>) => Marked<A> }
  : never;
interface OptionKind extends Kind { readonly is: "option" }
interface ListKind extends Kind { readonly is: "list" }
// The two that give what a GADT gives: an expression written against a signature over F is
// evaluated where F is `IdKind` (an integer expression is an integer) and printed where F is
// `ConstKind<string>` (every expression is text), and an ill-typed one is neither.
interface IdKind extends Kind { readonly is: "id" }
interface ConstKind<X> extends Kind { readonly is: "const"; readonly holds: X }
// `kind` is never there: it is what lets `tsc` read F off a dictionary handed to a generic
interface Functor<F extends Kind> { readonly kind?: F; map<A, B>(value: Apply<F, A>, f: (a: A) => B): Apply<F, B> }
interface Monad<F extends Kind> extends Functor<F> {
  pure<A>(value: A): Apply<F, A>;
  andThen<A, B>(value: Apply<F, A>, f: (a: A) => Apply<F, B>): Apply<F, B>;
}
declare const optionMonad: Monad<OptionKind>;
declare const listMonad: Monad<ListKind>;

// `Do(monad, function* (bind) { const x = yield* bind(value); ... })` for any monad. The brand
// keeps the other kinds of step out.
declare const stepOf: unique symbol;
type MonadStep<F extends Kind> = { readonly [stepOf]: F };
declare function Do<F extends Kind, A>(
  monad: Monad<F>,
  body: (bind: <X>(value: Apply<F, X>) => Generator<MonadStep<F>, NoInfer<X>, unknown>) => Generator<MonadStep<F>, A | (A & []), unknown>, // `& []`: a tuple is read as one
): Apply<F, A>;

// ---- a value used exactly once: a token, a one-time key, a reply that must be sent ----
declare const onceBrand: unique symbol;
interface Once<T> {
  readonly [onceBrand]: (value: T) => T;
  take(): T;
}
declare function once<T>(value: T): Once<T>; // [transpiler] one use on every path; never stored

// ---- a function that promises to finish. [transpiler] checked: something gets smaller ----
type Total<R> = R;

type LiteralText<S extends string> =
  string extends S ? CompileError<"write the text itself here, in quotes and not from a variable, as in `quantity(\"m\", 1.5)` or `reveal(\"to sign\")`"> : LiteralOne<S>;
