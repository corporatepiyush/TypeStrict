// expect: the field `n` is missing: `Job` needs it
type Job = { n: Int };
const jobs = schema<Job>();
const f = (u: Untrusted): Job => u;
export const main: Main = print(jobs.encode(f(untrustedOf(noBytes))));
