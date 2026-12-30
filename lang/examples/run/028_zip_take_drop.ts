const names = list("ada", "bob", "cyd", "dee");
const ages = list(36, 41, 29);
const pairs = names.zip(ages).map((p) => p.first + ":" + p.second.show());
export const main: Main = print(join(pairs, " "), join(names.take(2), ","), join(names.drop(3), ","), join(names.drop(9), ","));
