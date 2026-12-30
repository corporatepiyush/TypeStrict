// expect: a `Ref` cannot be widened: `Ref<Int>` is not `Ref<string | Int>`, or something wider
export const widen = (c: Ref<Int>): Ref<Int | string> => c;
