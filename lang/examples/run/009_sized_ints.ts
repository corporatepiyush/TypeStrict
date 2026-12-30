const a: Int32 = 2000000000;
const b: Byte = 200;
export const main: Main = print(
  a.addChecked(a).map((v) => v.show()).orElse("i32 overflow"),
  b.addChecked(100).map((v) => v.show()).orElse("u8 overflow"),
  (b - 1).show(), (a.widen() + a.widen()).show(), b.toFloat() / 3);
