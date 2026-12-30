type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: Option<Tag>): Option<Tag> => v;
const all = Do(function* () {
  const a = keep(none<Tag>());
  const b = keep(some<Tag>(tags.wrap("a")));
  const c = keep(none<Tag>());
  const dv = dict<Int, Option<Tag>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Option<Tag>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Option<Tag>>(), (acc, _n, v) => acc.concat(list<Option<Tag>>(v)))));
  return yield* print(dv === dict<Int, Option<Tag>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
