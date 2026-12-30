// HTTP/1.1 over a TCP socket: query strings, percent-encoding, chunked request bodies, routes
// with named segments, HEAD and OPTIONS, and validators so a client need not fetch twice.

export type Request = {
  method: string;
  path: string;
  query: Dict<string, string>;
  headers: Dict<string, string>;
  body: Bytes;
  keepAlive: boolean;
};
export type Reply = { status: Int; reason: string; contentType: string; body: string; extra: List<string> };
export type BadRequest = { tag: "bad"; status: Int; reason: string };
export type Failure = SocketError | BadRequest;

const blankLine = utf8("\r\n\r\n");
const lineEnd = utf8("\r\n");
const headerLimit: Positive = 16384;
const chunkLineLimit: Positive = 128;
const bodyLimit = 8388608;

export const reply = (status: Int, reason: string, contentType: string, body: string): Reply =>
  ({ status: status, reason: reason, contentType: contentType, body: body, extra: list<string>() });
const bad = (status: Int, reason: string): BadRequest => ({ tag: "bad", status: status, reason: reason });
const malformed = bad(400, "Bad Request");
const tooLarge = bad(413, "Content Too Large");

// ---- percent-encoding ----
const hexDigit = (c: Int): Int =>
  c >= 48 && c <= 57 ? c - 48
  : c >= 97 && c <= 102 ? c - 87
  : c >= 65 && c <= 70 ? c - 55
  : -1;
const byteAt = (data: Bytes, i: Int): Int => data.at(i).orElse(0);
const decodedFrom = (data: Bytes, i: Int, from: Int, parts: List<Bytes>): Bytes => {
  const c = byteAt(data, i);
  const high = c === 37 ? hexDigit(byteAt(data, i + 1)) : -1;
  const low = c === 37 ? hexDigit(byteAt(data, i + 2)) : -1;
  return data.length() <= i ? joinBytes(parts.append(data.slice(from, i)))
    : high >= 0 && low >= 0
      ? decodedFrom(data, i + 3, i + 3, parts.append(data.slice(from, i)).append(byteOf((high * 16 + low).toByteWrapping())))
      : decodedFrom(data, i + 1, from, parts);
};
// `+` is a space in a query, not in a path
export const decoded = (s: string, form: boolean): string => {
  const spaced = form ? s.replace("+", " ") : s;
  return spaced.contains("%") ? decodedFrom(utf8(spaced), 0, 0, list<Bytes>()).text().orElse(spaced) : spaced;
};
const queryOf = (text: string): Dict<string, string> =>
  text.split("&").fold(dict<string, string>(), (seen: Dict<string, string>, pair) => {
    const at = pair.indexOf("=").orElse(pair.length());
    const name = decoded(pair.slice(0, at), true);
    return name === "" ? seen : seen.set(name, decoded(pair.slice(at + 1, pair.length()), true));
  });

// ---- reading a request ----
// The two headers that say where a body ends. One that says it twice, differently, would be
// read one way here and another by a proxy in front, so such a request is refused (RFC 9112).
const framing = (name: string): boolean => name === "content-length" || name === "transfer-encoding";
type Headers = Option<Dict<string, string>>; // none once a line is not a header
const field_ = (seen: Dict<string, string>, line: string, at: Int): Headers => {
  const written = line.slice(0, at);
  const name = written.toLowerCase();
  const value = line.slice(at + 1, line.length()).trim();
  const clash = framing(name) && seen.get(name).map((had) => had !== value || name === "transfer-encoding").orElse(false);
  return written === "" || written !== written.trim() || clash ? none<Dict<string, string>>() : some(seen.set(name, value));
};
const header = (headers: Headers, line: string): Headers => line === "" ? headers : match(headers, {
  none: () => headers,
  some: (seen) => match(line.indexOf(":"), {
    some: (at) => field_(seen.value, line, at.value),
    none: () => none<Dict<string, string>>(),
  }),
});

type Head = { method: string; path: string; query: Dict<string, string>; headers: Dict<string, string>; keepAlive: boolean };

