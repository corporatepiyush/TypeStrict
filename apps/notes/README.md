# Notes

An HTTP service on PostgreSQL, written in the language from raw TCP upwards.

| File | What |
|---|---|
| `http.ts` | HTTP/1.1: request parsing with size limits, keep-alive, replies |
| `postgres.ts` | protocol version 3: SCRAM-SHA-256, queries with bound parameters |
| `main.ts` | routes, four database worker tasks fed by one channel, configuration |

The test makes a throwaway database cluster, builds the server, drives it and cleans up (`lang/tools/dev/apps.go`):

```sh
cd lang && go run ./tools/dev apps notes
```

`BENCH=1` set for that command adds a load test and `PROFILE=file` a CPU profile. Settings are `PORT`, `PGPORT`, `PGUSER`, `PGPASSWORD`, `PGDATABASE`; the database is reached on 127.0.0.1, without TLS.

## What writing it showed

**Broken, now fixed**, none found by the small examples:
- `check` accepted a program whose Go did not build (two code generation bugs). `check` now compiles the Go.
- A channel inside a record could not be stored, so a job could not carry its reply channel.
- A closed socket's error crashed the connection when its `tag` was read.
- A scope never stopped its tasks when it failed, so a server with workers could not shut down.
- `environment` only reads JSON, so `PORT=18080` was silently ignored. There is now `environmentText`.
- `Request`, `select`, `database` and `int32` were reserved names.
- Nothing produced the `Positive` that the library asks for.

**Still awkward**
- A socket cannot be stored, so a pool is written by hand as worker tasks. It should be a library function.
- Effect lists in signatures are long (`"net" | "task" | "random" | "clock" | "console"`).
- The router is a long chain of conditionals.
- Each job is one query, so there are no database transactions.

**Performance:** under load the CPU profile is system calls and the Go scheduler; the generated code hardly appears.
