const xs = list(5, 10, 15);
const show = (o: Option<Int>): string => o.map((v) => v.show()).orElse("-");
export const main: Main = print(show(xs.find((v) => v > 7)), show(xs.find((v) => v > 70)), show(xs.get(2)), show(xs.get(3)), show(xs.get(-1)));
