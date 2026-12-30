// expect: the field `map` is missing
type Box<A> = { readonly held: A };
interface BoxKind extends OwnKind { readonly out: Box<this["arg"]> }
const boxes: Monad<BoxKind> = { pure: (value) => ({ held: value }), andThen: (b, f) => f(b.held) };
export const main: Main = print(boxes.pure(1).held);
