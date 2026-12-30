const describe = (n: Int): string => match(n.natural(), { some: (v) => "natural " + v.value.show(), none: () => "negative" });
export const main: Main = print(describe(5), describe(-5), describe(0));
