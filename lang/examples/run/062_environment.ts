const read = (name: string): IO<Unit, never, "console" | "env"> => environment(name).andThen((v) => match(v, {
  some: () => print(name, "is set"),
  none: () => print(name, "is not set"),
}));
export const main: Main = read("PATH").andThen(() => read("NO_SUCH_VARIABLE_HERE"));
