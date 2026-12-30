const lift = <F extends Kind>(f: Functor<F>, v: Apply<F, Int>): Apply<F, string> => f.map(v, (x) => `v${x}`);
export const main: Main = print(show(lift(optionMonad, some(1))));
