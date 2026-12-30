// expect: `main` must handle every error, and `FileError` can still happen; add `.recover(...)`
export const main: Main = reading("a", (f) => f.read()).map(() => unit);
