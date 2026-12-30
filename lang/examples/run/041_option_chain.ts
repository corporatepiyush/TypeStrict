const half = (n: Int): Option<Int> => n % 2 === 0 ? some(n / 2) : none();
const show = (o: Option<Int>): string => o.map((v) => v.show()).orElse("odd");
export const main: Main = print(show(half(40).andThen(half).andThen(half)), show(half(6).andThen(half)), show(some(8).andThen(half)));
