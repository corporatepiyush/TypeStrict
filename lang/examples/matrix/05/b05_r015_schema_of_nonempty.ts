const s = schema<NonEmptyList<Int>>();
export const main: Main = print(show(s.decode(untrustedOf(noBytes))));
