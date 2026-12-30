const s = <T>(x: T): string => show({ v: x });
export const main: Main = print(s(1));
