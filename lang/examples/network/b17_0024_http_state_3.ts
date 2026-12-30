type Msg = { n: Int };
const msgs = schema<Msg>();
const serveWith = (cell: Ref<Int>): ((request: Request) => IO<Response, never, "task">) => router(
  route("POST", "/add", (_p, r) => match(msgs.decode(r.body), {
    ok: (m) => atomically(cell.update((t) => t + m.value.n)).map((_) => ({ status: 200, body: "{\"n\":0}" })),
    err: (_) => pure({ status: 400, body: "bad" }),
  })),
  route("GET", "/total", (_p, _r) => atomically(cell.read()).map((t) => ({ status: 200, body: msgs.encode({ n: t }) }))),
);
const read = (u: Untrusted): Int => match(msgs.decode(u), { ok: (m) => m.value.n, err: (_) => -99 });
const all = Do(function* () {
  const cell = yield* atomically(ref(0));
  return yield* withServer(serveWith(cell), (url) => Do(function* () {
    const sent = yield* parallel(range(1, 13), (k) => post(`${url}/add`, msgs.encode({ n: k })).map(read));
    const total = yield* get(`${url}/total`).map(read);
    return yield* print(sent.len(), total);
  }));
});
export const main: Main = all.recover((e) => print(e.tag));
