// TCP. A socket exists only inside the function it is handed to, which closes it.
type SocketError =
  | { readonly tag: "refused" }
  | { readonly tag: "closed" }
  | { readonly tag: "timedOut" }
  | { readonly tag: "tooLong" }
  | { readonly tag: "failed"; readonly reason: string };
declare const socketBrand: unique symbol;
interface Socket {
  readonly [socketBrand]: true;
  read(atMost: Positive): IO<Bytes, SocketError, "net">; // at least one byte
  readExactly(count: Natural): IO<Bytes, SocketError, "net">;
  readUntil(delimiter: Bytes, limit: Positive): IO<Bytes, SocketError, "net">; // delimiter included
  write(data: Bytes): IO<Unit, SocketError, "net">;
  timeoutAfter(millis: Positive): IO<Unit, never, "net">; // for every read and write from now
}
declare function connecting<A, E, F extends Effect>(
  host: string & NoInfer<Confined<A, E>>, port: Refined<Int, "Port">, use: (socket: Socket) => IO<A, E, F>,
): IO<A, E | SocketError, F | "net">;
// Listens to this machine alone, or to the address in `LANG_LISTEN`. Each connection has its own task; one that fails ends alone.
declare function listening<F extends Effect>(
  port: Refined<Int, "Port">, handle: (socket: Socket) => IO<Unit, SocketError, F>,
): IO<never, SocketError, F | "net">;
// The same on a free port, for exactly as long as `use` runs.
declare function withListener<A, E, F extends Effect, G extends Effect>(
  handle: ((socket: Socket) => IO<Unit, SocketError, F>) & NoInfer<Confined<A, E>>,
  use: (port: Refined<Int, "Port">) => IO<A, E, G>,
): IO<A, E | SocketError, F | G | "net">;
