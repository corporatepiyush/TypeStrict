const held_ = <T>(x: T): T => x;
type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: Result<Int, Tag>): Result<Int, Tag> => v;
const all = Do(function* () {
  const a = keep(err<Tag, Int>(tags.wrap("B")));
  const b = keep(err<Tag, Int>(tags.wrap("x y")));
  const c = keep(ok<Int, Tag>(2));
  yield* print(show(list<Result<Int, Tag>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(err<Tag, Int>(tags.wrap("B"))));
  yield* print(list<Result<Int, Tag>>(a, b) === list<Result<Int, Tag>>(a, c));
  yield* print(some<Result<Int, Tag>>(a) === some<Result<Int, Tag>>(b));
  yield* print(some<Result<Int, Tag>>(c) === none<Result<Int, Tag>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
