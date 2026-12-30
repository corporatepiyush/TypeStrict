// expect: expected `Option<Int>`, but this is `{ tag: "some"
const f = (): Option<Int> => ({ tag: "some", value: 1 });
export const main: Main = print(show(f()));
