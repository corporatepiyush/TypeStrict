// Records changed by path, checks that report every failure, work run side by side, properties
// tried on generated values, and holes.

// ---- a field deep inside, replaced ----
// `field(order, (o) => o.buyer.address.city).set("Pune")` is `order` with that one field changed,
// and `.update((was) => ...)` works the new value out of the old. The path is fields and tuple
// positions only, so what it names is known while compiling.
interface FieldOf__<S, F> {
  set(value: F): S;
  update(change: (was: F) => F): S;
}
declare function field<S, F>(whole: S, path: (from: S) => F): FieldOf__<S, F>;

// ---- every failure, not only the first ----
type OkPart__<P> = P extends { readonly tag: "ok"; readonly value: infer V } ? V : never;
type ErrPart__<P> = P extends { readonly tag: "err"; readonly error: infer E } ? E : never;
// `validate({ name: checkName(x), age: checkAge(y) })`: the values of all, or the errors of all
// that failed, in the order written.
declare function validate<R extends { readonly [name: string]: { readonly tag: "ok" | "err" } }>(parts: R): Result<
  { readonly [K in keyof R]: OkPart__<R[K]> },
  List<{ [K in keyof R]: ErrPart__<R[K]> }[keyof R]>>;

// ---- by name, at the same time ----
type IOParts__<W> = W extends { readonly [ioBrand]: () => infer P } ? P : never;
type IOValue__<W> = IOParts__<W> extends readonly [infer A, infer _E, infer _F] ? A : never;
type IOError__<W> = IOParts__<W> extends readonly [infer _A, infer E, infer _F] ? E : never;
type IOEffect__<W> = IOParts__<W> extends readonly [infer _A, infer _E, infer F] ? Extract<F, Effect> : never;
// `together({ user: fetchUser, orders: fetchOrders })` runs both and gives `{ user, orders }`.
// the constraint says little on purpose: an `IO` here would be the context `pure(1)` is typed in,
// which would make its value unknown
declare function together<R extends { readonly [name: string]: object }>(parts: R): IO<
  { readonly [K in keyof R]: IOValue__<R[K]> },
  { [K in keyof R]: IOError__<R[K]> }[keyof R],
  { [K in keyof R]: IOEffect__<R[K]> }[keyof R] | "task">;

// ---- a property, tried on values made from the type ----
// `counterexample((n: Int) => n + 0 === n)` is `none()` when the property held every time, and
// otherwise a value it failed for, the smallest met. The same program tries the same values.
// The values are those a `schema<T>` could read, so T has its restrictions: a function or a
// sealed type cannot be made up from the outside. A mark such as `NonZero` is held to.
declare function counterexample<T>(
  holds: (value: T) => boolean,
  ...unable: [Undecodable<T>] extends [never] ? [] : [CompileError<"`counterexample` cannot make up values of this type">]
): Option<T>;

// ---- a hole ----
// `hole<Int>()` stands for code not yet written: compiling stops, saying what is needed there
// and what is in reach.
declare function hole<T>(): T;
