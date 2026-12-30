// Many rows of numbers as text: what a template with numbers costs.
const row = (i: Int): string => `${i},${i * 7},${i * i}`;
const run = (i: Int, n: Int, acc: Int): Int => i === n ? acc : run(i + 1, n, acc + row(i).length());
export const main: Main = `${run(1000, 2001000, 0)}`;
