// expect: a comparison with a written-out record
type R = { a: Int };
const r: R = { a: 1 };
export const main: Main = print(r === { ...r });
