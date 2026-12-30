const id = newtype<[Int, Int], "Id">("Id");
type Id = Abstract<[Int, Int], "Id">;
const wrapAll = (xs: List<[Int, Int]>): List<Id> => xs.map(id.wrap);
export const main: Main = Do(function* () {
const ids = wrapAll(list<[Int, Int]>([2, 1], [1, 5], [1, 2]));
  yield* print(show(ids));
  yield* print(show(ids.map(id.unwrap)));
  yield* print(show(ids.sortBy(id.order(derive<[Int, Int]>())).map(id.unwrap)));
  yield* print(show(ids.unique(id.order(derive<[Int, Int]>()))));
  yield* print(show(ids.fold(dict<Id, Int>(id.order(derive<[Int, Int]>())), (d, k) => d.set(k, 1)).keys()));
  return yield* print(ids === wrapAll(ids.map(id.unwrap)));
});
