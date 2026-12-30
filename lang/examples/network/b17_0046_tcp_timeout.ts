const silent = (s: Socket): IO<Unit, SocketError, "net"> => s.read(1).map((_) => unit);
const all = withListener(silent, (p) => connecting("127.0.0.1", p, (s) => s.timeoutAfter(30).andThen((_) => s.read(1)).map((b) => b.length())));
export const main: Main = all.map((n) => `got ${n}`).recover((e) => pure(e.tag)).andThen((t) => print(t));
