const gcd = (a: Int, b: Int): Int => match(b.nonZero(), { some: (d) => gcd(b, a % d.value), none: () => a });
export const main: Main = print(gcd(1071, 462).show(), gcd(48, 18).show());
