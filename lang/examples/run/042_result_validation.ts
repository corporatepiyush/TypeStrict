type Problem = { tag: "empty" } | { tag: "tooShort"; length: Int } | { tag: "noAt" };
const check = (email: string): Result<string, Problem> =>
  email === "" ? err<Problem>({ tag: "empty" })
  : email.length() < 5 ? err<Problem>({ tag: "tooShort", length: email.length() })
  : email.contains("@") ? ok<string>(email.toUpperCase()) : err<Problem>({ tag: "noAt" });
const describe = (r: Result<string, Problem>): string => match(r, {
  ok: (o) => "ok " + o.value,
  err: (e) => match(e.error, { empty: () => "empty", tooShort: (t) => "too short: " + t.length.show(), noAt: () => "missing @" }),
});
export const main: Main = print(join(list("a@b.co", "", "a@", "hello.com").map((s) => describe(check(s))), "; "));
