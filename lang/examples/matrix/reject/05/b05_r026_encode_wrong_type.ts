// expect: expected `Int`, but this is `string`
type Job = { n: Int };
const jobs = schema<Job>();
export const main: Main = print(jobs.encode({ n: "1" }));
