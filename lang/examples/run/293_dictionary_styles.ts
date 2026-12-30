// Ways a dictionary is written and used: `map` by `andThen`, functions given by name, a parameter
// that shares a generic function's name, a record taken apart as a step gives it, and code over
// any kind and any type.
type Box<A> = { readonly held: A };
interface BoxKind extends OwnKind { readonly out: Box<this["arg"]> }
const bindBox = <A, B>(b: Box<A>, f: (a: A) => Box<B>): Box<B> => f(b.held);
const pureBox = <A>(value: A): Box<A> => ({ held: value });
const boxes: Monad<BoxKind> = { map: (b, f) => boxes.andThen(b, (a) => boxes.pure(f(a))), pure: pureBox, andThen: bindBox };

const f = <F extends Kind>(m: Monad<F>): Apply<F, Int> => m.pure(7);
const call = (f: (n: Int) => Int): Int => f(1);
const sequence = <F extends Kind, A>(m: Monad<F>, items: List<Apply<F, A>>): Apply<F, List<A>> =>
  items.fold<Apply<F, List<A>>>(m.pure(list()), (acc, item) => m.andThen(acc, (got) => m.map(item, (x) => got.concat(list(x)))));
const apart: Box<Int> = Do(boxes, function* (bind) {
  const { x, y } = yield* bind(boxes.pure({ x: 1, y: 2 }));
  return x * 10 + y;
});

export const main: Main = print(f(boxes).held, call((n) => n + 1), apart.held, boxes.map(boxes.pure(1), (x) => x + 2).held,
  join(sequence(boxes, list(boxes.pure("a"), boxes.pure("b"))).held, ","));
