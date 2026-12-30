// expect: one literal is required
export const f = (b: boolean): string => vec("a", "b").nth(b ? 0 : 5);
