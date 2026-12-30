// Two or three values matched at once, lists seen as head and tail, alternatives and
// literals. Recursion through a case is a loop.
const merge = (a: List<Int>, b: List<Int>, out: List<Int>): List<Int> => match({ a: view(a), b: view(b) })
  .case({ a: { tag: "nil" } }, (_) => out.concat(b))
  .case({ b: { tag: "nil" } }, (_) => out.concat(a))
  .case({ a: { tag: "cons" }, b: { tag: "cons" } }, (v) =>
    v.a.head <= v.b.head ? merge(v.a.tail, b, out.append(v.a.head)) : merge(a, v.b.tail, out.append(v.b.head)))
  .end();
type Color = "red" | "green" | "blue";
const mix = (a: Color, b: Color): string => match({ a, b })
  .case(either({ a: "red", b: "green" }, { a: "green", b: "red" }), (_) => "yellow")
  .case({ a: "blue" }, (_) => "cool")
  .case({ b: "blue" }, (_) => "cool")
  .else((p) => p.a);
const pairUp = (a: Option<Int>, r: Result<Int, string>): string => match({ a, r })
  .case({ a: { tag: "some", value: 0 }, r: { tag: "ok" } }, (_) => "zero")
  .case({ a: { tag: "some" }, r: { tag: "ok" } }, (v) => (v.a.value + v.r.value).show())
  .case({ a: { tag: "none" }, r: { tag: "ok", value: 7 } }, (_) => "lucky")
  .case({ r: { tag: "err", error: "bad" } }, (_) => "bad")
  .case({ r: { tag: "err" } }, (v) => v.r.error)
  .case({ a: { tag: "none" } }, (_) => "nothing")
  .end();
const count = (n: Int, acc: Int): Int => match(n <= 0).case(true, (_) => acc).case(false, (_) => count(n - 1, acc + 1)).end();
export const main: Main = Do(function* () {
  yield* print(join(merge(list(1, 4, 9), list(2, 3, 10), list<Int>()).map((n) => n.show()), " "));
  yield* print(mix("red", "green"), mix("blue", "red"), mix("green", "green"));
  yield* print(pairUp(some(0), ok(1)), pairUp(some(2), ok(3)), pairUp(none(), ok(7)), pairUp(none(), err("bad")), pairUp(none(), err("worse")), pairUp(none(), ok(1)));
  yield* print(count(10000000, 0).show());
  return unit;
});
