// expect: `derive` needs a type made of data only, without functions
const o = derive<(x: Int) => Int>();
export const main: Main = print(o.show((x) => x));
