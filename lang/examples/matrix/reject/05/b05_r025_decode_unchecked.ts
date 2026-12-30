// expect: `Result<Job, DecodeError>` has no `value`
type Job = { n: Int };
const jobs = schema<Job>();
const f = (s: Untrusted): Int => jobs.decode(s).value.n;
export const main: Main = print(f(untrustedOf(noBytes)));
