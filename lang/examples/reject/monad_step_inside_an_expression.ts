// expect: write the step on its own first
type Box<A> = { readonly held: A };
interface BoxKind extends OwnKind { readonly out: Box<this["arg"]> }
const boxes: Monad<BoxKind> = { map: (b, f) => ({ held: f(b.held) }), pure: (value) => ({ held: value }), andThen: (b, f) => f(b.held) };
const x: Box<Int> = Do(boxes, function* (bind) { return (yield* bind({ held: 1 })) + 1; });
export const main: Main = print(x.held);
