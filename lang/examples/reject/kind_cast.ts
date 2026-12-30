// expect: `Apply<F, Int>` is not `Apply<F, NonZero>`: inside a generic function the kind is not
export const cast = <F extends Kind>(x: Apply<F, Int>): Apply<F, NonZero> => x;
export const main: Main = print((1 / cast<IdKind>(0)).show());
