const id = newtype<string, "Id">("Id");
type Id = Abstract<string, "Id">;
const wrapAll = (xs: List<string>): List<Id> => xs.map(id.wrap);
export const main: Main = Do(function* () {
const ids = wrapAll(list<string>("b", "a", "", "B"));
  yield* print(show(ids));
  yield* print(show(ids.map(id.unwrap)));
  yield* print(show(ids.sortBy(id.order(textOrd)).map(id.unwrap)));
  yield* print(show(ids.unique(id.order(textOrd))));
  yield* print(show(ids.fold(dict<Id, Int>(id.order(textOrd)), (d, k) => d.set(k, 1)).keys()));
  return yield* print(ids === wrapAll(ids.map(id.unwrap)));
});
