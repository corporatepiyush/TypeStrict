const line = (i: Int): string => join(range(0, 200).map((j) => (i + j).show()), " ");
const all = range(0, 500).map(line);
export const main: Main = print(join(all, "\n").length().show());
