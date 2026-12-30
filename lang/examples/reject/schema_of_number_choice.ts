// expect: a schema needs records
type Level = { level: 1 | 2 };
const levels = schema<Level>();
export const main: Main = print(levels.encode({ level: 1 }));
