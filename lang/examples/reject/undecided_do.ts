// expect: nothing says what this `Do` is
const x = Do(function* () {
  return 1;
});
export const main: Main = x.andThen((v) => print(v.show()));
