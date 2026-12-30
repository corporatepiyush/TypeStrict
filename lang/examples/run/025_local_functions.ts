const report = (values: List<Int>): string => {
  const limit = 10;
  const small = (v: Int): boolean => v < limit;
  const count = (from: Int, acc: Int): Int => from < values.len() ? count(from + 1, values.get(from).map(small).orElse(false) ? acc + 1 : acc) : acc;
  return count(0, 0).show() + " small of " + values.len().show();
};
export const main: Main = print(report(list(3, 30, 7, 12)));
