// A PostgreSQL client: protocol version 3 over TCP, from scratch. Password authentication by
// SCRAM-SHA-256 (constant-time verification, bounded PBKDF2 rounds, Secret<string> password),
// and queries with their parameters sent apart from the SQL (`A6`, `A7`, `A8`).
import { type Secret, secret } from "std/secrets";

export type PgError =
  | { tag: "protocol"; detail: string }
  | { tag: "server"; detail: string };
export type Row = List<Option<string>>;
export type Login = { user: string; password: Secret<string>; database: string };

type Message = { kind: string; body: Bytes };

const protocol = (detail: string): PgError => ({ tag: "protocol", detail: detail });

const zero = byteOf(0);
// A6: reject embedded NUL bytes and wire-length integer overflows explicitly
const noNul = (text: string, what: string): Result<Bytes, PgError> =>
  utf8(text).indexOf(zero).map((_) => err<PgError, Bytes>(protocol(`${what} contains a NUL byte`)))
    .orElse(ok<Bytes, PgError>(utf8(text).concat(zero)));
const checkedI32 = (value: Int, what: string): Result<Bytes, PgError> =>
  match(value.toI32(), {
    some: (v) => ok<Bytes, PgError>(int32be(v.value)),
    none: () => err<PgError, Bytes>(protocol(`${what} exceeds 32-bit length`)),
  });
const checkedI16 = (value: Int, what: string): Result<Bytes, PgError> =>
  match(value.toI16(), {
    some: (v) => ok<Bytes, PgError>(int16be(v.value)),
    none: () => err<PgError, Bytes>(protocol(`${what} exceeds 16-bit count`)),
  });
const liftRes = <T>(r: Result<T, PgError>): IO<T, PgError> =>
  match(r, { ok: (v) => pure(v.value), err: (e) => fail(e.error) });

const cstring = (text: string): Bytes => utf8(text).concat(zero);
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

// A7: skip asynchronous NoticeResponse ('N') and ParameterStatus ('S') messages cleanly
const expect = (socket: Socket, kind: string): IO<Bytes, SocketError | PgError, "net"> =>
  receive_(socket).andThen((m): IO<Bytes, SocketError | PgError, "net"> =>
    m.kind === kind ? pure(m.body)
    : m.kind === "N" || m.kind === "S" ? expect(socket, kind)
    : m.kind === "E" ? fail<PgError>({ tag: "server", detail: errorText(m.body) })
    : fail(protocol(`expected ${kind}, got ${m.kind}`)));

// ---- SCRAM-SHA-256 ----

const attribute = (fields: List<string>, name: string): Option<string> =>
  fields.find((f) => f.startsWith(name)).map((f) => f.slice(name.length(), f.length()));

const authCode = (body: Bytes): Int => body.int32At(0).orElse(-1);
const guard = (holds: boolean, detail: string): IO<Unit, PgError> => holds ? pure(unit) : fail(protocol(detail));

const minScramRounds = 4096;
const maxScramRounds = 600000;

const scram = (socket: Socket, password: Secret<string>): IO<Unit, SocketError | PgError, "net" | "random"> => Do(function* () {
  const nonce = yield* randomBytes(18);
  const clientNonce = nonce.base64();
  const first = `n=,r=${clientNonce}`;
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
  // A7: cap PBKDF2 rounds strictly so an untrusted server cannot trigger pbkdf2Sha256 trap DoS
  yield* guard(rounds >= minScramRounds && rounds <= maxScramRounds, "iteration count out of bounds");
  const times = yield* required(rounds.positive(), "a positive iteration count");
  // A7: require non-empty server entropy appended to client nonce
  yield* guard(
    authCode(challenge) === 11 && combined.startsWith(clientNonce) && combined.length() > clientNonce.length(),
    "the server changed or echoed the nonce",
  );

  const salted = pbkdf2Sha256(utf8(password.reveal("SCRAM-SHA-256 authentication")), salt, times);
  const clientKey = hmacSha256(salted, utf8("Client Key"));
  const withoutProof = `c=biws,r=${combined}`;
  const transcript = utf8(`${first},${serverFirst},${withoutProof}`);
  const signature = hmacSha256(sha256(clientKey), transcript);
  const proof = clientKey.xor(signature).base64();
  yield* socket.write(frame("p", utf8(`${withoutProof},p=${proof}`)));

  const answer = yield* expect(socket, "R");
  const expected = hmacSha256(hmacSha256(salted, utf8("Server Key")), transcript);
  const serverFinal = answer.slice(4, answer.length()).text().orElse("");
  const got64 = yield* required(attribute(serverFinal.split(","), "v="), "server verifier");
  const gotBytes = yield* required(fromBase64(got64), "a valid verifier");
  // A7 + RT6: exact constant-time verification over canonical base64 of decoded verifier bytes
  yield* guard(
    authCode(answer) === 12 && secret(expected.base64()).matches(gotBytes.base64()),
    "the server does not know the password",
  );
  return unit;
});

// ---- starting a session ----

