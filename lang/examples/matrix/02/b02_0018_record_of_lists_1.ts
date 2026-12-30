type Box = { items: List<Int>; tags: List<string>; pos: [Int, Int] };
export const main: Main = Do(function* () {
const box: Box = { items: list(0, 6), tags: list<string>(), pos: [6, 0] };
  yield* print(show(box));
  yield* print(show(field(box, (x) => x.items).update((l) => l.append(9))));
  yield* print(show(field(box, (x) => x.pos[1]).set(77)));
  yield* print(show(field(box, (x) => x.pos[0]).update((n) => n - 1)));
  yield* print(show(field(box, (x) => x.tags).set(list("t"))));
  yield* print(box.items.len() + box.pos[0]);
  yield* print(box === box);
  return yield* print(show(box.pos));
});
