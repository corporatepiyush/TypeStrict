// expect: a schema needs records, unions, lists, options, ranges and plain values only
type J = { f: (x: Int) => Int };
const s = schema<J>();
export const main: Main = print(show(s.decode(untrustedOf(noBytes))));
