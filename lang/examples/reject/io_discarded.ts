// expect: the `IO<Unit, never, "console">` here is dropped, so it never happens or is never read;
print("never runs");
export const main: Main = print("x");
