import { Secret } from "std/secrets";
type Login = { user: string; key: Secret<string> };
const sc = schema<Login>();
const read = (s: string): Result<Login, DecodeError> => sc.decode(untrustedOf(utf8(s)));
export const main: Main = Do(function* () {
  yield* print(match(read("{\"user\": \"u\", \"key\": \"\"}"), { ok: (v) => sc.encode(v.value), err: (e) => e.error.tag }));
  yield* print(match(read("{\"user\": \"u\", \"key\": \"\"}"), { ok: (v) => v.value.key.matches(""), err: (_) => false }));
  return yield* print(match(read("{\"user\": \"u\", \"key\": \"\"}"), { ok: (v) => v.value.key.reveal("test"), err: (_) => "?" }));
});
