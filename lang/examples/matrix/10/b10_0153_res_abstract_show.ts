type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: Result<Tag, string>): Result<Tag, string> => v;
const all = Do(function* () {
  const a = keep(ok<Tag, string>(tags.wrap("")));
  const b = keep(err<string, Tag>("new\nline"));
  const c = keep(err<string, Tag>("{}"));
  yield* print(show(list<Result<Tag, string>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Result<Tag, string>>(a, b, c)));
  yield* print(show(some<Result<Tag, string>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
