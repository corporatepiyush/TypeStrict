const s = schema<Byte>();
export const main: Main = print(show(s.decode(untrustedOf(noBytes))));
