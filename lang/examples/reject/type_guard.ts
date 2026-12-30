// expect: type predicates and `asserts` do not exist, since nothing would check them; return an
export const isText = (x: Int | string): x is string => true;
