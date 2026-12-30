const g = (): IO<never, never, never> => g();
const f = (b: boolean): IO<Unit, never, "console"> => b ? g() : print("ok");
export const main: Main = f(false);
