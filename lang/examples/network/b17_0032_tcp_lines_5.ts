const echo = (s: Socket): IO<Unit, SocketError, "net"> => s.readUntil(utf8("\n"), 1000).andThen((line) => s.write(utf8("> ").concat(line)).andThen((_) => echo(s)));
const ask = (s: Socket, text: string): IO<string, SocketError, "net"> => s.write(utf8(`${text}\n`)).andThen((_) => s.readUntil(utf8("\n"), 1000)).map((b) => b.text().orElse("?"));
const all = withListener(echo, (p) => connecting("127.0.0.1", p, (s) => Do(function* () {
  const r0 = yield* ask(s, "é😀");
  const r1 = yield* ask(s, "日本");
  const r2 = yield* ask(s, "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx");
  const r3 = yield* ask(s, "é😀");
  return yield* print(join(list(r0, r1, r2, r3), ""));
})));
export const main: Main = all.recover((e) => print(e.tag));
