const scores = nonEmpty(70, 95, 88);
const stats = (xs: List<Int>): string => match(xs.nonEmpty(), {
  some: (n) => "head " + n.value.head().show() + " max " + n.value.max(intOrd).show() + " sum " + n.value.reduce((a, b) => a + b).show(),
  none: () => "empty",
});
export const main: Main = print(stats(scores), stats(list<Int>()), scores.head().show());
