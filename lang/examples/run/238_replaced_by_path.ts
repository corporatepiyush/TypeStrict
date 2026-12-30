// A field deep inside a record, replaced without writing out the layers: `field` takes the path
// as a function, then `.set` or `.update`. The record held before is as it was, whether or not it holds itself.
type Address = { city: string; zip: Int };
type Order = { buyer: { address: Address; name: string }; total: Int; at: [Int, Int] };
type Node = { next: Option<Node>; v: Int };

const move = (o: Order): Order => field(o, (x) => x.buyer.address.city).set("Pune");
const charge = (o: Order, by: Int): Order => field(o, (x) => x.total).update((t) => t + by);
const shift = (o: Order): Order => field(o, (x) => x.at[1]).update((y) => y * 10);
const bump = (n: Node): Node => field(n, (x) => x.v).update((v) => v * 10 + 1);

const first: Order = { buyer: { address: { city: "Goa", zip: 1 }, name: "n" }, total: 1, at: [2, 3] };
const tail: Node = { next: none(), v: 1 };

export const main: Main = print(
  show(shift(charge(move(first), 4))),
  show(first),
  show(bump(tail)),
  show(tail),
);
