// expect: `Ord<Int>` cannot be used as `Ord<string | Int>`: it was written for fewer values
export const widen = (o: Ord<Int>): Ord<Int | string> => o;
