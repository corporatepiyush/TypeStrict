// café 😀 — non-ASCII text before the code
type Shape = { tag: "circle"; r: number } | { tag: "square"; side: number };
const area = (s: Shape) => (s.tag === "circle" ? 3 * s.r * s.r : s.side * s.side);
console.log(area({ tag: "circle", r: 2 }), area({ tag: "square", side: 3.5 }));
