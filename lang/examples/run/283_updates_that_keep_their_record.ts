// A record updated with a list that is now known to be non-empty, or a number of a narrower
// kind, is still that record; a union of values is the same union in any order.
type Row = { seen: List<Int>; id: Int | string; n: Int };
type Node = { next: Option<Node>; seen: List<Int> };
const row: Row = { seen: list(1), id: "a", n: 1 };
const longer = { ...row, seen: row.seen.append(2), n: 2 };
const first: Node = { next: none(), seen: list(1) };
const changed = { ...first, seen: first.seen.append(9) };
const one = schema<{ id: Int | string }>();
const other = schema<{ id: boolean | Int }>();
const read = <A>(s: Schema<A>, text: string): string =>
  match(s.decode(untrustedOf(utf8(text))), { ok: (v) => s.encode(v.value), err: (_) => "no" });
export const main: Main = print(
  row === longer, first === changed, show(longer), changed.seen.len(),
  read(one, `{"id":"k"}`), read(one, `{"id":true}`),
  read(other, `{"id":"k"}`), read(other, `{"id":true}`),
);
