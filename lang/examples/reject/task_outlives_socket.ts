// expect: `s.fork` cannot be used inside `connecting`
type P = Refined<Int, "Port">;
export const f = (p: P): IO<Unit, SocketError, "net" | "task"> => scoped((s) => connecting("127.0.0.1", p, (sock) => s.fork(sock.write(noBytes)).map((_) => unit)));
export const main: Main = print("x");
