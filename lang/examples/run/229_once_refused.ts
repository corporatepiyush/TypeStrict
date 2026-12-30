// Sealed values compared, library errors and generics shown, generic records ordered, patterns
// with alternatives and inside errors, and `none` read back from a list.
type S = { tag: "a"; n: Int } | { tag: "b"; n: Int } | { tag: "c" };
type Box<A> = { item: A };
type Saved = { a: Option<Int>; b: Option<List<Option<string>>> };
const Uid = newtype<Int, "Uid">("Uid");
const numbers = schema<Int>();
const holes = schema<List<Option<Int>>>();
const saved = schema<Saved>();
const n = (s: S): Int => match(s).case(either({ tag: "a" }, { tag: "b" }), (v) => v.n).case({ tag: "c" }, (_) => -1).end();
const why = (r: Result<Int, Option<string>>): string => match(r)
  .case({ tag: "ok" }, (_) => "ok")
  .case({ tag: "err", error: { tag: "some", value: "boom" } }, (_) => "BOOM")
  .case({ tag: "err" }, (_) => "err")
  .end();
const written = <T>(x: T): string => show(x);
const list_ = list(some(1), none<Int>(), some(0));
const record: Saved = { a: none(), b: some(list(some("x"), none<string>())) };
export const main: Main = print(
  Uid.wrap(1) === Uid.wrap(1), join(list(Uid.wrap(3), Uid.wrap(1)).sortBy(Uid.order(intOrd)).map(Uid.unwrap).map((i) => i.show()), ","),
  match(numbers.decode(untrustedOf(utf8("x"))), { ok: (_) => "read", err: (e) => show(e.error) }),
  written(1), written("a"), written(list(1)),
  show(list<Box<Int>>({ item: 2 }, { item: 1 }).sorted()),
  n({ tag: "a", n: 2 }), n({ tag: "c" }), why(err(some("boom"))), why(err(none())),
  match(holes.decode(untrustedOf(utf8(holes.encode(list_)))), { ok: (v) => v.value === list_, err: (_) => false }),
  match(saved.decode(untrustedOf(utf8(saved.encode(record)))), { ok: (v) => v.value === record, err: (_) => false }),
);
