// Modules: `import` brings in values and types, and a module keeps to itself what it does
// not export. Here that makes `AccountId` abstract, as sealing does in ML.
import { open as openAccount, show, byName, type AccountId } from "./lib/account";
import * as Queue from "./lib/queue";

const empty = "nobody";
const first = (ids: List<AccountId>): string =>
  match(view(ids.sortBy(byName)), { nil: () => empty, cons: (c) => show(c.head) });

export const main: Main = Do(function* () {
  const q = Queue.open(list("cyd", "al", "bob", "ada"));
  yield* print(Queue.names(q), first(q.back), first(list<AccountId>()));
  yield* print(openAccount("zed").map(show).orElse("refused"), openAccount("no").map(show).orElse("refused"));
  return unit;
});
