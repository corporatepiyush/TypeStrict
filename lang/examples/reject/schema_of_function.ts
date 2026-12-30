// expect: a schema needs records
type Step = { run: (n: Int) => Int };
const steps = schema<Step>();
export const main: Main = print(steps.encode({ run: (n) => n }));
