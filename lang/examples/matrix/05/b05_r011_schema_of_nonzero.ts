const s = schema<NonZero>();
export const main: Main = print(show(s.decode(untrustedOf(noBytes))));
