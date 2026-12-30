const keep = (v: List<string>): List<string> => v;
const all = Do(function* () {
  const a = keep(list<string>());
  const b = keep(list<string>("new\nline", "10"));
  const c = keep(list<string>("B", "q\"uote", "é😀"));
  const vv = vec(a, b, c);
  yield* print(show(list<List<string>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<List<string>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
