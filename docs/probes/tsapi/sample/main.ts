type Shape = { tag: "circle"; r: number } | { tag: "square"; side: number };
export const area = (s: Shape) => (s.tag === "circle" ? 3 * s.r * s.r : s.side * s.side);
export const wrong: number = "text";
