type Tag = Abstract<string, "Tag">;
const tags = newtype<string, "Tag">("Tag");
const keep = (v: [Tag, Int]): [Tag, Int] => v;
const rep = (n: Int, x: [Tag, Int], acc: List<[Tag, Int]>): List<[Tag, Int]> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<[Tag, Int]>, d: [Tag, Int]): [Tag, Int] => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep([tags.wrap("x y"), 1]);
  const b = keep([tags.wrap("B"), 2]);
  const c = keep([tags.wrap("x y"), 1]);
  yield* print(show(list<[Tag, Int]>(a, b, c)));
  yield* print(show(rep(3, a, list<[Tag, Int]>())));
  yield* print(rep(20000, b, list<[Tag, Int]>()).len());
  yield* print(show(last_(list<[Tag, Int]>(a, b, c), a)));
  yield* print(show(last_(list<[Tag, Int]>(), b)));
  yield* print(show(rep(2000, c, list<[Tag, Int]>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
