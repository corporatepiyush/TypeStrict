// A union told apart by a boolean, or by a field other than `tag`: narrowed, matched, shown and
// read from outside data.
type Reply = { ok: true; value: Int } | { ok: false; why: string };
type Shape = { kind: "dot" } | { kind: "box"; side: Int };

const read_ = (r: Reply): string => (r.ok ? r.value.show() : r.why);
const side = (s: Shape): Int => match(s).case({ kind: "box" }, (b) => b.side).else((_) => 0);
const replies = schema<Reply>();

export const main: Main = print(
  read_({ ok: true, value: 1 }),
  read_({ ok: false, why: "no" }),
  side({ kind: "dot" }),
  side({ kind: "box", side: 2 }),
  show(replies.decode(untrustedOf(utf8("{\"ok\":true,\"value\":7}"))).map(read_)),
  replies.encode({ ok: false, why: "x" }),
);
