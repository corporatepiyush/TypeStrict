type Empty = { tag: "empty" };
type Young = { tag: "young"; age: Int };
const named = (s: string): Result<string, Empty> => s === "" ? err({ tag: "empty" }) : ok(s);
const grown = (n: Int): Result<Int, Young> => n >= 18 ? ok(n) : err({ tag: "young", age: n });
const paid = (x: number): Result<number, string> => x >= 0.0 ? ok(x) : err("negative");
export const main: Main = Do(function* () {
  yield* print(show(validate({ name: named("bo"), age: grown(-1), paid: paid(-0.5) })));
  return yield* print(match(validate({ name: named("bo"), age: grown(-1), paid: paid(-0.5) }), { ok: (v) => `${v.value.name}/${v.value.age}`, err: (e) => `${e.error.len()} errors` }));
});
