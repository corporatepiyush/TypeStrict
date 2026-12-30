// A notes service: HTTP in, PostgreSQL behind. The database connections are owned by worker
// tasks that take jobs from one channel, which is how this language keeps a pool.
import { secret } from "std/secrets";
import { Reply, Request, readRequest, writeReply } from "./http";
import { Login, PgError, Row, query, start } from "./postgres";

type Note = { id: Int; title: string; body: string; created: string };
type NewNote = { title: string; body: string };
type Answer =
  | { tag: "rows"; rows: List<Row> }
  | { tag: "failed"; detail: string };
type Job = { sql: string; params: List<string>; reply: Channel<Answer> };

const newNote = schema<NewNote>();
const note = schema<Note>();
const notes = schema<List<Note>>();

// ---- the database workers ----

const describe = (error: SocketError | PgError): string => match(error, {
  refused: () => "the database refused the connection",
  closed: () => "the database closed the connection",
  timedOut: () => "the database timed out",
  tooLong: () => "a database message was too long",
  failed: (f) => f.reason,
  protocol: (p) => p.detail,
  server: (s) => s.detail,
});

// One connection, serving jobs until it breaks or the channel closes.
const serveJobs = (socket: Socket, jobs: Channel<Job>): IO<Unit, SocketError | PgError, "net" | "task"> =>
  jobs.receive().andThen((next) => match(next, {
    none: () => pure(unit),
    some: (j) => query(socket, j.value.sql, j.value.params)
      .map((rows): Answer => ({ tag: "rows", rows: rows }))
      .recover((e) => match(e)
        .case({ tag: "server" }, (s) => pure<Answer>({ tag: "failed", detail: s.detail }))
        .else((broken) => j.value.reply.send({ tag: "failed", detail: describe(e) }).recover(() => pure(unit))
          .andThen(() => fail(broken))))
      .andThen((answer) => j.value.reply.send(answer).recover(() => pure(unit)))
      .andThen(() => serveJobs(socket, jobs)),
  }));

const worker = (host: string, port: Refined<Int, "Port">, login: Login, jobs: Channel<Job>): IO<Unit, never, "net" | "task" | "random" | "clock" | "console"> =>
  // A9: set per-op timeout on DB sockets so a stalled DB never hangs the worker pool indefinitely
  connecting(host, port, (socket) => socket.timeoutAfter(10000).andThen(() => start(socket, login)).andThen(() => serveJobs(socket, jobs)))
    .recover((e) => print(`database worker: ${describe(e)}; reconnecting`)
      .andThen(() => sleep(200))
      .andThen(() => worker(host, port, login, jobs)));

// A9: fail immediately on closed channel instead of deadlocking forever on reply.receive()
const ask = (jobs: Channel<Job>, sql: string, params: List<string>): IO<Answer, never, "task"> =>
  channel<Answer>(1).andThen((reply) =>
    jobs.send({ sql: sql, params: params, reply: reply }).attempt().andThen((sent) => match(sent, {
      err: () => pure<Answer>({ tag: "failed", detail: "database pool shutting down" }),
      ok: () => reply.receive().map((answer) => answer.orElse({ tag: "failed", detail: "no answer" })),
    })));

// ---- the API ----

const json = (status: Int, reason: string, body: string): Reply =>
  ({ status: status, reason: reason, contentType: "application/json", body: body });
const problem = (status: Int, reason: string): Reply => json(status, reason, `{"error":"${reason}"}`);
const notFound = problem(404, "Not Found");

const column = (row: Row, at: Int): string => row.get(at).andThen((v) => v).orElse("");

const toNote = (row: Row): Note => ({
  id: column(row, 0).parseInt().orElse(0),
  title: column(row, 1),
  body: column(row, 2),
  created: column(row, 3),
});

const answered = (answer: Answer, ok_: (rows: List<Row>) => Reply): Reply => match(answer, {
  rows: (r) => ok_(r.rows),
  failed: (_) => problem(503, "Service Unavailable"),
});

const select = "select id, title, body, to_char(created at time zone 'utc', 'YYYY-MM-DD\"T\"HH24:MI:SS\"Z\"') from notes";

