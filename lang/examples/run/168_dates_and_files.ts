import { CivilDate, dateOf, hoursOf, instantAt, parseDate, utc, zoneNamed } from "std/time";
const show = (d: CivilDate): string => `${d.iso()} ${d.weekday()}`;
export const main: Main = Do(function* () {
  const t = instantAt(1798376709250);
  const india = zoneNamed("Asia/Kolkata").orElse(utc);
  yield* print(t.iso(), t.at(india).iso(), t.at(india).offsetMinutes().show(), t.plus(hoursOf(25)).since(t).show());
  yield* print(dateOf(2026, 2, 30).map(show).orElse("no such day"));
  yield* print(dateOf(2027, 1, 31).map((d) => show(d.plusMonths(1))).orElse("?"));
  yield* print(parseDate("2026-12-27").map((d) => d.daysUntil(d.plusDays(400)).show()).orElse("?"));
  yield* makeDirectory("tmp_lang_test");
  yield* writing("tmp_lang_test/a.bin", (f) => f.writeBytes(utf8("abc").concat(byteOf(0))));
  const data = yield* reading("tmp_lang_test/a.bin", (f) => f.readBytes());
  yield* renameFile("tmp_lang_test/a.bin", "tmp_lang_test/b.bin");
  const size = yield* fileSize("tmp_lang_test/b.bin");
  yield* print(data.hex(), size.show());
  yield* remove("tmp_lang_test/b.bin");
  yield* remove("tmp_lang_test");
  return unit;
}).recover((_) => print("file error"));
