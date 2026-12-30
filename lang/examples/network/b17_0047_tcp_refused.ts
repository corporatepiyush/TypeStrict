const go = (p: Refined<Int, "Port">): IO<Int, SocketError, "net"> => connecting("127.0.0.1", p, (s) => s.read(1).map((b) => b.length()));
export const main: Main = match(port.parse(1), { some: (p) => go(p.value).map((n) => `got ${n}`).recover((e) => pure(e.tag)).andThen((t) => print(t)), none: () => print("bad") });
