// expect: a schema needs records, unions, lists, options, ranges and plain values only
const s = schema<STM<Int>>();
export const main: Main = print(show(s.decode(untrustedOf(noBytes))));
