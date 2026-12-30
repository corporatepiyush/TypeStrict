// A password never appears in any output; a session token is issued once per login.
import { Secret, secret } from "std/secrets";
type Attempt_ = { user: string; password: Secret<string> };
type Ticket = { user: string };
const attempt = schema<Attempt_>();
const stored = secret("correct horse");

const grant = (ticket: Once<Ticket>): Response => ({ status: 200, body: `welcome ${ticket.take().user}` });
const deny: Response = { status: 403, body: "denied" };

const app = router(
  route("POST", "/login", (params, request) =>
    pure(match(attempt.decode(request.body), {
      ok: (a) => stored.matches(a.value.password.reveal("checking the login")) ? grant(once({ user: a.value.user })) : deny,
      err: () => deny,
    }))),
);

const tryOne = (url: string, password: string): IO<Unit, never, "net" | "console"> =>
  post(url + "/login", `{"user":"ada","password":"${password}"}`)
    .map(() => "accepted")
    .recover((e) => pure(match(e, { status: (s) => `status ${s.code.show()}`, timeout: () => "timeout", unreachable: () => "unreachable" })))
    .andThen((r) => print(r));

export const main: Main = withServer(app, (url) => tryOne(url, "correct horse").andThen(() => tryOne(url, "guess")))
  .andThen(() => print(attempt.encode({ user: "ada", password: stored })))
  .recover(() => print("failed"));
