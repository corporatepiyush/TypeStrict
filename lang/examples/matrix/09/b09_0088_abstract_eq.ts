const held_ = <T>(x: T): T => x;
type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: Tag): Tag => v;
const all = Do(function* () {
  const a = keep(tags.wrap("10"));
  const b = keep(tags.wrap("q\"uote"));
  const c = keep(tags.wrap("10"));
  yield* print(show(list<Tag>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(tags.wrap("10")));
  yield* print(list<Tag>(a, b) === list<Tag>(a, c));
  yield* print(some<Tag>(a) === some<Tag>(b));
  yield* print(some<Tag>(c) === none<Tag>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
