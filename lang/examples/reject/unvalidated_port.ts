// expect: this has not been checked: a checked "Port" is needed, not a plain `Int`; the
export const main: Main = serve(80, () => pure({ status: 200, body: "" })).map(() => unit).recover(() => print("y"));
