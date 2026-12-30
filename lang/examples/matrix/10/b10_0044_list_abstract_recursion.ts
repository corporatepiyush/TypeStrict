type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: List<Tag>): List<Tag> => v;
const rep = (n: Int, x: List<Tag>, acc: List<List<Tag>>): List<List<Tag>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<List<Tag>>, d: List<Tag>): List<Tag> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(list<Tag>());
  const b = keep(list<Tag>(tags.wrap("{}"), tags.wrap("new\nline"), tags.wrap("B")));
  const c = keep(list<Tag>());
  yield* print(show(list<List<Tag>>(a, b, c)));
  yield* print(show(rep(3, a, list<List<Tag>>())));
  yield* print(rep(20000, b, list<List<Tag>>()).len());
  yield* print(show(last_(list<List<Tag>>(a, b, c), a)));
  yield* print(show(last_(list<List<Tag>>(), b)));
  yield* print(show(rep(2000, c, list<List<Tag>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
