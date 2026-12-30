// `derive` on a union orders by variant, as declared, then by fields. Two variants with the
// same fields are not equal, a union may hold itself, and its values can key a dictionary.
type Shape =
  | { tag: "circle"; size: Int }
  | { tag: "square"; size: Int }
  | { tag: "nothing" }
  | { tag: "also" }
  | { tag: "group"; inside: List<Shape> };
type Held = { tag: "a"; seen: Dict<Int, Int> } | { tag: "b"; seen: Dict<Int, Int> };

const order = derive<Shape>();
const held = derive<Held>();
const circle = (n: Int): Shape => ({ tag: "circle", size: n });
const square = (n: Int): Shape => ({ tag: "square", size: n });
const nothing: Shape = { tag: "nothing" };
const also: Shape = { tag: "also" };
const group = (inside: List<Shape>): Shape => ({ tag: "group", inside: inside });
const named = (s: Shape): string => match(s, {
  circle: (c) => `c${c.size.show()}`,
  square: (c) => `s${c.size.show()}`,
  nothing: () => "n",
  also: () => "a",
  group: (g) => `g(${join(g.inside.map(named), " ")})`,
});
const compared = (a: Shape, b: Shape): string => `${order.compare(a, b).tag} ${text(order.equals(a, b))}`;

const run = (): string => {
  const shapes = list(group(list(square(1))), also, square(1), circle(2), nothing, group(list(circle(1))), circle(1));
  const counted = shapes.concat(shapes).fold(dict<Shape, Int>(order), (d: Dict<Shape, Int>, s) => d.set(s, d.get(s).orElse(0) + 1));
  const none_ = dict<Int, Int>();
  const one: Held = { tag: "a", seen: none_ };
  const other: Held = { tag: "b", seen: none_ };
  return join(list(
    compared(circle(1), square(1)),
    compared(nothing, also),
    compared(square(1), square(1)),
    compared(group(list(circle(1))), group(list(square(1)))),
    join(shapes.sortBy(order).map(named), ", "),
    `${counted.size().show()} ${join(counted.keys().map(named), ", ")}`,
    `${held.compare(one, other).tag} ${text(held.equals(one, other))}`,
  ), "\n");
};
export const main: Main = print(run());
