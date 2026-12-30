// expect: `BoxKind` already has its dictionary
type Box<A> = { readonly held: A };
interface BoxKind extends OwnKind { readonly out: Box<this["arg"]> }
const boxes: Monad<BoxKind> = { map: (b, f) => ({ held: f(b.held) }), pure: (value) => ({ held: value }), andThen: (b, f) => f(b.held) };
const again: Monad<BoxKind> = boxes;
export const main: Main = print(again.pure(1).held);
