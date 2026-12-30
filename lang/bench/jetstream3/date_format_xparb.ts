// WebKit JetStream 3.0 / SunSpider: date-format-xparb
// Escape-aware format-string compiler & cached plan executor (leftPad, leap year,
// day-of-year, week-of-year, ordinal suffixes, ISO 8601 & sortable patterns).

type DateParts = {
  readonly epochMs: Int;
  readonly year: Int;
  readonly month: Int;   // 0..11
  readonly day: Int;     // 1..31
  readonly weekday: Int; // 0=Sun..6=Sat
  readonly hour: Int;    // 0..23
  readonly minute: Int;  // 0..59
  readonly second: Int;  // 0..59
  readonly tzOffsetMin: Int;
};

type FormatToken =
  | { readonly tag: "lit"; readonly text: string }
  | { readonly tag: "code"; readonly ch: Int };

type FormatCache = Dict<string, List<FormatToken>>;

const monthNames = list(
  "January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December",
);
const dayNames = list("Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday");
const daysInMonthTbl = list(31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31);

const leftPad = (val: string, size: Int, ch: string): string =>
  val.length() >= size ? val : leftPad(`${ch}${val}`, size, ch);

const isLeapYear = (year: Int): boolean =>
  year.and(3) === 0 && (year % 100 !== 0 || (year % 400 === 0 && year !== 0));

const getDaysInMonth = (d: DateParts): Int =>
  d.month === 1 && isLeapYear(d.year) ? 29 : daysInMonthTbl.at(d.month);

const sumMonths = (i: Int, month: Int, leap: boolean, acc: Int): Int =>
  i >= month ? acc
  : sumMonths(i + 1, month, leap, acc + (i === 1 && leap ? 29 : daysInMonthTbl.at(i)));

const getDayOfYear = (d: DateParts): Int =>
  sumMonths(0, d.month, isLeapYear(d.year), 0) + d.day - 1;

const floorDiv7 = (n: Int): Int => n >= 0 ? n / 7 : (n - 6) / 7;

const getWeekOfYear = (d: DateParts): string => {
  const doy = getDayOfYear(d);
  const nowDay = doy + (4 - d.weekday);
  const jan1Wd = (d.weekday - (doy % 7) + 7) % 7;
  const thenDay = 7 - jan1Wd + 4;
  const wk = floorDiv7(nowDay - thenDay) + 1;
  return leftPad((wk < 1 ? 1 : wk).show(), 2, "0");
};

const getSuffix = (day: Int): string =>
  day === 1 || day === 21 || day === 31 ? "st"
  : day === 2 || day === 22 ? "nd"
  : day === 3 || day === 23 ? "rd"
  : "th";

const getGMTOffset = (tzOffsetMin: Int): string => {
  const sign = tzOffsetMin > 0 ? "-" : "+";
  const absMin = tzOffsetMin < 0 ? 0 - tzOffsetMin : tzOffsetMin;
  return `${sign}${leftPad((absMin / 60).show(), 2, "0")}${leftPad((absMin % 60).show(), 2, "0")}`;
};

const decompose = (epochMs: Int, tzOffsetMin: Int): DateParts => {
  const localSec = epochMs / 1000 - tzOffsetMin * 60;
  const secOfDay = localSec % 86400;
  const days = localSec / 86400;
  const z = days + 719468;
  const era = z / 146097;
  const doe = z - era * 146097;
  const yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
  const y0 = yoe + era * 400;
  const doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
  const mp = (5 * doy + 2) / 153;
  const day = doy - (153 * mp + 2) / 5 + 1;
  const m1 = mp < 10 ? mp + 3 : mp - 9;
  const year = m1 <= 2 ? y0 + 1 : y0;
  return {
    epochMs: epochMs,
    year: year,
    month: m1 - 1,
    day: day,
    weekday: (days + 4) % 7,
    hour: secOfDay / 3600,
    minute: (secOfDay % 3600) / 60,
    second: secOfDay % 60,
    tzOffsetMin: tzOffsetMin,
  };
};

const isFormatCode = (c: Int): boolean =>
  c === 100 || c === 68 || c === 106 || c === 108 || c === 83 || c === 119 || c === 122 || c === 87
  || c === 70 || c === 109 || c === 77 || c === 110 || c === 116 || c === 76 || c === 89 || c === 121
  || c === 97 || c === 65 || c === 103 || c === 71 || c === 104 || c === 72 || c === 105 || c === 115
  || c === 79 || c === 84 || c === 90;

const flushLit = (acc: List<FormatToken>, lit: string): List<FormatToken> =>
  lit.length() === 0 ? acc : acc.append({ tag: "lit", text: lit });

// Escape-aware format string compiler (equivalent to Date.createNewFormat)
const compileLoop = (b: Bytes, i: Int, special: boolean, lit: string, acc: List<FormatToken>): List<FormatToken> => {
  const c = b.at(i).orElse(0);
  const s = b.slice(i, i + 1).text().orElse("");
  return i >= b.length() ? flushLit(acc, lit)
    : !special && c === 92 ? compileLoop(b, i + 1, true, lit, acc)
    : special ? compileLoop(b, i + 1, false, `${lit}${s}`, acc)
    : isFormatCode(c) ? compileLoop(b, i + 1, false, "", flushLit(acc, lit).append({ tag: "code", ch: c }))
    : compileLoop(b, i + 1, false, `${lit}${s}`, acc);
};

const compileFormat = (fmt: string): List<FormatToken> =>
  compileLoop(utf8(fmt), 0, false, "", list<FormatToken>());

