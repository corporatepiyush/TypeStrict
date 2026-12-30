// expect: expected `Untrusted`, but this is `string`
type Job = { n: Int };
const jobs = schema<Job>();
export const main: Main = print(show(jobs.decode("{}")));
