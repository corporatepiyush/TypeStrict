// expect: this is an effect, not a value of type `Int`
export const double = (n: Int): Int => print("sneaky").map(() => n);
