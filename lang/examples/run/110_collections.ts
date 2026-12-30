const xs = range(1, 11);
const parts_ = xs.partition((n) => n % 2 === 0);
const byLen = list("bb", "a", "cc", "ddd", "a").groupBy((s) => s.length());
const show = (l: List<Int>): string => join(l.map((n) => n.show()), ",");
export const main: Main = print(show(parts_.matching), show(parts_.rest), xs.sum().show(), xs.count((n) => n > 5).show(), xs.last().orElse(0).show())
  .andThen(() => print(join(xs.chunk(4).map(show), " | "), show(xs.takeWhile((n) => n < 4)), join(list("b", "a", "b").unique(), "")))
  .andThen(() => print(join(byLen.keys().map((k) => k.show() + ":" + join(byLen.get(k).orElse(list<string>()), "+")), " ")))
  .andThen(() => print(join(list("x", "y").enumerate().map(({ index, item }) => index.show() + item), " ")))
  .andThen(() => print(match(collect(list(ok<Int, string>(1), ok<Int, string>(2))), { ok: (v) => show(v.value), err: (e) => e.error })))
  .andThen(() => print(show(somes(list(some(7), none<Int>(), some(9)))), nonEmpty("q", "a", "z").min(textOrd)));
