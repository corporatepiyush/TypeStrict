// Sum types + exhaustive matching: a forgotten variant is an error.
type Shape = { tag: "circle" } | { tag: "square" };
function name(s: Shape): string {
  switch (s.tag) {
    case "circle": return "circle";
    default: { const missed: never = s; return missed; }
  }
}
export { name };
