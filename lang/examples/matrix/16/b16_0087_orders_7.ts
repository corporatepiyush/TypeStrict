type Line = { sku: string; qty: Int };
type Order = { id: Int; lines: List<Line> };
type Problem = { tag: "read"; why: string } | { tag: "empty"; id: Int } | { tag: "badQty"; id: Int; sku: string };
const orders = schema<Order>();
const explain = (e: DecodeError): string => match(e, {
  syntax: () => "syntax", missing: (m) => `missing ${m.field}`, unexpected: (m) => `unexpected ${m.field}`,
  duplicate: (m) => `duplicate ${m.field}`, wrongType: (m) => `wrongType ${m.field}`, invalid: (m) => `invalid ${m.field}`, tooLarge: () => "tooLarge",
});
const badQty = (id: Int, sku: string): Result<Order, Problem> => err({ tag: "badQty", id, sku });
const fine = (o: Order): Result<Order, Problem> => ok(o);
const check = (o: Order): Result<Order, Problem> => o.lines.len() === 0
  ? err({ tag: "empty", id: o.id })
  : match(o.lines.find((l) => l.qty <= 0), { some: (l) => badQty(o.id, l.value.sku), none: () => fine(o) });
const unread = (why: string): Result<Order, Problem> => err({ tag: "read", why });
const read = (raw: string): Result<Order, Problem> => match(orders.decode(untrustedOf(utf8(raw))), {
  ok: (o) => check(o.value),
  err: (e) => unread(explain(e.error)),
});
const line = (r: Result<Order, Problem>): string => match(r, { ok: (o) => orders.encode(o.value), err: (e) => show(e.error) });
const all = Do(function* () {
  const lines = list<string>("{\"id\": 19, \"lines\": []}", "{\"id\": 50, \"lines\": [{\"sku\": \"b\", \"qty\": 1}, {\"sku\": \"b\", \"qty\": 1}, {\"sku\": \"b\", \"qty\": -1}]}", "{\"id\": 13, \"lines\": [{\"sku\": \"b\", \"qty\": 3}, {\"sku\": \"b\", \"qty\": 1}, {\"sku\": \"a\", \"qty\": 3}]}", "{\"id\": 62, \"lines\": []}", "{\"id\": \"x\", \"lines\": []}", "{\"id\": 1}", "[", "{\"id\":1,\"lines\":[],\"x\":0}").map(read);
  yield* print(join(lines.map(line), "\n"));
  return yield* print(match(collect(lines), { ok: (v) => `all ${v.value.len()}`, err: (e) => show(e.error) }));
});
export const main: Main = all;
