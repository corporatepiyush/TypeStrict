// expect: `g` promises to finish, but calls `spin`
const spin = (n: Int): Int => spin(n + 1);
type Box<A> = { readonly held: A };
interface BoxKind extends OwnKind { readonly out: Box<this["arg"]> }
const boxes: Monad<BoxKind> = { map: (b, f) => ({ held: f(b.held) }), pure: (value) => ({ held: value }), andThen: (b, f) => spin(0) > 0 ? f(b.held) : f(b.held) };
const ops = { d: boxes };
const g = (n: Int): Total<Int> => ops.d.andThen(ops.d.pure(n), (x) => ops.d.pure(x)).held;
export const main: Main = print(g(1));
