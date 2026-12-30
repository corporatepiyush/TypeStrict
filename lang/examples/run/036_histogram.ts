const rolls = range(0, 60).map((i) => (i * 7 + 3) % 6 + 1);
const bar = (n: Int): string => join(range(0, n).map((i) => "#"), "");
const lines = range(1, 7).map((face) => face.show() + " " + bar(rolls.filter((r) => r === face).len()));
export const main: Main = print(join(lines, "; "));
