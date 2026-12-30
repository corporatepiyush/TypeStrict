export const main: Main = get("http://127.0.0.1:1/")
  .andThen(() => print("unexpected"))
  .recover((e) => match(e, { unreachable: () => print("unreachable"), timeout: () => print("timeout"), status: (s) => print(s.code.show()) }));
