// expect: `BoxKind` names a kind, not the type of a value
type Box<A> = { readonly held: A };
interface BoxKind extends OwnKind { readonly out: Box<this["arg"]> }
const boxes: Monad<BoxKind> = { map: (b, f) => ({ held: f(b.held) }), pure: (value) => ({ held: value }), andThen: (b, f) => f(b.held) };
export const same = (x: BoxKind): BoxKind => x;
export const main: Main = print(boxes.pure(1).held);
