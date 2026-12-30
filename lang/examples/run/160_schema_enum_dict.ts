// A schema checks what the type says, down to which strings a field may hold.
type Role = "admin" | "user";
type Team = { name: string; roles: Dict<string, Role>; version: "v1" };
const teams = schema<Team>();
const why = (e: DecodeError): string => match(e)
  .case({ tag: "invalid" }, (v) => `invalid ${v.field}`)
  .case({ tag: "wrongType" }, (v) => `wrong type ${v.field}`)
  .else((_) => "bad");
const load = (body: string): IO<Unit, FileError, "fs" | "console"> => Do(function* () {
  yield* writing("team.json", (f) => f.write(body));
  const raw = yield* reading("team.json", (f) => f.read());
  yield* match(teams.decode(raw), {
    ok: (t) => print(teams.encode(t.value), t.value.roles.get("ada").orElse("user")),
    err: (f) => print(why(f.error)),
  });
  return unit;
});
export const main: Main = Do(function* () {
  yield* load('{"name":"core","roles":{"bo":"user","ada":"admin"},"version":"v1"}');
  yield* load('{"name":"core","roles":{"ada":"root"},"version":"v1"}');
  yield* load('{"name":"core","roles":{},"version":"v2"}');
  yield* load('{"name":"core","roles":[],"version":"v1"}');
  return unit;
}).recover((_) => print("file trouble"));
