// A regular expression is checked while compiling, and its named groups are typed fields.
const date = regex("(?<year>\\d{4})-(?<month>\\d\\d)-(?<day>\\d\\d)");
const mail = regex("(?<name>[\\w.]+)@(?<host>\\w+)\\.(?<domain>\\w+)");
const version = regex("v(?<major>\\d+)\\.(?<minor>-?\\d+)");
const flag = regex("--(?<name>[a-z]+)(=(?<value>.*))?");
export const main: Main = Do(function* () {
  yield* print(date.parse("2026-12-27").map((d) => `${d.day}/${d.month}/${d.year}`).orElse("no"));
  yield* print(date.parse("2026-12-").map((_) => "parsed").orElse("no"), date.parse("2026-12-27x").map((_) => "parsed").orElse("no"));
  yield* print(date.find("due 2026-12-27, then").map((d) => d.day + 1).orElse(0));
  yield* print(mail.parse("ada@example.org").map((m) => `${m.name} at ${m.host} (${m.domain})`).orElse("no"));
  yield* print(version.parse("v1.-2").map((v) => `${v.major} ${v.minor}`).orElse("no"), version.parse("v99999999999999999999.1").map((_) => "parsed").orElse("too big"));
  yield* print(flag.parse("--out=a b").map((f) => `${f.name}:${f.value.orElse("unset")}`).orElse("no"), flag.parse("--all").map((f) => `${f.name}:${f.value.orElse("unset")}`).orElse("no"));
  return unit;
});
