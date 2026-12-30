const pairs = range(1, 5).flatMap((a) => range(a, 5).map((b) => a.show() + b.show()));
export const main: Main = print(join(pairs, " "), pairs.len().show());
