// `validate` reports every part that failed, in the order written; `together` runs a record of
// effects at once and gives the record of their values.
type Bad = { tag: "empty" } | { tag: "young"; age: Int };
type Odd = { tag: "odd"; n: Int };
const named = (s: string): Result<string, Bad> => (s === "" ? err({ tag: "empty" }) : ok(s));
const grown = (n: Int): Result<Int, Bad> => (n >= 18 ? ok(n) : err({ tag: "young", age: n }));
const even = (n: Int): Result<Int, Odd> => (n % 2 === 0 ? ok(n) : err({ tag: "odd", n }));

const person = (s: string, n: Int): string =>
  match(validate({ name: named(s), age: grown(n), seat: even(n) }), {
    ok: (v) => `${v.value.name} ${v.value.age} ${v.value.seat}`,
    err: (e) =>
      e.error
        .map((x) => match(x, { empty: (_) => "no name", young: (y) => `young ${y.age}`, odd: (o) => `odd ${o.n}` }))
        .fold("", (all_, one) => `${all_}[${one}]`),
  });

export const main: Main = Do(function* () {
  const got = yield* together({ one: pure(1), word: pure("w") });
  return yield* print(person("a", 20), person("", 3), got.one + 1, got.word);
});
