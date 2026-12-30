const combine = (a: boolean, b: boolean): string => text(a && b) + " " + text(a || b) + " " + text(!a);
export const main: Main = print(combine(true, false), combine(true, true), "x" === "x", text(1) !== "2");
