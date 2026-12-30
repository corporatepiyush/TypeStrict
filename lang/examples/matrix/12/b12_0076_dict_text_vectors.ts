const keep = (v: Dict<Int, string>): Dict<Int, string> => v;
const all = Do(function* () {
  const a = keep(dict<Int, string>().set(17, "tab\t!").set(13, "new\nline").set(-4, "x y"));
  const b = keep(dict<Int, string>().set(18, "日本").set(4, "bee").set(-2, "tab\t!"));
  const c = keep(dict<Int, string>().set(12, "10").set(11, ""));
  const vv = vec(a, b, c);
  yield* print(show(list<Dict<Int, string>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Dict<Int, string>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
