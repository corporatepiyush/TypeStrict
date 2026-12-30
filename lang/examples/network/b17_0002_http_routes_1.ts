type Msg = { n: Int; s: string };
const msgs = schema<Msg>();
const say = (n: Int, s: string): IO<Response, never, never> => pure({ status: 200, body: msgs.encode({ n, s }) });
const read = (u: Untrusted): string => match(msgs.decode(u), { ok: (m) => `${m.value.n}:${m.value.s}`, err: (e) => e.error.tag });
const app = router(
  route("GET", "/hello/:name", (p, _r) => say(p.name.length(), p.name)),
  route("GET", "/two/:a/and/:b", (p, _r) => say(1, `${p.b},${p.a}`)),
  route("POST", "/double", (_p, r) => match(msgs.decode(r.body), { ok: (m) => say(m.value.n * 2, m.value.s), err: (_) => pure({ status: 400, body: "no" }) })),
  route("GET", "/method", (_p, r) => say(r.path.length(), r.method)),
);
const all = withServer(app, (url) => Do(function* () {
  const r1 = yield* get(`${url}/hello/longer-name`).map(read);
  const r2 = yield* get(`${url}/two/longer-name/and/ann`).map(read);
  const r3 = yield* post(`${url}/double`, msgs.encode({ n: -96, s: "ann" })).map(read);
  const r4 = yield* post(`${url}/double`, "{}").map(read).attempt();
  const r5 = yield* get(`${url}/double`).map(read).attempt();
  const r6 = yield* post(`${url}/hello/longer-name`, "").map(read).attempt();
  const r7 = yield* get(`${url}/method?q=1`).map(read);
  const r8 = yield* get(`${url}/hello`).map(read).attempt();
  const many = yield* parallel(range(0, 20), (k) => get(`${url}/hello/longer-name`).map(read));
  yield* print(r1, r2, r3, show(r4));
  return yield* print(show(r5), show(r6), r7, show(r8), many.len(), show(many.unique()));
}));
export const main: Main = all.recover((e) => print(e.tag));
