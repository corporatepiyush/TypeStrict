// expect: must cover this one
const f = (a: Between<0, 100>): Between<0, 99> => a.within<0, 99>();
export const main: Main = print(between<0, 100>(1).map((a) => f(a).show()).orElse("-"));
