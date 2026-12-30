// A tiny store over HTTP: typed routes, a transaction per request, validated input.
type Entry = { value: string };
const entry = schema<Entry>();
type Store = Ref<Dict<string, string>>;

const text_ = (status: Int, body: string): Response => ({ status: status, body: body });

const app = (store: Store): ((request: Request) => IO<Response, never, "task">) => router(
  route("GET", "/keys/:key", ({ key }) =>
    atomically(store.read()).map((d) => match(d.get(key), {
      some: (v) => text_(200, entry.encode({ value: v.value })),
      none: () => text_(404, "missing"),
    }))),
  route("POST", "/keys/:key", ({ key }, request) =>
    match(entry.decode(request.body), {
      ok: (e) => atomically(store.update((d) => d.set(key, e.value.value))).map(() => text_(201, "stored")),
      err: () => pure(text_(400, "bad body")),
    })),
  route("GET", "/keys", () => atomically(store.read()).map((d) => text_(200, join(d.keys(), ",")))),
);

const show = (raw: Untrusted): string => match(entry.decode(raw), { ok: (e) => e.value.value, err: () => "?" });
const failure = (e: NetError): string => match(e, { status: (s) => s.code.show(), timeout: () => "timeout", unreachable: () => "unreachable" });

const client = (url: string): IO<Unit, NetError, "net" | "console"> =>
  post(url + "/keys/b", entry.encode({ value: "two" }))
    .andThen(() => post(url + "/keys/a", entry.encode({ value: "one" })))
    .andThen(() => get(url + "/keys/a"))
    .andThen((raw) => print("a =", show(raw)))
    .andThen(() => post(url + "/keys/c", "{}").map(() => "stored?").recover((e) => pure(failure(e))))
    .andThen((r) => print("bad post:", r))
    .andThen(() => get(url + "/keys/zz").map(() => "found?").recover((e) => pure(failure(e))))
    .andThen((r) => print("missing:", r));

export const main: Main = atomically(ref(dict<string, string>()))
  .andThen((store) => withServer(app(store), client))
  .recover(() => print("failed"));
