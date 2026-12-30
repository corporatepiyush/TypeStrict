// expect: only plain data can be stored
export const main: Main = channel<IO<Unit>>(1).andThen(() => print("x"));
