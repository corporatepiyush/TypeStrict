const data = list(42, 7, 99, 1, 64, 7);
export const main: Main = print(join(data.sorted().map((n) => n.show()), " "), join(data.reverse().map((n) => n.show()), " "), join(list("pear", "apple", "fig").sorted(), " "));
