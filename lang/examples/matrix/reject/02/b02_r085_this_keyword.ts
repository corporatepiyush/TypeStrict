// expect: `this` does not exist
const f = (): Int => this.a;
export const main: Main = print(f());
