// A log file read line by line, each line taken apart by a regular expression, folded into a report.
type Totals = { requests: Int; failed: Int; slowest: Int; skipped: Int };
const line = regex("(?<method>\\S+) (?<path>\\S+) (?<status>\\d+) (?<millis>\\d+)ms");
const add = (t: Totals, text: string): Totals => match(line.parse(text), {
  some: (s) => ({
    requests: t.requests + 1,
    failed: s.value.status < 400 ? t.failed : t.failed + 1,
    slowest: t.slowest < s.value.millis ? s.value.millis : t.slowest,
    skipped: t.skipped,
  }),
  none: () => ({ ...t, skipped: t.skipped + 1 }),
});
export const main: Main = Do(function* () {
  yield* writing("access.log", (f) => f.write("GET /a 200 12ms\nPOST /b 500 340ms\nnot a line\nGET /c 404 7ms\n"));
  const start: Totals = { requests: 0, failed: 0, slowest: 0, skipped: 0 };
  const t = yield* foldLines("access.log", start, add);
  yield* print(`${t.requests.show()} requests, ${t.failed.show()} failed, slowest ${t.slowest.show()}ms, ${t.skipped.show()} skipped`);
  return unit;
}).recover((_) => print("no log"));
