type Msg = { n: Int };
const msgs = schema<Msg>();
const app = router(route("GET", "/s", (_p, _r) => pure({ status: 204, body: msgs.encode({ n: 2 }) })));
const read = (u: Untrusted): Int => match(msgs.decode(u), { ok: (m) => m.value.n, err: (_) => -99 });
const all = withServer(app, (url) => Do(function* () {
  const r = yield* get(`${url}/s`).map(read).attempt();
  return yield* print(show(r));
}));
export const main: Main = all.recover((e) => print(e.tag));
