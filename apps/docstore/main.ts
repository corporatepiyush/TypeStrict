// A document database over HTTP. One task owns the writes: it applies each to the store, puts
// it in a log, and only then publishes the new store. A reader takes the published store, which
// is a value, so it works on a snapshot without holding anything up.
import { type Request, type Reply, type Route, type Params, reply, converse_ } from "../../lang/lib/http";
import { collection, insert, find, sorted, projected, aggregate, updateMany, deleteMany, byId, count, size, ensureIndex, explain, obj, str, num, arr, nul, field, type Collection } from "../../lang/lib/mongo";
import { parse, write, type Json, type Field } from "../../lang/lib/json";

type Store = Dict<string, Collection>;
type Applied = { store: Store; result: Json };
type Job = { operation: Json; answer: Channel<Json> };

const nothing = (): Store => dict<string, Collection>();
const held = (store: Store, name: string): Collection => store.get(name).orElse(collection(list<string>()));
const member = (j: Json, name: string): Json => field(j, name).orElse(nul);
const textOf = (j: Json): string => match(j, {
  str: (s) => s.value,
  _: () => "",
});
const numberOf = (j: Json, otherwise: Int): Int => match(j, {
  num: (n) => n.value.floor().toInt().orElse(otherwise),
  _: () => otherwise,
});
const isObject = (j: Json): boolean => j.tag === "obj";
const one = (name: string, value: Json): Json => obj(list<Field>({ name: name, value: value }));

// what an operation does to the store; the log holds exactly these
const applied = (store: Store, operation: Json): Applied => {
  const kind = textOf(member(operation, "op"));
  const name = textOf(member(operation, "in"));
  const c = held(store, name);
  const filter = member(operation, "filter");
  return kind === "insert"
    ? { store: store.set(name, insert(c, member(operation, "doc"))), result: one("id", num(c.next.toFloat())) }
    : kind === "update"
      ? { store: store.set(name, updateMany(c, filter, member(operation, "update"))), result: one("matched", num(count(c, filter).toFloat())) }
    : kind === "delete"
      ? { store: store.set(name, deleteMany(c, filter)), result: one("deleted", num(count(c, filter).toFloat())) }
    : kind === "index"
      ? { store: store.set(name, ensureIndex(c, textOf(member(operation, "field")))), result: one("indexed", member(operation, "field")) }
      : { store: store, result: one("error", str("no such operation")) };
};
// a line cut short by a crash is expected at the end of a log; any other loss must be said
type Replay = { store: Store; unreadable: Int };
const replayed = (so: Replay, line: string): Replay => match(parse(utf8(line)), {
  ok: (r): Replay => ({ store: applied(so.store, r.value).store, unreadable: so.unreadable }),
  err: (): Replay => ({ store: so.store, unreadable: so.unreadable + 1 }),
});

// ---- the writer ----
const logged = (path: string, operation: Json): IO<boolean, never, "fs"> =>
  appending(path, (f) => f.append(`${write(operation)}\n`)).map((_) => true).recover((e) => pure(false));

const writer = (path: string, jobs: Channel<Job>, published: Ref<Store>, store: Store): IO<Unit, never, "fs" | "task"> =>
  jobs.receive().andThen((next) => match(next, {
    none: () => pure(unit),
    some: (j) => logged(path, j.value.operation).andThen((kept) => {
      const done_ = kept ? applied(store, j.value.operation) : { store: store, result: one("error", str("the log could not be written")) };
      return atomically(published.write(done_.store))
        .andThen((_) => j.value.answer.send(done_.result).recover(() => pure(unit)))
        .andThen((_) => writer(path, jobs, published, done_.store));
    }),
  }));

const submit = (jobs: Channel<Job>, operation: Json): IO<Json, never, "task"> =>
  channel<Json>(1).andThen((answer) =>
    jobs.send({ operation: operation, answer: answer }).recover(() => pure(unit))
      .andThen((_) => answer.receive())
      .map((result_) => result_.orElse(one("error", str("no answer")))));

// ---- the API ----
const json = (status: Int, reason: string, body: Json): Reply => reply(status, reason, "application/json", write(body));
const good = (body: Json): Reply => json(200, "OK", body);
const refused = (why: string): Reply => json(400, "Bad Request", one("error", str(why)));
const missing = json(404, "Not Found", one("error", str("Not Found")));

const named = (params: Params, name: string): string => params.get(name).orElse("");
const given = (source: string): Result<Json, string> => match(parse(utf8(source)), {
  ok: (r) => ok<Json, string>(r.value),
  err: (e) => err<string, Json>(`${e.error.what} at ${e.error.at.show()}`),
});
const bodyOf = (request: Request): Result<Json, string> => request.body.text().map((t) => given(t)).orElse(err<string, Json>("not UTF-8"));
const queryJson = (request: Request, name: string, otherwise: Json): Result<Json, string> =>
  match(request.query.get(name), { some: (s) => given(s.value), none: () => ok<Json, string>(otherwise) });
const queryInt = (request: Request, name: string, otherwise: Int): Int =>
  request.query.get(name).andThen((s) => s.parseInt()).orElse(otherwise);

const answer = <F extends Effect>(input: Result<Json, string>, then: (value: Json) => IO<Reply, never, F>): IO<Reply, never, F> =>
  match(input, { ok: (r) => then(r.value), err: (r) => pure(refused(r.error)) });

