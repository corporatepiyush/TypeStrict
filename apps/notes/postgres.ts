// A PostgreSQL client: protocol version 3 over TCP, from scratch. Password authentication by
// SCRAM-SHA-256, and queries with their parameters sent apart from the SQL.

export type PgError =
  | { tag: "protocol"; detail: string }
  | { tag: "server"; detail: string };
export type Row = List<Option<string>>;
export type Login = { user: string; password: string; database: string };

type Message = { kind: string; body: Bytes };

const protocol = (detail: string): PgError => ({ tag: "protocol", detail: detail });

const zero = byteOf(0);
const cstring = (text: string): Bytes => utf8(text).concat(zero);
// a number too large for its field writes nothing, and the server refuses the short message
const int32 = (value: Int): Bytes => value.toI32().map(int32be).orElse(noBytes);
const int16 = (value: Int): Bytes => value.toI16().map(int16be).orElse(noBytes);

const frame = (kind: string, body: Bytes): Bytes => utf8(kind).concat(int32(body.length() + 4)).concat(body);

// ---- reading ----

const required = <T>(value: Option<T>, what: string): IO<T, PgError> =>
  match(value, { some: (v) => pure(v.value), none: () => fail(protocol(`missing ${what}`)) });

const receive_ = (socket: Socket): IO<Message, SocketError | PgError, "net"> => Do(function* () {
  const head = yield* socket.readExactly(5);
  const length = yield* required(head.int32At(1), "length");
  const size = yield* required((length - 4).natural(), "a sensible length");
  const body = yield* socket.readExactly(size);
  return { kind: head.slice(0, 1).text().orElse("?"), body: body };
});

// An error is a run of fields, each a letter and a text, closed by a zero.
const errorText = (body: Bytes): string =>
  body.split(zero).find((field) => field.startsWith(utf8("M")))
    .map((field) => field.slice(1, field.length()).text().orElse("error"))
    .orElse("unknown server error");

const expect = (socket: Socket, kind: string): IO<Bytes, SocketError | PgError, "net"> =>
  receive_(socket).andThen((m): IO<Bytes, PgError> =>
    m.kind === kind ? pure(m.body)
    : m.kind === "E" ? fail<PgError>({ tag: "server", detail: errorText(m.body) })
    : fail(protocol(`expected ${kind}, got ${m.kind}`)));

// ---- SCRAM-SHA-256 ----

const attribute = (fields: List<string>, name: string): Option<string> =>
  fields.find((f) => f.startsWith(name)).map((f) => f.slice(name.length(), f.length()));

const authCode = (body: Bytes): Int => body.int32At(0).orElse(-1);

const scram = (socket: Socket, password: string): IO<Unit, SocketError | PgError, "net" | "random"> => Do(function* () {
  const nonce = yield* randomBytes(18);
  const first = `n=,r=${nonce.base64()}`;
  const opening = utf8(`n,,${first}`);
  yield* socket.write(frame("p", cstring("SCRAM-SHA-256").concat(int32(opening.length())).concat(opening)));

  const challenge = yield* expect(socket, "R");
  const serverFirst = challenge.slice(4, challenge.length()).text().orElse("");
  const fields = serverFirst.split(",");
  const combined = yield* required(attribute(fields, "r="), "nonce");
  const salt64 = yield* required(attribute(fields, "s="), "salt");
  const salt = yield* required(fromBase64(salt64), "a readable salt");
  const rounds64 = yield* required(attribute(fields, "i="), "iteration count");
  const rounds = yield* required(rounds64.parseInt(), "a numeric iteration count");
  const times = yield* required(rounds.positive(), "a positive iteration count");
  yield* guard(authCode(challenge) === 11 && combined.startsWith(nonce.base64()), "the server changed the nonce");

  const salted = pbkdf2Sha256(utf8(password), salt, times);
  const clientKey = hmacSha256(salted, utf8("Client Key"));
  const withoutProof = `c=biws,r=${combined}`;
  const transcript = utf8(`${first},${serverFirst},${withoutProof}`);
  const signature = hmacSha256(sha256(clientKey), transcript);
  const proof = clientKey.xor(signature).base64();
  yield* socket.write(frame("p", utf8(`${withoutProof},p=${proof}`)));

  const answer = yield* expect(socket, "R");
  const expected = hmacSha256(hmacSha256(salted, utf8("Server Key")), transcript).base64();
  const verifier = answer.slice(4, answer.length()).text().orElse("");
  yield* guard(authCode(answer) === 12 && verifier.startsWith(`v=${expected}`), "the server does not know the password");
  return unit;
});

