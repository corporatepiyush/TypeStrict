type Word = "zz" | "aa" | "mm";
const keep = (v: Dict<Int, Word>): Dict<Int, Word> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Word>().set(17, "aa").set(13, "aa"));
  const b = keep(dict<Int, Word>());
  const c = keep(dict<Int, Word>());
  const vv = vec(a, b, c);
  yield* print(show(list<Dict<Int, Word>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Dict<Int, Word>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
