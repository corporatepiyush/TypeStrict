# TypeStrict

A strict, immutable, declarative language with TypeScript's syntax, compiled ahead of time to
Go 1.27. It is a third language: TypeScript is only the surface, Go only the engine.

| Folder | What |
|---|---|
| [`lang/`](lang/README.md) | the language: library types, compiler, run-time, tests and benchmarks |
| [`lang/COMPILER.md`](lang/COMPILER.md) | what the compiler is required to do |
| [`lang/lib/`](lang/lib) | libraries written in the language: JSON, a document store, HTTP |
| [`apps/`](apps) | applications written in the language: a document database server, and HTTP on PostgreSQL |
| [`docs/`](docs) | [the guide](docs/guide.md), the research behind the design |
| [`tools/goaudit`](tools/goaudit/README.md) | a separate tool that reads Go (ours or any) and reports what could be faster or go wrong |

## Running it

A program is one `.ts` file with a `main`:

```ts
const square = (n: Int): Int => n * n;
export const main: Main = print(join(range(1, 6).map(square).map((n) => show(n)), " "));
```

### With Docker

Ubuntu 26.04 with the compiler, the parts of Go 1.27.5 that build what it writes, and TypeScript
7.1.2's checker:

```sh
docker build --load -t typestrict .
```
```sh
docker run --rm -v "$PWD":/work -v typestrict-cache:/root/.cache typestrict run hello.ts
```

`check` in place of `run` only reports mistakes, and `build` prints the Go. The first run compiles
Go's standard library; the `typestrict-cache` volume keeps it for the next ones.

### From source

Needs Go 1.27, Node (to install the checker, for plain `tsc` and for the benchmarks' JavaScript twins) and, for `apps/notes`, PostgreSQL.

```sh
cd lang && npm install
```
```sh
cd lang && go run ./compiler run examples/run/001_hello.ts
```

| From `lang/` | What it does |
|---|---|
| `go run ./tools/dev verify` | everything checked before a commit: no leftover files, then the tests; unchanged programs are skipped (`--all` runs all), and what was built is removed when it passes |
| `go run ./tools/dev run <name>` | the examples whose name holds `<name>` |
| `go run ./tools/dev accept` | what must be accepted or refused, the guide and plain `tsc` |
| `go run ./tools/dev apps docstore` | the document server, end to end |
| `go run ./tools/dev bench` | the workloads against their JavaScript twins |
| `go run ./tools/dev clean` | removes what was built |

On a small machine or in a container, the tools run half as many programs again as it has
processors, and fewer if the memory is short (about 400 MB each); `JOBS=2` sets the number by
hand. The corpus of thousands needs a few GB of disk while it runs; `verify --fast` leaves it out.

The programs that open a local port are in [`lang/examples/network/`](lang/examples/network): they are checked but not run unless `--network` is given, as a sandbox refuses the port.

## Documents

| Document | What |
|---|---|
| [Guide](docs/guide.md), [reference](docs/reference.md) | writing programs |
| [`TypeStrict.d.ts`](TypeStrict.d.ts) | the whole library in one file, for an editor or `tsc` (how to use it is at its top) |
| [Development](docs/development.md) | how the work is done and checked |
| [Harsh reviews](docs/reviews.md) | how the project is attacked |
| [Optimisation](docs/optimisation.md) | the speed that is expected, and the rule of evidence |
| [Open items](issues.md) | not done, or set aside and why |

## Known gaps

- Termination is checked only for functions returning `Total<R>`, and only in simple forms.
- A program's own monad is used through `Do(monad, ...)`; its steps cannot be mixed with `IO`, `Option` or `Result` steps in one block.
- A program cannot call Go packages.
- The generated code has no columnar layouts. All open items are in [issues.md](issues.md).
- Persistent structures rebuild the nodes on the path to a change.
- A run-time trap names the functions it came through and the line each starts on, not the failing line.
- Plain `tsc`, as an editor runs it, checks less than the compiler: an integer is a marked `number` there, so mixing one with a float is caught only by the compiler.
- No TLS. Servers listen to this machine alone unless run with `LANG_LISTEN=0.0.0.0`.
- A run-time failure in deeply recursive code, or a deadlock, is one line and no stack.

## Licence

[MIT](LICENSE).