const guard = (holds: boolean, detail: string): IO<Unit, PgError> => holds ? pure(unit) : fail(protocol(detail));

// ---- starting a session ----

const untilReady = (socket: Socket): IO<Unit, SocketError | PgError, "net"> =>
  receive_(socket).andThen((m): IO<Unit, SocketError | PgError, "net"> =>
    m.kind === "Z" ? pure(unit)
    : m.kind === "E" ? fail<PgError>({ tag: "server", detail: errorText(m.body) })
    : untilReady(socket));

export const start = (socket: Socket, login: Login): IO<Unit, SocketError | PgError, "net" | "random"> => Do(function* () {
  const settings = int32(196608)
    .concat(cstring("user")).concat(cstring(login.user))
    .concat(cstring("database")).concat(cstring(login.database))
    .concat(zero);
  yield* socket.write(int32(settings.length() + 4).concat(settings));
  const hello = yield* expect(socket, "R");
  const code = authCode(hello);
  yield* code === 10 ? scram(socket, login.password).andThen(() => expect(socket, "R")).andThen(() => pure(unit))
    : code === 0 ? pure(unit)
    : fail(protocol(`unsupported authentication ${code.show()}`));
  yield* untilReady(socket);
  return unit;
});

// ---- queries ----

const parameter = (value: string): Bytes => {
  const bytes = utf8(value);
  return int32(bytes.length()).concat(bytes);
};

const request = (sql: string, params: List<string>): Bytes => joinBytes(list(
  frame("P", zero.concat(cstring(sql)).concat(int16(0))),
  frame("B", zero.concat(zero).concat(int16(0)).concat(int16(params.len()))
    .concat(joinBytes(params.map(parameter))).concat(int16(0))),
  frame("E", zero.concat(int32(0))),
  frame("S", noBytes),
));

// A row: a count, then each value as a length and that many bytes, or -1 for null.
const columns = (body: Bytes, at: Int, left: Int, done: Row): Row =>
  left <= 0 ? done : column(body, at, left, done, body.int32At(at).orElse(-1));
const column = (body: Bytes, at: Int, left: Int, done: Row, size: Int): Row =>
  size < 0
    ? columns(body, at + 4, left - 1, done.append(none()))
    : columns(body, at + 4 + size, left - 1, done.append(body.slice(at + 4, at + 4 + size).text()));

const row = (body: Bytes): Row => columns(body, 2, body.int16At(0).orElse(0), list<Option<string>>());

const collect_ = (socket: Socket, rows: List<Row>, failure: Option<string>): IO<List<Row>, SocketError | PgError, "net"> =>
  receive_(socket).andThen((m): IO<List<Row>, SocketError | PgError, "net"> =>
    m.kind === "D" ? collect_(socket, rows.append(row(m.body)), failure)
    : m.kind === "E" ? collect_(socket, rows, some(errorText(m.body)))
    : m.kind === "Z" ? match(failure, {
        some: (f) => fail<PgError>({ tag: "server", detail: f.value }),
        none: () => pure(rows),
      })
    : collect_(socket, rows, failure));

export const query = (socket: Socket, sql: string, params: List<string>): IO<List<Row>, SocketError | PgError, "net"> =>
  socket.write(request(sql, params)).andThen(() => collect_(socket, list<Row>(), none()));
