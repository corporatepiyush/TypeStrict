// The same switch with no `never` line and no declared return type.
type Shape = { tag: "circle" } | { tag: "square" };
function log(s: Shape) {
  switch (s.tag) {
    case "circle": console.log("circle"); break;
  }
}
log({ tag: "square" });
console.log("square silently did nothing");
export {};
