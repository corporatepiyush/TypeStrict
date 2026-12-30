const echo = (label: string): IO<Unit, never, "console"> => readLine().andThen((line) => match(line, {
  some: (l) => match(schema<string>().decode(l.value), { ok: (o) => print(label, o.value), err: () => print(label, "(not a JSON string)") }),
  none: () => print(label, "end of input"),
}));
export const main: Main = echo("first").andThen(() => echo("second")).andThen(() => echo("third"));
