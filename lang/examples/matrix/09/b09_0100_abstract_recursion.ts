type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: Tag): Tag => v;
const rep = (n: Int, x: Tag, acc: List<Tag>): List<Tag> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Tag>, d: Tag): Tag => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(tags.wrap("tab\t!"));
  const b = keep(tags.wrap("9"));
  const c = keep(tags.wrap("10"));
  yield* print(show(list<Tag>(a, b, c)));
  yield* print(show(rep(3, a, list<Tag>())));
  yield* print(rep(20000, b, list<Tag>()).len());
  yield* print(show(last_(list<Tag>(a, b, c), a)));
  yield* print(show(last_(list<Tag>(), b)));
  yield* print(show(rep(2000, c, list<Tag>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
