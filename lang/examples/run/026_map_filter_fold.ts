const squares = range(1, 11).map((n) => n * n);
const evens = squares.filter((n) => n % 2 === 0);
export const main: Main = print(evens.sum().show(), join(evens.map((n) => n.show()), ","), squares.any((n) => n === 49), squares.all((n) => n < 100));
