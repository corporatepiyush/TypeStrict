const see = (n: Int): string => match(port.parse(n), { some: (p) => `${p.value.unwrap()}`, none: () => "no" });
export const main: Main = print(see(0), see(1), see(80), see(65535), see(65536), see(-1));
