// A list cut back and grown again is reused where nothing else holds it, and copied where
// something does.
const push = (stack: List<Int>, i: Int, seen: List<Int>): string => {
  const next = stack.take(stack.len() - 2).append(i).append(i * 2);
  return i < 20000 ? push(next, i + 1, seen) : `${next.len()} ${next.sum()} ${seen.sum()}`;
};
const held = (): string => {
  const one = filled(5, 1);
  const two = one.take(2).append(9);
  const three = two.take(1).append(7).append(8);
  return `${one.sum()} ${two.sum()} ${three.sum()}`;
};
export const main: Main = print(push(range(0, 10000), 0, range(0, 100)), held());
