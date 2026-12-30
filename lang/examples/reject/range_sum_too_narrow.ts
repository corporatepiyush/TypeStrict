// expect: `Between<2, 120>` does not fit in `Between<2, 119>`
const f = (a: Between<1, 60>, b: Between<1, 60>): Between<2, 119> => a.plus(b);
export const main: Main = print(between<1, 60>(1).map((a) => f(a, a).show()).orElse("-"));
