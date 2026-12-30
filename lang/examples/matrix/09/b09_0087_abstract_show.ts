type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: Tag): Tag => v;
const all = Do(function* () {
  const a = keep(tags.wrap("x y"));
  const b = keep(tags.wrap("x y"));
  const c = keep(tags.wrap("new\nline"));
  yield* print(show(list<Tag>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Tag>(a, b, c)));
  yield* print(show(some<Tag>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
