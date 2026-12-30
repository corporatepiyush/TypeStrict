const describe = (e: FileError): string => match(e, { notFound: () => "not found", denied: () => "denied", io: (x) => "io: " + x.reason });
export const main: Main = reading("missing.txt", (f) => f.readText())
  .andThen((t) => print(t))
  .recover((e) => print(describe(e)));
