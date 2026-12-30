const built = range(0, 30000).fold(list<Int>(), (acc, i) => acc.append(i * 3));
export const main: Main = print(built.len().show(), built.sum().show());
