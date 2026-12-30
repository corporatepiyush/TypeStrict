// expect: a `Once` value may only be taken, or passed where a `Once` is declared
const o = once(1);
export const main: Main = print(o.take());