// filter, then sort, skip, limit and keep the fields asked for
const selected = (c: Collection, filter: Json, order: Json, skip: Int, limit: Int, fields: Json): Json => {
  const found = find(c, filter);
  const ordered = order.tag === "obj" ? sorted(found, order) : found;
  const page = ordered.drop(skip).take(limit);
  return arr(fields.tag === "obj" ? projected(page, fields) : page);
};
const noFilter: Json = obj(list<Field>());
const operation = (kind: string, name: string, rest: List<Field>): Json =>
  obj(list<Field>({ name: "op", value: str(kind) }, { name: "in", value: str(name) }).concat(rest));

const routes = (published: Ref<Store>, jobs: Channel<Job>): List<Route<"task">> => {
  const reading_ = (params: Params): IO<Collection, never, "task"> =>
    atomically(published.read()).map((store) => held(store, named(params, "name")));
  const route = (method: string, path: string, handle: (request: Request, params: Params) => IO<Reply, never, "task">): Route<"task"> =>
    ({ method: method, path: path, handle: handle });
  return list(
    route("GET", "/health", (request, params) => pure(good(one("ok", { tag: "bool", value: true })))),
    route("GET", "/collections", (request, params) => atomically(published.read()).map((store) =>
      good(obj(store.keys().map((name): Field => ({ name: name, value: num(size(held(store, name)).toFloat()) })))))),
    route("POST", "/collections/:name/docs", (request, params) => answer(bodyOf(request), (doc) =>
      isObject(doc)
        ? submit(jobs, operation("insert", named(params, "name"), list<Field>({ name: "doc", value: doc }))).map((r) => json(201, "Created", r))
        : pure(refused("a document is an object")))),
    route("GET", "/collections/:name/docs", (request, params) => answer(queryJson(request, "filter", noFilter), (filter) =>
      answer(queryJson(request, "sort", nul), (order) => reading_(params).map((c) =>
        good(selected(c, filter, order, queryInt(request, "skip", 0), queryInt(request, "limit", 100), nul)))))),
    route("GET", "/collections/:name/docs/:id", (request, params) => reading_(params).map((c) =>
      named(params, "id").parseInt().andThen((id) => byId(c, id)).map(good).orElse(missing))),
    route("PATCH", "/collections/:name/docs", (request, params) => answer(bodyOf(request), (body) =>
      submit(jobs, operation("update", named(params, "name"), list<Field>({ name: "filter", value: member(body, "filter") }, { name: "update", value: member(body, "update") }))).map(good))),
    route("DELETE", "/collections/:name/docs", (request, params) => answer(queryJson(request, "filter", nul), (filter) =>
      isObject(filter)
        ? submit(jobs, operation("delete", named(params, "name"), list<Field>({ name: "filter", value: filter }))).map(good)
        : pure(refused("say which documents, with ?filter=")))),
    route("POST", "/collections/:name/query", (request, params) => answer(bodyOf(request), (body) => reading_(params).map((c) =>
      good(selected(c, member(body, "filter"), member(body, "sort"), numberOf(member(body, "skip"), 0), numberOf(member(body, "limit"), 100), member(body, "projection")))))),
    route("POST", "/collections/:name/aggregate", (request, params) => answer(bodyOf(request), (body) => reading_(params).map((c) =>
      good(arr(aggregate(c, member(body, "pipeline"))))))),
    route("GET", "/collections/:name/explain", (request, params) => answer(queryJson(request, "filter", noFilter), (filter) =>
      reading_(params).map((c) => good(one("plan", str(explain(c, filter))))))),
    route("PUT", "/collections/:name/indexes/:field", (request, params) =>
      submit(jobs, operation("index", named(params, "name"), list<Field>({ name: "field", value: str(named(params, "field")) }))).map(good)),
  );
};

const setting = (name: string, fallback: string): IO<string, never, "env"> =>
  environmentText(name).map((found) => found.orElse(fallback));

const restored = (path: string): IO<Replay, FileError, "fs"> => {
  const start: Replay = { store: nothing(), unreadable: 0 };
  return exists(path).andThen((there) => there ? foldLines(path, start, replayed) : pure(start));
};

const run = (web: Refined<Int, "Port">, path: string): IO<Unit, SocketError | FileError, "net" | "task" | "fs" | "console"> =>
  Do(function* () {
    const back = yield* restored(path);
    const store = back.store;
    yield* back.unreadable === 0 ? pure(unit) : print(`warning: ${back.unreadable.show()} lines of the log could not be read and were left out`);
    const published = yield* atomically(ref(store));
    const jobs = yield* channel<Job>(64);
    yield* scoped((s) => Do(function* () {
      ignore(yield* s.fork(writer(path, jobs, published, store)));
      yield* print(`listening on http://127.0.0.1:${web.unwrap().show()} with ${store.size().show()} collections`);
      const served = routes(published, jobs);
      yield* listening(web, (socket) => socket.timeoutAfter(10000).andThen(() => converse_(socket, served)));
      return unit;
    }));
    return unit;
  });

export const main: Main = Do(function* () {
  const web = yield* setting("PORT", "8090");
  const path = yield* setting("DATA", "docstore.log");
  yield* match(port.parse(web.parseInt().orElse(8090)), {
    none: () => print("PORT is not a port"),
    some: (w) => run(w.value, path).recover((e) => print("the server could not start")),
  });
  return unit;
});