const evalCode = (d: DateParts, c: Int): string => {
  const h12 = d.hour % 12 !== 0 ? d.hour % 12 : 12;
  return c === 100 ? leftPad(d.day.show(), 2, "0")                      // d
    : c === 68 ? dayNames.at(d.weekday).slice(0, 3)                     // D
    : c === 106 ? d.day.show()                                          // j
    : c === 108 ? dayNames.at(d.weekday)                                // l
    : c === 83 ? getSuffix(d.day)                                       // S
    : c === 119 ? d.weekday.show()                                      // w
    : c === 122 ? getDayOfYear(d).show()                                // z
    : c === 87 ? getWeekOfYear(d)                                       // W
    : c === 70 ? monthNames.at(d.month)                                 // F
    : c === 109 ? leftPad((d.month + 1).show(), 2, "0")                 // m
    : c === 77 ? monthNames.at(d.month).slice(0, 3)                     // M
    : c === 110 ? (d.month + 1).show()                                  // n
    : c === 116 ? getDaysInMonth(d).show()                              // t
    : c === 76 ? (isLeapYear(d.year) ? "1" : "0")                       // L
    : c === 89 ? d.year.show()                                          // Y
    : c === 121 ? leftPad((d.year % 100).show(), 2, "0")                // y
    : c === 97 ? (d.hour < 12 ? "am" : "pm")                            // a
    : c === 65 ? (d.hour < 12 ? "AM" : "PM")                            // A
    : c === 103 ? h12.show()                                            // g (xparb: 1..12)
    : c === 71 ? d.hour.show()                                          // G
    : c === 104 ? leftPad(h12.show(), 2, "0")                           // h (xparb: 01..12)
    : c === 72 ? leftPad(d.hour.show(), 2, "0")                         // H
    : c === 105 ? leftPad(d.minute.show(), 2, "0")                      // i
    : c === 115 ? leftPad(d.second.show(), 2, "0")                      // s
    : c === 79 ? getGMTOffset(d.tzOffsetMin)                            // O
    : c === 84 ? (d.tzOffsetMin === 0 ? "UTC" : "EST")                  // T
    : c === 90 ? (d.tzOffsetMin * -60).show()                           // Z
    : "";
};

const runPlan = (d: DateParts, plan: List<FormatToken>): string =>
  join(plan.map((tok) => match(tok, { lit: (x) => x.text, code: (x) => evalCode(d, x.ch) })), "");

type FormatResult = { readonly text: string; readonly cache: FormatCache };

const dateFormat = (d: DateParts, fmt: string, cache: FormatCache): FormatResult =>
  match(cache.get(fmt), {
    some: (p) => ({ text: runPlan(d, p.value), cache: cache }),
    none: () => {
      const plan = compileFormat(fmt);
      return { text: runPlan(d, plan), cache: cache.set(fmt, plan) };
    },
  });

const patterns = list(
  "Y-m-d H:i:s",
  "Y-m-d",
  "n/j/Y",
  "l, F d, Y",
  "l, F d, Y g:i:s A",
  "F d",
  "g:i A",
  "g:i:s A",
  "Y-m-d\\TH:i:s",
  "Y-m-d H:i:sO",
  "F, Y",
  "D, jS M y \\w\\k W \\d\\a\\y z \\L=L \\t=t h:i:s a G T Z",
);

const hashBytes = (b: Bytes, i: Int, h: Int): Int =>
  i >= b.length() ? h : hashBytes(b, i + 1, (h * 31 + b.at(i).orElse(0)).and(2147483647));

type StepRes = { readonly hash: Int; readonly chars: Int; readonly cache: FormatCache; readonly sample: string };

const stepBody = (i: Int, limit: Int, ms: Int, h: Int, chars: Int, cache: FormatCache, sample: string): StepRes => {
  const tz = i % 2 === 0 ? 0 : 300;
  const d = decompose(ms, tz);
  const r1 = dateFormat(d, "Y-m-d", cache);
  const r2 = dateFormat(d, "l, F d, Y g:i:s A", r1.cache);
  const extraPat = patterns.at(i % 12);
  const r3 = dateFormat(d, extraPat, r2.cache);
  const b1 = utf8(r1.text);
  const b2 = utf8(r2.text);
  const b3 = utf8(r3.text);
  const h1 = h.xor(b1.at(6).orElse(0).or(b1.at(8).orElse(0).shiftLeft(8)))
    .xor(b2.at(10).orElse(0).shiftLeft(16).or(b2.at(11).orElse(0).shiftLeft(24)))
    .and(2147483647);
  const h2 = hashBytes(b3, 0, h1);
  const nextSample = i === limit - 1 ? `${r1.text} | ${r2.text} | ${r3.text}` : sample;
  return stepLoop(i + 1, limit, ms + 84266956, h2, chars + r1.text.length() + r2.text.length() + r3.text.length(), r3.cache, nextSample);
};

const stepLoop = (i: Int, limit: Int, ms: Int, h: Int, chars: Int, cache: FormatCache, sample: string): StepRes =>
  i >= limit ? { hash: h, chars: chars, cache: cache, sample: sample }
    : stepBody(i, limit, ms, h, chars, cache, sample);

const roundsStep = (r: Int, totalHash: Int, totalChars: Int): string => {
  const res = stepLoop(0, 6000, 1167613871000 + r * 3600000, 439041101, 0, dict<string, List<FormatToken>>(), "");
  return rounds(r - 1, totalHash.xor(res.hash).and(2147483647), totalChars + res.chars, res.cache.size(), res.sample);
};

const rounds = (r: Int, totalHash: Int, totalChars: Int, lastCached: Int, lastSample: string): string =>
  r <= 0
    ? `hash=${totalHash.show()} chars=${totalChars.show()} cached=${lastCached.show()}\n${lastSample}`
    : roundsStep(r, totalHash, totalChars);

export const main: Main = rounds(12, 439041101, 0, 0, "");