const parseHead = (text: string): Result<Head, BadRequest> => {
  const lines = text.split("\r\n");
  const words = lines.get(0).orElse("").split(" ");
  const method = words.get(0).orElse("");
  const target = words.get(1).orElse("");
  const version = words.get(2).orElse("");
  const read_ = lines.drop(1).fold(some(dict<string, string>()), header);
  const headers = read_.orElse(dict<string, string>());
  const connection = headers.get("connection").map((c) => c.toLowerCase()).orElse("");
  const mark = target.indexOf("?").orElse(target.length());
  const twice = match(headers.get("content-length"), {
    some: (_) => match(headers.get("transfer-encoding"), { some: (_) => true, none: () => false }),
    none: () => false,
  });
  const headed = match(read_, { some: (_) => true, none: () => false });
  return method === "" || !target.startsWith("/") || !version.startsWith("HTTP/1.") || !headed || twice
    ? err<BadRequest, Head>(malformed)
    : ok<Head, BadRequest>({
        method: method,
        path: decoded(target.slice(0, mark), false),
        query: queryOf(target.slice(mark + 1, target.length())),
        headers: headers,
        keepAlive: version === "HTTP/1.1" ? connection !== "close" : connection === "keep-alive",
      });
};

const hexNumber = (text: Bytes, i: Int, total: Int): Int => {
  const d = hexDigit(byteAt(text, i));
  return d < 0 || bodyLimit < total ? total : hexNumber(text, i + 1, total * 16 + d);
};
const fail_ = <T>(error: BadRequest): IO<T, BadRequest> => fail(error);
const hexEnd = (text: Bytes, i: Int): Int => hexDigit(byteAt(text, i)) < 0 ? i : hexEnd(text, i + 1);
// what may follow the size: the line's end, or an extension after `;`
const sizeLine = (line: Bytes): boolean => {
  const end = hexEnd(line, 0);
  const next = byteAt(line, end);
  return end > 0 && (next === 13 || next === 59 || next === 32 || next === 9 || line.length() === end);
};
// after the last chunk come header lines, if any, and an empty one; all are read, or the next
// request on the connection would begin among them
const trailers = (socket: Socket, left: Int): IO<Unit, Failure, "net"> =>
  socket.readUntil(lineEnd, chunkLineLimit).andThen((line) =>
    line === lineEnd || line.length() === 0 ? pure(unit)
    : left <= 0 ? fail_<Unit>(tooLarge)
    : trailers(socket, left - 1));

// each chunk is its length in hexadecimal, its bytes, and a line end; an empty one ends them
const chunked = (socket: Socket, parts: List<Bytes>, size: Int): IO<Bytes, Failure, "net"> =>
  socket.readUntil(lineEnd, chunkLineLimit).andThen((line) => {
    const length = hexNumber(line, 0, 0);
    return !sizeLine(line) ? fail_<Bytes>(malformed)
      : bodyLimit < size + length ? fail_<Bytes>(tooLarge)
      : length === 0 ? trailers(socket, 32).map((_) => joinBytes(parts))
      : match(length.natural(), {
          some: (n) => socket.readExactly(n.value).andThen((data) =>
            socket.readExactly(2).andThen((end) => end === lineEnd
              ? chunked(socket, parts.append(data), size + length)
              : fail_<Bytes>(malformed))),
          none: () => fail_<Bytes>(malformed),
        });
  });

const lengthOf = (text: string): Option<Int> =>
  text.startsWith("+") || text.startsWith("-") ? none<Int>() : text.parseInt();
const sized = (socket: Socket, head: Head): IO<Bytes, Failure, "net"> =>
  match(head.headers.get("content-length").map((v) => lengthOf(v)).orElse(some(0)), {
    none: () => fail_<Bytes>(malformed),
    some: (n) => bodyLimit < n.value ? fail_<Bytes>(tooLarge) : match(n.value.natural(), {
      some: (length) => socket.readExactly(length.value),
      none: () => fail_<Bytes>(malformed),
    }),
  });

const bodyOf = (socket: Socket, head: Head): IO<Bytes, Failure, "net"> =>
  match(head.headers.get("transfer-encoding"), {
    some: (t) => t.value.toLowerCase() === "chunked" ? chunked(socket, list<Bytes>(), 0) : fail_<Bytes>(bad(501, "Not Implemented")),
    none: () => sized(socket, head),
  });

const asText = (raw: Bytes): IO<string, BadRequest> =>
  match(raw.text(), { some: (t) => pure(t.value), none: () => fail_<string>(malformed) });
const lift = (result_: Result<Head, BadRequest>): IO<Head, BadRequest> =>
  match(result_, { ok: (r) => pure(r.value), err: (r) => fail_<Head>(r.error) });

