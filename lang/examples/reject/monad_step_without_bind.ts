// expect: `yield*` takes a step
type Box<A> = { readonly held: A };
interface BoxKind extends OwnKind { readonly out: Box<this["arg"]> }
const boxes: Monad<BoxKind> = { map: (b, f) => ({ held: f(b.held) }), pure: (value) => ({ held: value }), andThen: (b, f) => f(b.held) };
const x: Box<Int> = Do(boxes, function* (bind) { const a = yield* boxes.pure(1); const b = yield* bind(boxes.pure(1)); return a + b; });
export const main: Main = print(x.held);