const route = (jobs: Channel<Job>, request: Request): IO<Reply, never, "task"> => {
  const parts = request.path.split("/");
  const root = parts.get(1).orElse("");
  const id = parts.get(2).andThen((p) => p.parseInt()).map((n) => n.show());
  const depth = parts.len();
  return request.method === "GET" && request.path === "/health" ? pure(json(200, "OK", `{"ok":true}`))
    : root !== "notes" || depth > 3 ? pure(notFound)
    : depth === 2 && request.method === "GET"
      // A9: bound GET /notes result size so large tables cannot OOM the server
      ? ask(jobs, `${select} order by id limit 1000`, list<string>()).map((a) => answered(a, (rows) => json(200, "OK", notes.encode(rows.map(toNote)))))
    : depth === 2 && request.method === "POST"
      ? match(newNote.decode(untrustedOf(request.body)), {
          err: (_) => pure(problem(400, "Bad Request")),
          ok: (input) => ask(jobs,
              `insert into notes (title, body) values ($1, $2) returning id, title, body, to_char(created at time zone 'utc', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
              list(input.value.title, input.value.body))
            .map((a) => answered(a, (rows) => rows.get(0)
              .map((r) => json(201, "Created", note.encode(toNote(r))))
              .orElse(problem(500, "Internal Server Error")))),
        })
    : depth === 3 && request.method === "GET"
      ? match(id, {
          none: () => pure(notFound),
          some: (n) => ask(jobs, `${select} where id = $1`, list(n.value))
            .map((a) => answered(a, (rows) => rows.get(0).map((r) => json(200, "OK", note.encode(toNote(r)))).orElse(notFound))),
        })
    : depth === 3 && request.method === "DELETE"
      ? match(id, {
          none: () => pure(notFound),
          some: (n) => ask(jobs, "delete from notes where id = $1 returning id", list(n.value))
            .map((a) => answered(a, (rows) => rows.len() === 0 ? notFound : json(200, "OK", `{"deleted":${n.value}}`))),
        })
    : pure(problem(405, "Method Not Allowed"));
};

// ---- one connection: requests one after another while the client keeps it open ----

const converse_ = (socket: Socket, jobs: Channel<Job>): IO<Unit, SocketError, "net" | "task"> =>
  readRequest(socket).attempt().andThen((read) => match(read, {
    ok: (r) => route(jobs, r.value)
      .andThen((reply) => writeReply(socket, reply, r.value.keepAlive))
      .andThen(() => r.value.keepAlive ? converse_(socket, jobs) : pure(unit)),
    err: (e) => e.error.tag === "bad"
      ? writeReply(socket, problem(e.error.status, e.error.reason), false)
      : pure(unit),
  }));

const serve_ = (socket: Socket, jobs: Channel<Job>): IO<Unit, SocketError, "net" | "task"> =>
  socket.timeoutAfter(10000).andThen(() => converse_(socket, jobs));

// ---- configuration comes from the environment ----

const setting = (name: string, fallback: string): IO<string, never, "env"> =>
  environmentText(name).map((found) => found.orElse(fallback));

const portOf = (text: string, fallback: Int): Option<Refined<Int, "Port">> => port.parse(text.parseInt().orElse(fallback));

const run = (web: Refined<Int, "Port">, host: string, database: Refined<Int, "Port">, login: Login): IO<Unit, SocketError, "net" | "task" | "random" | "clock" | "console"> =>
  channel<Job>(64).andThen((jobs) => scoped((s) => Do(function* () {
    yield* forEach(range(0, 4), (_) => s.fork(worker(host, database, login, jobs))).map((_) => unit);
    yield* print(`listening on http://127.0.0.1:${web.unwrap().show()}`);
    yield* listening(web, (socket) => serve_(socket, jobs));
    return unit;
  })));

export const main: Main = Do(function* () {
  const web = yield* setting("PORT", "8080");
  const host = yield* setting("PGHOST", "127.0.0.1");
  const database = yield* setting("PGPORT", "5432");
  const user = yield* setting("PGUSER", "notes");
  const password = secret(yield* setting("PGPASSWORD", ""));
  const name = yield* setting("PGDATABASE", "notes");
  yield* match(portOf(web, 8080), {
    none: () => print("PORT is not a port"),
    some: (w) => match(portOf(database, 5432), {
      none: () => print("PGPORT is not a port"),
      some: (d) => run(w.value, host, d.value, { user: user, password: password, database: name })
        .recover((e) => print(`cannot serve: ${describe(e)}`)),
    }),
  });
  return unit;
});
