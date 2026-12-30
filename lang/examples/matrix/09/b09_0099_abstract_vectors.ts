type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: Tag): Tag => v;
const all = Do(function* () {
  const a = keep(tags.wrap("back\\slash"));
  const b = keep(tags.wrap("a"));
  const c = keep(tags.wrap("é😀"));
  const vv = vec(a, b, c);
  yield* print(show(list<Tag>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Tag>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
