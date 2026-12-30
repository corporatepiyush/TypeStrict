type P = { x: Int; y: Int; name: string };
const sum = ({ x, y }: P): Int => x + y;
const deep = ({ p: { x: a } }: { p: P }): Int => a;
const move = (p: P): P => ({ ...p, x: p.x + 10 });
const show = (p: P): string => {
  const { name, x: across } = p;
  return `${name}: ${across.show()}, ${true}, ${2.5}`;
};
export const main: Main = pure(move({ x: 1, y: 2, name: "p" }))
  .andThen((p) => print(sum(p).show(), deep({ p: p }).show(), show(p), `plain`, ``))
  .andThen(() => print(list({ a: 1, b: 2 }).map(({ a, b }) => (a + b).show()).get(0).orElse("?")));
