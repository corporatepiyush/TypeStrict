// WebKit JetStream 3.0 / SunSpider: date-format-xparb (JS twin)
const monthNames = [
  "January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December",
];
const dayNames = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
const daysInMonthTbl = [31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];

function leftPad(val, size, ch) {
  let res = String(val);
  while (res.length < size) res = ch + res;
  return res;
}

const isLeapYear = (year) => (year & 3) === 0 && (year % 100 !== 0 || (year % 400 === 0 && year !== 0));
const getDaysInMonth = (d) => (d.month === 1 && isLeapYear(d.year) ? 29 : daysInMonthTbl[d.month]);

function getDayOfYear(d) {
  const leap = isLeapYear(d.year);
  let num = 0;
  for (let i = 0; i < d.month; i++) num += i === 1 && leap ? 29 : daysInMonthTbl[i];
  return num + d.day - 1;
}

function getWeekOfYear(d) {
  const doy = getDayOfYear(d);
  const nowDay = doy + (4 - d.weekday);
  const jan1Wd = (d.weekday - (doy % 7) + 7) % 7;
  const thenDay = 7 - jan1Wd + 4;
  const wk = Math.floor((nowDay - thenDay) / 7) + 1;
  return leftPad(wk < 1 ? 1 : wk, 2, "0");
}

function getSuffix(day) {
  if (day === 1 || day === 21 || day === 31) return "st";
  if (day === 2 || day === 22) return "nd";
  if (day === 3 || day === 23) return "rd";
  return "th";
}

function getGMTOffset(tzOffsetMin) {
  const sign = tzOffsetMin > 0 ? "-" : "+";
  const absMin = tzOffsetMin < 0 ? -tzOffsetMin : tzOffsetMin;
  return sign + leftPad(Math.trunc(absMin / 60), 2, "0") + leftPad(absMin % 60, 2, "0");
}

function decompose(epochMs, tzOffsetMin) {
  const localSec = Math.trunc(epochMs / 1000) - tzOffsetMin * 60;
  const secOfDay = localSec % 86400;
  const days = Math.trunc(localSec / 86400);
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
    tzOffsetMin,
  };
}

const codeSet = new Set([100, 68, 106, 108, 83, 119, 122, 87, 70, 109, 77, 110, 116, 76, 89, 121, 97, 65, 103, 71, 104, 72, 105, 115, 79, 84, 90]);

function compileFormat(fmt) {
  const tokens = [];
  let special = false;
  let lit = "";
  for (let i = 0; i < fmt.length; i++) {
    const c = fmt.charCodeAt(i);
    if (!special && c === 92) {
      special = true;
    } else if (special) {
      special = false;
      lit += fmt[i];
    } else if (codeSet.has(c)) {
      if (lit.length > 0) { tokens.push({ tag: "lit", text: lit }); lit = ""; }
      tokens.push({ tag: "code", ch: c });
    } else {
      lit += fmt[i];
    }
  }
  if (lit.length > 0) tokens.push({ tag: "lit", text: lit });
  return tokens;
}

function evalCode(d, c) {
  const h12 = d.hour % 12 !== 0 ? d.hour % 12 : 12;
  switch (c) {
    case 100: return leftPad(d.day, 2, "0");
    case 68: return dayNames[d.weekday].slice(0, 3);
    case 106: return String(d.day);
    case 108: return dayNames[d.weekday];
    case 83: return getSuffix(d.day);
    case 119: return String(d.weekday);
    case 122: return String(getDayOfYear(d));
    case 87: return getWeekOfYear(d);
    case 70: return monthNames[d.month];
    case 109: return leftPad(d.month + 1, 2, "0");
    case 77: return monthNames[d.month].slice(0, 3);
    case 110: return String(d.month + 1);
    case 116: return String(getDaysInMonth(d));
    case 76: return isLeapYear(d.year) ? "1" : "0";
    case 89: return String(d.year);
    case 121: return leftPad(d.year % 100, 2, "0");
    case 97: return d.hour < 12 ? "am" : "pm";
    case 65: return d.hour < 12 ? "AM" : "PM";
    case 103: return String(h12);
    case 71: return String(d.hour);
    case 104: return leftPad(h12, 2, "0");
    case 72: return leftPad(d.hour, 2, "0");
    case 105: return leftPad(d.minute, 2, "0");
    case 115: return leftPad(d.second, 2, "0");
    case 79: return getGMTOffset(d.tzOffsetMin);
    case 84: return d.tzOffsetMin === 0 ? "UTC" : "EST";
    case 90: return String(d.tzOffsetMin * -60);
    default: return "";
  }
}

function runPlan(d, plan) {
  let out = "";
  for (let i = 0; i < plan.length; i++) {
    const tok = plan[i];
    out += tok.tag === "lit" ? tok.text : evalCode(d, tok.ch);
  }
  return out;
}

function dateFormat(d, fmt, cache) {
  let plan = cache.get(fmt);
  if (!plan) {
    plan = compileFormat(fmt);
    cache.set(fmt, plan);
  }
  return runPlan(d, plan);
}

const patterns = [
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
];

function hashBytes(b, h) {
  for (let i = 0; i < b.length; i++) h = (h * 31 + b[i]) & 2147483647;
  return h;
}

let totalHash = 439041101;
let totalChars = 0;
let lastSample = "";
let cachedCount = 0;

for (let r = 12; r > 0; r--) {
  const cache = new Map();
  let ms = 1167613871000 + r * 3600000;
  let h = 439041101;
  let chars = 0;
  let sample = "";
  for (let i = 0; i < 6000; i++) {
    const tz = i % 2 === 0 ? 0 : 300;
    const d = decompose(ms, tz);
    const s1 = dateFormat(d, "Y-m-d", cache);
    const s2 = dateFormat(d, "l, F d, Y g:i:s A", cache);
    const s3 = dateFormat(d, patterns[i % 12], cache);
    const b1 = Buffer.from(s1);
    const b2 = Buffer.from(s2);
    const b3 = Buffer.from(s3);
    h = (h ^ (b1[6] | (b1[8] << 8)) ^ ((b2[10] << 16) | (b2[11] << 24))) & 2147483647;
    h = hashBytes(b3, h);
    chars += s1.length + s2.length + s3.length;
    if (i === 5999) sample = `${s1} | ${s2} | ${s3}`;
    ms += 84266956;
  }
  totalHash = (totalHash ^ h) & 2147483647;
  totalChars += chars;
  lastSample = sample;
  cachedCount = cache.size;
}

console.log(`hash=${totalHash} chars=${totalChars} cached=${cachedCount}\n${lastSample}`);