const untilReady = (socket: Socket): IO<Unit, SocketError | PgError, "net"> =>
  receive_(socket).andThen((m): IO<Unit, SocketError | PgError, "net"> =>
    m.kind === "Z" ? pure(unit)
    : m.kind === "E" ? fail<PgError>({ tag: "server", detail: errorText(m.body) })
    : untilReady(socket));

const offersScram = (hello: Bytes): boolean =>
  hello.slice(4, hello.length()).split(zero).any((m) => m.text().orElse("") === "SCRAM-SHA-256");

export const start = (socket: Socket, login: Login): IO<Unit, SocketError | PgError, "net" | "random"> => Do(function* () {
  const userC = yield* liftRes(noNul(login.user, "user"));
  const dbC = yield* liftRes(noNul(login.database, "database"));
  const settings = int32(196608)
    .concat(cstring("user")).concat(userC)
    .concat(cstring("database")).concat(dbC)
    .concat(zero);
  const totalLen = yield* liftRes(checkedI32(settings.length() + 4, "startup message"));
  yield* socket.write(totalLen.concat(settings));
  const hello = yield* expect(socket, "R");
  const code = authCode(hello);
  yield* code === 10
    ? guard(offersScram(hello), "server did not offer SCRAM-SHA-256")
        .andThen(() => scram(socket, login.password))
        .andThen(() => expect(socket, "R"))
        .andThen((final_) => guard(authCode(final_) === 0, "server did not confirm authentication"))
    : code === 0 ? pure(unit)
    : fail(protocol(`unsupported authentication ${code.show()}`));
  yield* untilReady(socket);
  return unit;
});

// ---- queries ----

const checkedParam = (value: string): Result<Bytes, PgError> => {
  const bytes = utf8(value);
  return checkedI32(bytes.length(), "parameter").map((len) => len.concat(bytes));
};

const encodeParams = (params: List<string>): Result<Bytes, PgError> =>
  params.fold(ok<List<Bytes>, PgError>(list<Bytes>()), (acc: Result<List<Bytes>, PgError>, p) =>
    acc.andThen((parts) => checkedParam(p).map((enc) => parts.append(enc)))).map(joinBytes);

const buildRequest = (sql: string, params: List<string>): Result<Bytes, PgError> =>
  noNul(sql, "sql").andThen((sqlC) =>
    checkedI16(params.len(), "parameter count").andThen((pCount) =>
      encodeParams(params).andThen((pBytes) => {
        const parseBody = zero.concat(sqlC).concat(int16(0));
        const bindBody = zero.concat(zero).concat(int16(0)).concat(pCount).concat(pBytes).concat(int16(0));
        return checkedI32(parseBody.length() + 4, "parse message").andThen((pLen) =>
          checkedI32(bindBody.length() + 4, "bind message").map((bLen) =>
            joinBytes(list(
              utf8("P").concat(pLen).concat(parseBody),
              utf8("B").concat(bLen).concat(bindBody),
              frame("E", zero.concat(int32(0))),
              frame("S", noBytes),
            ))));
      })));

// A8: strict DataRow decoding — truncated rows or invalid UTF-8 return PgError, never SQL NULL
const columns = (body: Bytes, at: Int, left: Int, done: Row): Result<Row, PgError> =>
  left <= 0 ? ok<Row, PgError>(done)
  : match(body.int32At(at), {
      none: () => err<PgError, Row>(protocol("truncated data row")),
      some: (s) => column(body, at, left, done, s.value),
    });
const column = (body: Bytes, at: Int, left: Int, done: Row, size: Int): Result<Row, PgError> =>
  size === -1 ? columns(body, at + 4, left - 1, done.append(none()))
  : size < 0 || body.length() < at + 4 + size ? err<PgError, Row>(protocol("invalid column length in data row"))
  : match(body.slice(at + 4, at + 4 + size).text(), {
      none: () => err<PgError, Row>(protocol("invalid UTF-8 in data row")),
      some: (t) => columns(body, at + 4 + size, left - 1, done.append(some(t.value))),
    });

const row = (body: Bytes): Result<Row, PgError> =>
  match(body.int16At(0), {
    none: () => err<PgError, Row>(protocol("truncated row header")),
    some: (n) => n.value < 0 ? err<PgError, Row>(protocol("negative column count")) : columns(body, 2, n.value, list<Option<string>>()),
  });

const collect_ = (socket: Socket, rows: List<Row>, failure: Option<string>): IO<List<Row>, SocketError | PgError, "net"> =>
  receive_(socket).andThen((m): IO<List<Row>, SocketError | PgError, "net"> =>
    m.kind === "D" ? liftRes(row(m.body)).andThen((r) => collect_(socket, rows.append(r), failure))
    : m.kind === "E" ? collect_(socket, rows, some(errorText(m.body)))
    : m.kind === "Z" ? match(failure, {
        some: (f) => fail<PgError>({ tag: "server", detail: f.value }),
        none: () => pure(rows),
      })
    : collect_(socket, rows, failure));

export const query = (socket: Socket, sql: string, params: List<string>): IO<List<Row>, SocketError | PgError, "net"> =>
  liftRes(buildRequest(sql, params))
    .andThen((wire) => socket.write(wire))
    .andThen(() => collect_(socket, list<Row>(), none()));
