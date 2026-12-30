type Tag = Abstract<string, "Tag">;
type RcAbstract = { x: Tag; k: Int };
const tags = newtype<string, "Tag">("Tag");
const keep = (v: RcAbstract): RcAbstract => v;
const all = Do(function* () {
  const a = keep({ x: tags.wrap("9"), k: 1 });
  const b = keep({ x: tags.wrap("q\"uote"), k: 3 });
  const c = keep({ x: tags.wrap("9"), k: 1 });
  const vv = vec(a, b, c);
  yield* print(show(list<RcAbstract>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<RcAbstract>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
