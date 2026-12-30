// expect: a `Channel` cannot be widened: `Channel<Int>` is not `Channel<string | Int>`, or
export const widen = (c: Channel<Int>): Channel<Int | string> => c;
