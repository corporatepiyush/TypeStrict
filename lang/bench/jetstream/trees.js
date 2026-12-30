const make = (d) => d <= 0 ? null : { left: make(d - 1), right: make(d - 1) };
const count = (t) => t === null ? 1 : 1 + count(t.left) + count(t.right);
const deepest = 18;
const kept = make(deepest);
const rows = [];
for (let depth = 4; depth <= deepest; depth += 2) {
  const trees = 2 ** (deepest - depth + 4);
  let total = 0;
  for (let i = 0; i < trees; i++) total += count(make(depth));
  rows.push(trees + "@" + depth + ":" + total);
}
console.log(rows.join(" ") + " kept " + count(kept));
