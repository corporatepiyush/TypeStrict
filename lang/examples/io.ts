// Effects are values, errors are typed, outside data goes through a schema.
type Failure = FileError | DecodeError | NetError;

const config = schema<{ host: string; port: Refined<Int, "Port"> }>();

const load = (path: string): IO<string, Failure, "fs"> =>
  reading(path, (file) =>
    file.read().andThen((raw) =>
      match(config.decode(raw), {
        ok: (c) => pure(c.value.host),
        err: (e) => fail<DecodeError>(e.error),
      }),
    ),
  );

const both_ = scoped((scope) =>
  scope.fork(load("a.json")).andThen((a) => scope.fork(load("b.json")).andThen((b) => a.join().andThen((x) => b.join().map((y) => x + y)))),
);

const counter = atomically(ref(0).andThen((n) => n.update((v) => v + 1).andThen(() => n.read())));

export const main: Main = Do(function* () {
  const hosts = yield* both_;
  const count = yield* counter;
  return yield* print(hosts, count.show());
}).recover(() => print("could not load"));
