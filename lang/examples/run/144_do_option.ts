// `option`: absence anywhere makes the whole block absent.
type Person = { name: string; boss: Option<string> };
const people = list<Person>({ name: "cyd", boss: some("bo") }, { name: "bo", boss: some("ada") }, { name: "ada", boss: none() });
const person = (name: string): Option<Person> => people.find((p) => p.name === name);
const bossOfBoss = (name: string): Option<string> => Do(function* () {
  const me = yield* person(name);
  const first = yield* me.boss;
  const { boss } = yield* person(first);
  return yield* boss;
});
export const main: Main = print(bossOfBoss("cyd").orElse("nobody"), bossOfBoss("bo").orElse("nobody"), bossOfBoss("zed").orElse("nobody"));
