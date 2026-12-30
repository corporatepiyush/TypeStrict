const once_ = (s: Socket): IO<Unit, SocketError, "net"> => s.write(utf8("abc\n"));
const all = withListener(once_, (p) => connecting("127.0.0.1", p, (s) => s.readUntil(utf8("|"), 100).map((b) => b.length())));
export const main: Main = all.map((n) => `got ${n}`).recover((e) => pure(e.tag)).andThen((t) => print(t));
