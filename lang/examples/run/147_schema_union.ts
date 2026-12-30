// `schema<T>()` is written by the compiler from the type: the `tag` picks the case, ranges
// are checked, and a missing, unknown or wrong field is refused.
type Shape =
  | { tag: "circle"; r: Between<1, 1000> }
  | { tag: "square"; side: Between<1, 1000> };
type Order = { id: Int; quantity: Between<1, 99>; note: Option<string>; shapes: List<Shape> };
const orders = schema<Order>();
const why = (e: DecodeError): string => match(e, {
  syntax: () => "syntax", tooLarge: () => "too large",
  missing: (m) => `missing ${m.field}`, unexpected: (m) => `unexpected ${m.field}`, duplicate: (m) => `duplicate ${m.field}`,
  wrongType: (m) => `wrong type ${m.field}`, invalid: (m) => `invalid ${m.field}`,
});
// A `quantity` is known to be at least 1, so it divides without a check.
const show = (o: Order): string =>
  `order ${o.id.show()}: ${o.quantity.show()} of ${o.shapes.len().show()} shapes, ${((100) / o.quantity).show()} each, ${o.note.orElse("no note")}`;

const send = (body: string): IO<Unit, FileError, "fs" | "console"> => Do(function* () {
  yield* writing("order.json", (f) => f.write(body));
  const raw = yield* reading("order.json", (f) => f.read());
  yield* match(orders.decode(raw), {
    ok: (v) => print(show(v.value), orders.encode(v.value)),
    err: (f) => print(why(f.error)),
  });
  return unit;
});

export const main: Main = Do(function* () {
  yield* send('{"id":7,"quantity":4,"shapes":[{"tag":"circle","r":3},{"side":2,"tag":"square"}]}');
  yield* send('{"id":7,"quantity":100,"shapes":[]}');
  yield* send('{"id":7,"quantity":1,"shapes":[{"tag":"hexagon"}]}');
  yield* send('{"id":7,"quantity":1,"shapes":[{"r":1}]}');
  yield* send('{"id":7,"quantity":1,"shapes":[{"tag":"circle","r":0}]}');
  yield* send('{"id":7,"quantity":1,"shapes":[{"tag":"circle","r":1,"side":1}]}');
  return unit;
}).recover((_) => print("file trouble"));
