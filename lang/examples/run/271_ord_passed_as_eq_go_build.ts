const contains = <T>(eq: Eq<T>, xs: List<T>, x: T): boolean => xs.any((y) => eq.equals(x, y));
export const main: Main = print(contains(intOrd, list(1, 2), 2));
