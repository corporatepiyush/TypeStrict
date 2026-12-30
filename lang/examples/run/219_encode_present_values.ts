// A field that holds `some(0)`, `some("")` or `some(false)` is written; only `none` is left out.
type R = { n: Option<Int>; s: Option<string>; b: Option<boolean>; f: number };
const rows = schema<R>();
export const main: Main = print(
  rows.encode({ n: some(0), s: some(""), b: some(false), f: 1.5 }),
  rows.encode({ n: none<Int>(), s: none<string>(), b: none<boolean>(), f: 0.1 }),
);
