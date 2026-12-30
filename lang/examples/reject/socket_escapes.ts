// expect: only plain data may leave a scope
export const leak = (p: Refined<Int, "Port">): IO<Socket, SocketError, "net"> => connecting("127.0.0.1", p, (s) => pure(s));
export const main: Main = print("x");
