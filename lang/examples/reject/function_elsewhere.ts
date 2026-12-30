// expect: `function` exists only as a block
const twice = list(1).map(function (n) { return n + n; });
export const main: Main = print(twice.len().show());
