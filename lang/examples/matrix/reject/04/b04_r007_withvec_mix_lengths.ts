// expect: these two vectors may have different lengths
export const main: Main = print(withVec(list(1), (v) => withVec(list(2), (w) => v.zip(w).toList().len())));
