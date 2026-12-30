// expect: made of data only
type F = { run: (x: Int) => Int };
const o = derive<F>();
export const main: Main = print(o.show({ run: (x) => x }));
