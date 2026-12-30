// expect: optional values do not exist
type O = { a?: Int };
const o: O = {};
export const main: Main = print(show(o));
