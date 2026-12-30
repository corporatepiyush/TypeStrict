// expect: only plain data can be stored
type P = Refined<Int, "Port">;
export const f = (p: P): IO<Unit, SocketError, "net" | "task"> => channel<Socket>(1).andThen((c) => connecting("127.0.0.1", p, (sock) => c.send(sock).recover((_) => pure(unit))));
export const main: Main = print("x");
