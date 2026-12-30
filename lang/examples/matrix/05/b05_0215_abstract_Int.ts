const id = newtype<Int, "Id">("Id");
type Id = Abstract<Int, "Id">;
const wrapAll = (xs: List<Int>): List<Id> => xs.map(id.wrap);
export const main: Main = Do(function* () {
const ids = wrapAll(list<Int>(3, -1, 2, 3));
  yield* print(show(ids));
  yield* print(show(ids.map(id.unwrap)));
  yield* print(show(ids.sortBy(id.order(intOrd)).map(id.unwrap)));
  yield* print(show(ids.unique(id.order(intOrd))));
  yield* print(show(ids.fold(dict<Id, Int>(id.order(intOrd)), (d, k) => d.set(k, 1)).keys()));
  return yield* print(ids === wrapAll(ids.map(id.unwrap)));
});