export const readRequest = (socket: Socket): IO<Request, Failure, "net"> => Do(function* () {
  const raw = yield* socket.readUntil(blankLine, headerLimit);
  const text = yield* asText(raw);
  const head = yield* lift(parseHead(text));
  const body = yield* bodyOf(socket, head);
  return { method: head.method, path: head.path, query: head.query, headers: head.headers, keepAlive: head.keepAlive, body: body };
});

// ---- writing a reply ----
export const writeReply = (socket: Socket, answer: Reply, keepAlive: boolean, headOnly: boolean): IO<Unit, SocketError, "net"> => {
  const body = utf8(answer.body);
  const head = join(list(
    `HTTP/1.1 ${answer.status.show()} ${answer.reason}`,
    `Content-Type: ${answer.contentType}`,
    `Content-Length: ${body.length().show()}`,
    `Connection: ${keepAlive ? "keep-alive" : "close"}`,
  ).concat(answer.extra).concat(list("", "")), "\r\n");
  return socket.write(headOnly ? utf8(head) : utf8(head).concat(body));
};

// a reply to GET gets a validator, and a client that already has it gets no body
const validated = (request: Request, answer: Reply): Reply => {
  const tag = `"${sha256(utf8(answer.body)).hex().slice(0, 16)}"`;
  const extra = answer.extra.append(`ETag: ${tag}`);
  return !(request.method === "GET" || request.method === "HEAD") || answer.status !== 200 ? answer
    : request.headers.get("if-none-match").map((had) => had === tag).orElse(false)
      ? { status: 304, reason: "Not Modified", contentType: answer.contentType, body: "", extra: extra }
      : { status: answer.status, reason: answer.reason, contentType: answer.contentType, body: answer.body, extra: extra };
};

// ---- routes: `/collections/:name/docs/:id` ----
export type Params = Dict<string, string>;
export type Route<F extends Effect> = {
  method: string;
  path: string;
  handle: (request: Request, params: Params) => IO<Reply, never, F>;
};

const matched = (pattern: List<string>, parts: List<string>): Option<Params> =>
  pattern.len() !== parts.len() ? none<Params>() : pattern.enumerate().fold(some(dict<string, string>()), (found: Option<Params>, e) => match(found, {
    none: () => found,
    some: (seen) => e.item.startsWith(":") ? some(seen.value.set(e.item.slice(1, e.item.length()), parts.at(e.index)))
      : e.item === parts.at(e.index) ? found
      : none<Params>(),
  }));

export const dispatch = <F extends Effect>(routes: List<Route<F>>, request: Request): IO<Reply, never, F> => {
  const parts = request.path.split("/");
  const here = routes.filter((r) => match(matched(r.path.split("/"), parts), { some: () => true, none: () => false }));
  const wanted = request.method === "HEAD" ? "GET" : request.method;
  const allow = `Allow: ${join(here.map((r) => r.method).append("OPTIONS"), ", ")}`;
  return match(here.find((r) => r.method === wanted), {
    some: (r) => r.value.handle(request, matched(r.value.path.split("/"), parts).orElse(dict<string, string>()))
      .map((answer) => validated(request, answer)),
    none: () => pure<Reply>(
      here.len() === 0 ? reply(404, "Not Found", "application/json", "{\"error\":\"Not Found\"}")
      : {
          status: request.method === "OPTIONS" ? 204 : 405,
          reason: request.method === "OPTIONS" ? "No Content" : "Method Not Allowed",
          contentType: "application/json",
          body: request.method === "OPTIONS" ? "" : "{\"error\":\"Method Not Allowed\"}",
          extra: list(allow),
        }),
  });
};

// one connection: requests one after another while the client keeps it open
export const converse_ = <F extends Effect>(socket: Socket, routes: List<Route<F>>): IO<Unit, SocketError, F | "net"> =>
  readRequest(socket).attempt().andThen((read) => match(read, {
    ok: (r) => dispatch(routes, r.value)
      .andThen((answer) => writeReply(socket, answer, r.value.keepAlive, r.value.method === "HEAD"))
      .andThen(() => r.value.keepAlive ? converse_(socket, routes) : pure(unit)),
    err: (e) => match(e.error, {
      bad: (b) => writeReply(socket, reply(b.status, b.reason, "application/json", `{"error":"${b.reason}"}`), false, false),
      _: () => pure(unit),
    }),
  }));
