const largest = <T>(ord: Ord<T>, xs: NonEmptyList<T>): T => xs.max(ord);
const sorted = <T>(ord: Ord<T>, xs: List<T>): List<T> => xs.sortBy(ord);
type P = { name: string; age: Int };
const data = derive<P>();
const byAge: Ord<P> = { equals: (a, b) => a.age === b.age, compare: (a, b) => intOrd.compare(a.age, b.age) };
export const main: Main = Do(function* () {
const xs = list<P>({ name: "cy", age: 4 }, { name: "bo", age: 1 }, { name: "al", age: 4 }, { name: "cy", age: 3 }, { name: "al", age: 3 }, { name: "cy", age: 1 });
const ne = nonEmpty<P>({ name: "cy", age: 4 }, { name: "bo", age: 1 }, { name: "al", age: 4 }, { name: "cy", age: 3 }, { name: "al", age: 3 }, { name: "cy", age: 1 });
const probe: P = { name: "al", age: 3 };
  yield* print(show(largest(byAge, ne)));
  yield* print(show(largest(data, ne)));
  yield* print(show(sorted(byAge, xs)));
  yield* print(show(sorted(data, xs)));
  yield* print(data.show(probe));
  yield* print(byAge.equals(probe, probe));
  yield* print(intOrd.compare(1, 2).tag);
  yield* print(textOrd.compare("b", "a").tag);
  return yield* print(textOrd.equals(probe.name, probe.name));
});
