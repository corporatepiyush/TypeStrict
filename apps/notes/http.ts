// HTTP/1.1 over a TCP socket, from scratch: enough of it to serve a small API safely.

export type Request = {
  method: string;
  path: string;
  headers: Dict<string, string>;
  body: Bytes;
  keepAlive: boolean;
};
export type Reply = { status: Int; reason: string; contentType: string; body: string };
export type BadRequest = { tag: "bad"; status: Int; reason: string };

const blankLine = utf8("\r\n\r\n");
const headerLimit: Positive = 16384;
const bodyLimit = 1048576;

const bad = (status: Int, reason: string): BadRequest => ({ tag: "bad", status: status, reason: reason });

// A header is a name, a colon and a value. A length said twice, differently, would be read one
// way here and another by a proxy in front, so such a request is refused (RFC 9112).
type Headers = Option<Dict<string, string>>; // none once a line is not a header
const field_ = (seen: Dict<string, string>, line: string, at: Int): Headers => {
  const written = line.slice(0, at);
  const name = written.toLowerCase();
  const value = line.slice(at + 1, line.length()).trim();
  const clash = name === "content-length" && seen.get(name).map((had) => had !== value).orElse(false);
  return written === "" || written !== written.trim() || clash ? none<Dict<string, string>>() : some(seen.set(name, value));
};
const header = (headers: Headers, line: string): Headers => line === "" ? headers : match(headers, {
  none: () => headers,
  some: (seen) => match(line.indexOf(":"), {
    some: (at) => field_(seen.value, line, at.value),
    none: () => none<Dict<string, string>>(),
  }),
});

// The head of a request: everything before the body.
type Head = { method: string; path: string; headers: Dict<string, string>; keepAlive: boolean };

const parseHead = (text: string): Result<Head, BadRequest> => {
  const lines = text.split("\r\n");
  const words = lines.get(0).orElse("").split(" ");
  const method = words.get(0).orElse("");
  const target = words.get(1).orElse("");
  const version = words.get(2).orElse("");
  const read_ = lines.drop(1).fold(some(dict<string, string>()), header);
  const headers = read_.orElse(dict<string, string>());
  const headed = match(read_, { some: (_) => true, none: () => false });
  const connection = headers.get("connection").map((c) => c.toLowerCase()).orElse("");
  return method === "" || !target.startsWith("/") || !version.startsWith("HTTP/1.") || !headed
    ? err(bad(400, "Bad Request"))
    : ok({
        method: method,
        path: target.split("?").get(0).orElse("/"),
        headers: headers,
        keepAlive: version === "HTTP/1.1" ? connection !== "close" : connection === "keep-alive",
      });
};

// a length is digits alone: no sign, which a number reader would take
const lengthOf = (text: string): Option<Int> =>
  text.startsWith("+") || text.startsWith("-") ? none<Int>() : text.parseInt();
const bodyLength = (head: Head): Result<Natural, BadRequest> =>
  head.headers.get("transfer-encoding").map((_) => err<BadRequest, Natural>(bad(501, "Not Implemented"))).orElse(
    match(head.headers.get("content-length").map((v) => lengthOf(v)).orElse(some(0)), {
      none: () => err<BadRequest, Natural>(bad(400, "Bad Request")),
      some: (n) => bodyLimit < n.value
        ? err<BadRequest, Natural>(bad(413, "Content Too Large"))
        : match(n.value.natural(), {
            some: (size) => ok<Natural, BadRequest>(size.value),
            none: () => err<BadRequest, Natural>(bad(400, "Bad Request")),
          }),
    }),
  );

export const readRequest = (socket: Socket): IO<Request, SocketError | BadRequest, "net"> => Do(function* () {
  const raw = yield* socket.readUntil(blankLine, headerLimit);
  const text = yield* asText(raw);
  const head = yield* lift(parseHead(text));
  const size = yield* lift(bodyLength(head));
  const body = yield* socket.readExactly(size);
  return { method: head.method, path: head.path, headers: head.headers, keepAlive: head.keepAlive, body: body };
});

const asText = (raw: Bytes): IO<string, BadRequest> =>
  match(raw.text(), { some: (t) => pure(t.value), none: () => fail(bad(400, "Bad Request")) });

const lift = <T, E>(result: Result<T, E>): IO<T, E> =>
  match(result, { ok: (r) => pure(r.value), err: (r) => fail(r.error) });

export const writeReply = (socket: Socket, reply: Reply, keepAlive: boolean): IO<Unit, SocketError, "net"> => {
  const body = utf8(reply.body);
  const head = join(list(
    `HTTP/1.1 ${reply.status.show()} ${reply.reason}`,
    `Content-Type: ${reply.contentType}`,
    `Content-Length: ${body.length().show()}`,
    `Connection: ${keepAlive ? "keep-alive" : "close"}`,
    "",
    "",
  ), "\r\n");
  return socket.write(utf8(head).concat(body));
};
