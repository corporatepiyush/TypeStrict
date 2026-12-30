// expect: this may be zero: a `NonZero` is needed, not `Between<0, 10>`; check with `.nonZero()`,
const half = (parts: Between<0, 10>): Int => 100 / parts;
export const main: Main = print(between<0, 10>(5).map((p) => half(p).show()).orElse("-"));
