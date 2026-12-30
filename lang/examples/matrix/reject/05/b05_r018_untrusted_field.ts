// expect: outside data has no fields until a schema has read it: `schema<T>().decode(input)`
type Job = { n: Int };
const jobs = schema<Job>();
const f = (u: Untrusted): Int => u.n;
export const main: Main = print(f(untrustedOf(noBytes)), jobs.encode({ n: 1 }));
