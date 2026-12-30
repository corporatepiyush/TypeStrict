type Op = { tag: "push"; value: Int } | { tag: "plus" } | { tag: "times" } | { tag: "dup" };
const step = (stack: List<Int>, op: Op): List<Int> => {
  const top = stack.get(stack.len() - 1).orElse(0);
  const second = stack.get(stack.len() - 2).orElse(0);
  return match(op, {
    push: (p) => stack.append(p.value),
    plus: () => stack.take(stack.len() - 2).append(second + top),
    times: () => stack.take(stack.len() - 2).append(second * top),
    dup: () => stack.append(top),
  });
};
const program = list<Op>({ tag: "push", value: 3 }, { tag: "push", value: 4 }, { tag: "plus" }, { tag: "dup" }, { tag: "times" });
export const main: Main = print(join(program.fold(list<Int>(), step).map((v) => v.show()), " "));
