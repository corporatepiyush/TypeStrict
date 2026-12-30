// WebKit JetStream 3.0 / SunSpider: date-format-tofte (JS twin)
const daysLong = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
const daysShort = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const monthsShort = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
const monthsLong = [
  "January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December",
];
const daysSuffix = [
  "st", "nd", "rd", "th", "th", "th", "th",
  "th", "th", "th", "th", "th", "th", "th",
  "th", "th", "th", "th", "th", "th", "st",
  "nd", "rd", "th", "th", "th", "th", "th",
  "th", "th", "st",
];
const monthDays = [31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
const cumMonthDays = [0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334];

const isLeap = (y) => (y % 4 === 0 && y % 100 !== 0) || y % 400 === 0;
const floorDiv7 = (n) => Math.floor(n / 7);
const pad2 = (n) => (n < 10 ? "0" + n : String(n));
const pad3 = (n) => (n < 10 ? "00" + n : n < 100 ? "0" + n : String(n));

function decomposeUtc(epochMs) {
  const totalSec = Math.trunc(epochMs / 1000);
  const secOfDay = totalSec % 86400;
  const days = Math.trunc(totalSec / 86400);
  const z = days + 719468;
  const era = Math.trunc(z / 146097);
  const doe = z - era * 146097;
  const yoe = Math.trunc((doe - Math.trunc(doe / 1460) + Math.trunc(doe / 36524) - Math.trunc(doe / 146096)) / 365);
  const y0 = yoe + era * 400;
  const doy = doe - (365 * yoe + Math.trunc(yoe / 4) - Math.trunc(yoe / 100));
  const mp = Math.trunc((5 * doy + 2) / 153);
  const day = doy - Math.trunc((153 * mp + 2) / 5) + 1;
  const m1 = mp < 10 ? mp + 3 : mp - 9;
  const year = m1 <= 2 ? y0 + 1 : y0;
  return {
    epochMs,
    year,
    month: m1 - 1,
    day,
    weekday: (days + 4) % 7,
    hour: Math.trunc(secOfDay / 3600),
    minute: Math.trunc((secOfDay % 3600) / 60),
    second: secOfDay % 60,
  };
}

const dayOfYear = (d) => cumMonthDays[d.month] + (d.month >= 2 && isLeap(d.year) ? 1 : 0) + (d.day - 1);
const daysInMonth = (d) => (d.month === 1 && isLeap(d.year) ? 29 : monthDays[d.month]);

function isoWeekOf(year, doy, weekday) {
  const leap = isLeap(year) ? 1 : 0;
  const beforeNY = 364 + leap - doy;
  const isoWd = weekday !== 0 ? weekday - 1 : 6;
  const nyWd = (weekday - (doy % 7) + 7) % 7;
  const nyDay = nyWd !== 0 ? nyWd - 1 : 6;
  if (beforeNY <= 2 && isoWd <= 2 - beforeNY) return 1;
  if (doy <= 2 && nyDay >= 4 && doy >= 6 - nyDay) {
    const prevYear = year - 1;
    const prevDoy = isLeap(prevYear) ? 365 : 364;
    const prevDec31Wd = (nyWd + 6) % 7;
    return isoWeekOf(prevYear, prevDoy, prevDec31Wd);
  }
  if (nyDay <= 3) return 1 + floorDiv7(doy + nyDay);
  return 1 + floorDiv7(doy - (7 - nyDay));
}

function swatchBeats(d) {
  const secs = d.hour * 3600 + d.minute * 60 + d.second + 3600;
  let b = Math.floor(secs / 86.4);
  if (b > 1000) b -= 1000;
  if (b < 0) b += 1000;
  return pad3(b);
}

const rfc822 = (d) =>
  `${daysShort[d.weekday]}, ${d.day} ${monthsShort[d.month]} ${d.year} ${pad2(d.hour)}:${pad2(d.minute)}:${pad2(d.second)} -0000`;

function formatChar(d, c) {
  switch (c) {
    case 97: return d.hour > 11 ? "pm" : "am";
    case 65: return d.hour > 11 ? "PM" : "AM";
    case 66: return swatchBeats(d);
    case 100: return pad2(d.day);
    case 68: return daysShort[d.weekday];
    case 70: return monthsLong[d.month];
    case 103: return String(d.hour > 12 ? d.hour - 12 : d.hour);
    case 71: return String(d.hour);
    case 104: return pad2(d.hour > 12 ? d.hour - 12 : d.hour);
    case 72: return pad2(d.hour);
    case 105: return pad2(d.minute);
    case 106: return String(d.day);
    case 108: return daysLong[d.weekday];
    case 76: return isLeap(d.year) ? "1" : "0";
    case 109: return pad2(d.month + 1);
    case 77: return monthsShort[d.month];
    case 110: return String(d.month + 1);
    case 79: return "-0000";
    case 114: return rfc822(d);
    case 83: return daysSuffix[d.day - 1];
    case 115: return pad2(d.second);
    case 116: return String(daysInMonth(d));
    case 85: return String(Math.trunc((d.epochMs + 500) / 1000));
    case 87: return String(isoWeekOf(d.year, dayOfYear(d), d.weekday));
    case 119: return String(d.weekday);
    case 89: return String(d.year);
    case 121: return pad2(d.year % 100);
    case 122: return String(dayOfYear(d));
    default: return String.fromCharCode(c);
  }
}

function formatDate(d, fmt) {
  const out = [];
  for (let i = 0; i < fmt.length; ) {
    const c = fmt[i];
    if (c === 92 && i + 1 < fmt.length) {
      out.push(String.fromCharCode(fmt[i + 1]));
      i += 2;
    } else {
      out.push(formatChar(d, c));
      i += 1;
    }
  }
  return out.join("");
}

function hashBytes(b, h) {
  for (let i = 0; i < b.length; i++) {
    h = (h * 31 + b[i]) & 2147483647;
  }
  return h;
}

const fmtShort = Buffer.from("Y-m-d");
const fmtLong = Buffer.from("l, F d, Y g:i:s A");
const fmtFull = Buffer.from("D, jS M Y H:i:s (\\z=z, \\W=W, \\L=L, \\t=t, @B) | r | y/n/j h:i:s a U w G O");

let totalHash = 439041101;
let totalChars = 0;
let lastSample = "";

for (let r = 8; r > 0; r--) {
  let ms = 1167613871000 + r * 3600000;
  let h = 439041101;
  let chars = 0;
  let sample = "";
  for (let i = 0; i < 4000; i++) {
    const d = decomposeUtc(ms);
    const s1 = formatDate(d, fmtShort);
    const s2 = formatDate(d, fmtLong);
    const s3 = formatDate(d, fmtFull);
    const b1 = Buffer.from(s1);
    const b2 = Buffer.from(s2);
    const b3 = Buffer.from(s3);
    h = (h ^ (b1[6] | (b1[8] << 8)) ^ ((b2[10] << 16) | (b2[11] << 24))) & 2147483647;
    h = hashBytes(b3, h);
    chars += s1.length + s2.length + s3.length;
    if (i === 3999) sample = `${s1} | ${s2} | ${s3}`;
    ms += 84266956;
  }
  totalHash = (totalHash ^ h) & 2147483647;
  totalChars += chars;
  lastSample = sample;
}

console.log(`hash=${totalHash} chars=${totalChars}\n${lastSample}`);
