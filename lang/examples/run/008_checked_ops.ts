const big = 9223372036854775807;
const show = (o: Option<Int>): string => match(o, { some: (s) => s.value.show(), none: () => "overflow" });
export const main: Main = print(show(big.addChecked(1)), show((6).mulChecked(7)), big.addWrapping(1) < 0);
