// expect: `g` promises to finish, but calls `spin`
const spin = (n: Int): Int => spin(n + 1);
type Box<A> = { readonly held: A };
interface BoxKind extends OwnKind { readonly out: Box<this["arg"]> }
const boxes: Monad<BoxKind> = { map: (b, f) => ({ held: f(b.held) }), pure: (value) => ({ held: value }), andThen: (b, f) => spin(0) > 0 ? f(b.held) : f(b.held) };
const alias = boxes;
const g = (n: Int): Total<Int> => alias.pure(n).held + alias.andThen(alias.pure(n), (x) => alias.pure(x)).held;
export const main: Main = print(g(1));
