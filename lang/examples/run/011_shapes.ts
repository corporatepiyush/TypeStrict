type Shape =
  | { tag: "circle"; radius: number }
  | { tag: "rect"; width: number; height: number }
  | { tag: "triangle"; base: number; height: number };
const area = (s: Shape): number => match(s, {
  circle: (c) => 3 * c.radius * c.radius,
  rect: (r) => r.width * r.height,
  triangle: (t) => t.base * t.height / 2,
});
const shapes = list<Shape>({ tag: "circle", radius: 1 }, { tag: "rect", width: 2, height: 3 }, { tag: "triangle", base: 4, height: 5 });
export const main: Main = print(shapes.fold(0.0, (acc, s) => acc + area(s)), shapes.len().show());
