type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: Dict<Int, Tag>): Dict<Int, Tag> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Tag>().set(17, tags.wrap("q\"uote")).set(14, tags.wrap("new\nline")));
  const b = keep(dict<Int, Tag>());
  const c = keep(dict<Int, Tag>().set(19, tags.wrap("x y")));
  yield* print(show(list<Dict<Int, Tag>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Dict<Int, Tag>>(a, b, c)));
  yield* print(show(some<Dict<Int, Tag>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
