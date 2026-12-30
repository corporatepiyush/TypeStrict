// Higher kinds emulated: a type-level function carried by an interface.
interface HKT { readonly arg: unknown; readonly out: unknown }
type Apply<F extends HKT, A> = (F & { readonly arg: A })["out"];
interface ArrayF extends HKT { readonly out: Array<this["arg"]> }
interface Functor<F extends HKT> { map<A, B>(fa: Apply<F, A>, f: (a: A) => B): Apply<F, B> }
const arrays: Functor<ArrayF> = { map: (fa, f) => fa.map(f) };
const out: string[] = arrays.map([1, 2], String);
const wrong: number[] = arrays.map([1, 2], String);
export { out, wrong };
