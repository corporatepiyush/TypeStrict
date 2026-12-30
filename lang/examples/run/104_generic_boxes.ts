type Box<T> = { item: T };
const wrap = <T>(x: T): Box<T> => ({ item: x });
const open = <T>(b: Box<T>): T => b.item;
export const main: Main = print(open(wrap(1)).show(), open(wrap("s")), open(open(wrap(wrap(true)))));
