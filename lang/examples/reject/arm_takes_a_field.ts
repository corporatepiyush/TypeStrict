// expect: an arm is given the whole case
const arms = { some: (n: Int) => n.show(), none: () => "no" };
export const main: Main = print(match(list(1).get(0), arms));
