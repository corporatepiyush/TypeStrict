// A choice between a failing and a succeeding effect, named with its type, is recovered like any
// other; so is a failure recovered twice.
const chosen = (bad: boolean): IO<string, string> => bad ? fail("no") : pure("yes");
const said = (bad: boolean): IO<string> => chosen(bad).recover((m) => pure(m + "!"));
export const main: Main = said(true)
  .andThen((a) => said(false).andThen((b) => print(a, b)))
  .andThen(() => fail("gone").recover((m) => pure(m + "?")).recover((m) => pure(m)).andThen((s) => print(s)));
