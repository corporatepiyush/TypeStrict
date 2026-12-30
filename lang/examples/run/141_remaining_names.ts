type Reading_ = { value: Finite };
const codec = schema<Reading_>();
const rounded = (r: Reading_): string => r.value.toInt().map((i) => i.show()).orElse("too large");
const same = (a: List<Int>): Int => withVec(a, (x) => withVec(a.reverse(), (y) => x.sameLength(y).map((v) => v.toList().len()).orElse(-1)));
const diff = (a: Int, b: Int): string => a.subChecked(b).map((v) => v.show()).orElse("overflow");
export const main: Main = writing("r.json", (f) => f.write("{\"value\": 41.75}").andThen(() => f.read()))
  .andThen((raw) => print(match(codec.decode(raw), { ok: (r) => rounded(r.value), err: () => "bad" })))
  .andThen(() => print(same(list(1, 2, 3)).show(), diff(5, 7), diff(-9223372036854775807, 5)))
  .recover(() => print("io"));
