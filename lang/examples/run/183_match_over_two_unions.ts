// A name for a union of unions is matched like any union: one arm for every tag in either.
type Network = { tag: "refused" } | { tag: "closed" };
type Parsing = { tag: "bad"; at: Int };
type Failure = Network | Parsing;
const said = (f: Failure): string => match(f, {
  refused: () => "refused",
  closed: () => "closed",
  bad: (b) => `bad at ${b.at.show()}`,
});
export const main: Main = print(join(list<Failure>({ tag: "refused" }, { tag: "bad", at: 3 }, { tag: "closed" }).map(said), ", "));
