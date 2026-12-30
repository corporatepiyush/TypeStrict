// expect: `Object` is a type, not a value
export const main: Main = print(show(Object.keys({ a: 1 })));
