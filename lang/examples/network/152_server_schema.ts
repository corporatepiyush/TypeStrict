// A server and its client share one derived schema, so they cannot disagree.
type Job = { name: string; repeat: Between<1, 5> };
const jobs = schema<Job>();
const handle = (r: Request): IO<Response, never> => pure(match(jobs.decode(r.body), {
  ok: (j) => ({ status: 200, body: jobs.encode({ name: join(range(0, j.value.repeat).map((_) => j.value.name), " "), repeat: j.value.repeat }) }),
  err: (_) => ({ status: 400, body: "bad job" }),
}));
export const main: Main = withServer(handle, (url) => Do(function* () {
  const reply = yield* post(`${url}/jobs`, '{"name":"go","repeat":3}');
  yield* print(match(jobs.decode(reply), { ok: (j) => j.value.name, err: (_) => "unreadable" }));
  const refused = yield* post(`${url}/jobs`, '{"name":"go","repeat":9}').attempt();
  yield* print(match(refused, {
    ok: (_) => "accepted",
    err: (e) => match(e.error, { status: (s) => `refused with ${s.code.show()}`, timeout: () => "timeout", unreachable: () => "unreachable" }),
  }));
  return unit;
})).recover((_) => print("network trouble"));
