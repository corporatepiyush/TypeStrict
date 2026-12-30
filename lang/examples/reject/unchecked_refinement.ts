// expect: this has not been checked: a checked "Adult" is needed, not a plain `Int`; the
const adult = newtype<Int, "Adult">("Adult", (n) => n >= 18);
const serve_ = (age: Refined<Int, "Adult">): Int => age.unwrap();
export const x = serve_(12) ;
export const y = adult;
