const crlf = utf8("\r\n");
const echo = (s: Socket): IO<Unit, SocketError, "net"> => s.readUntil(crlf, 1000)
  .andThen((line) => s.write(line));
export const main: Main = withListener(echo, (port) => connecting("127.0.0.1", port, (s) => Do(function* () {
  yield* s.write(utf8("hello, socket\r\n"));
  const back = yield* s.readUntil(crlf, 1000);
  yield* print(back.text().orElse("?").trim(), back.length().show(), int32be(258).hex(), sha256(utf8("abc")).hex().slice(0, 16));
  return unit;
}))).recover((e) => print(match(e, { refused: () => "refused", closed: () => "closed", timedOut: () => "timeout", tooLong: () => "long", failed: (f) => f.reason })));
