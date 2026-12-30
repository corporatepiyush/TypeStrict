// expect: `Result<{ a: Int
export const main: Main = print(validate({ a: ok<Int, string>(1) }).value.a);
