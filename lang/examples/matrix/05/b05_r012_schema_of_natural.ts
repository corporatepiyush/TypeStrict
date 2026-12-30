type J = { n: Natural };
const s = schema<J>();
export const main: Main = print(show(s.decode(untrustedOf(noBytes))));
