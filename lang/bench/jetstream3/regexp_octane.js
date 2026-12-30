"use strict";

const urlRe = /(?<scheme>https?|ftp):\/\/(?<host>[a-zA-Z0-9.-]+)(?::(?<port>\d{2,5}))?(?<path>\/[^?#\s]*)?(?:\?(?<query>[^#\s]*))?(?:#(?<frag>\S*))?/;
const uaEngineRe = /(?<engine>AppleWebKit|Safari|Chrome|Gecko|Firefox|Opera)\/(?<major>\d{1,4})\.(?<minor>\d{1,4})(?:\.(?<patch>\d{1,4}))?/;
const osRe = /(?<os>Windows NT|Mac OS X|Linux|Android)(?:\s+(?<ver>[0-9._]+))?/;
const emailRe = /(?<local>[a-zA-Z0-9._%+-]+)@(?<domain>[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*)\.(?<tld>[a-zA-Z]{2,6})/;
const htmlTagRe = /<(?<tag>[a-zA-Z][a-zA-Z0-9]*)(?:\s+(?<attr>[a-zA-Z-]+)=(?:"(?<qval>[^"]*)"|(?<uval>[^\s>]+)))?\s*\/?>/;
const cssSelRe = /(?<prefix>[#.:])(?<ident>[a-zA-Z_][a-zA-Z0-9_-]*)(?:\[(?<attr>[a-zA-Z_-]+)=(?<val>[^\]]+)\])?/;
const jsonDateRe = /\/Date\((?<ts>-?\d+)\)\//;
const isoDateRe = /(?<year>\d{4})-(?<month>\d{2})-(?<day>\d{2})(?:[T ](?<hour>\d{2}):(?<min>\d{2}):(?<sec>\d{2}))?/;
const queryParamRe = /[?&](?<key>friendid|channelid|groupid|client|channel|hl|url)=(?<val>[^&#\s]*)/;
const cookieKvRe = /(?<key>[A-Za-z_][A-Za-z0-9_-]{1,24})=(?<val>[^;&\s]{1,48})/;
const quotedStrRe = /"(?<dq>(?:[^"\\]|\\.)*)"|'(?<sq>(?:[^'\\]|\\.)*)'/;
const jsDeclRe = /\b(?<kw>function|return|const|var|class|while|for)\s+(?<ident>[a-zA-Z_$][a-zA-Z0-9_$]*)/;
const cssPropRe = /(?<head>[a-z]{2,12})-(?<tail>[a-z]{2,12})/;
const ipv4Re = /(?<o1>\d{1,3})\.(?<o2>\d{1,3})\.(?<o3>\d{1,3})\.(?<o4>\d{1,3})/;
const classWordRe = /(?:^|\s)(?<cls>DOMControl_placeholder|hidden_elem|yui-u|selected|active|disabled)(?:\s|$)/;
const domainRe = /(?<sub>[a-z0-9-]+\.)?(?<site>ebay|facebook|myspace|google|webkit)\.(?<tld>com|org|net|de)/;

const optStrLen = (v) => (v !== undefined ? v.length : 0);
const optIntVal = (v) => (v !== undefined ? parseInt(v, 10) : 0);

function scoreAll(s) {
  let sum = 0;
  let m;
  if ((m = urlRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.scheme.length + g.host.length + (optIntVal(g.port) % 1000) + optStrLen(g.path) + optStrLen(g.query) + optStrLen(g.frag);
  }
  if ((m = uaEngineRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.engine.length + parseInt(g.major, 10) + parseInt(g.minor, 10) + optIntVal(g.patch);
  }
  if ((m = osRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.os.length + optStrLen(g.ver);
  }
  if ((m = emailRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.local.length + g.domain.length + g.tld.length;
  }
  if ((m = htmlTagRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.tag.length + optStrLen(g.attr) + optStrLen(g.qval) + optStrLen(g.uval);
  }
  if ((m = cssSelRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.prefix.length + g.ident.length + optStrLen(g.attr) + optStrLen(g.val);
  }
  if ((m = cssPropRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.head.length + g.tail.length;
  }
  if ((m = jsonDateRe.exec(s)) !== null) {
    const ts = parseInt(m.groups.ts, 10);
    sum += (ts >= 0 ? ts : -ts) % 100000;
  }
  if ((m = isoDateRe.exec(s)) !== null) {
    const g = m.groups;
    sum += parseInt(g.year, 10) + parseInt(g.month, 10) + parseInt(g.day, 10) + optIntVal(g.hour) + optIntVal(g.min) + optIntVal(g.sec);
  }
  if ((m = queryParamRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.key.length + g.val.length;
  }
  if ((m = cookieKvRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.key.length + g.val.length;
  }
  if ((m = quotedStrRe.exec(s)) !== null) {
    const g = m.groups;
    sum += optStrLen(g.dq) + optStrLen(g.sq);
  }
  if ((m = jsDeclRe.exec(s)) !== null) {
    const g = m.groups;
    sum += g.kw.length + g.ident.length;
  }
  if ((m = ipv4Re.exec(s)) !== null) {
    const g = m.groups;
    sum += parseInt(g.o1, 10) + parseInt(g.o2, 10) + parseInt(g.o3, 10) + parseInt(g.o4, 10);
  }
  if ((m = classWordRe.exec(s)) !== null) {
    sum += m.groups.cls.length;
  }
  if ((m = domainRe.exec(s)) !== null) {
    const g = m.groups;
    sum += optStrLen(g.sub) + g.site.length + g.tld.length;
  }
  return sum;
}

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.:/@=?";
let seed = 424242;
function nextRng() {
  seed = (seed * 48271 + 12345) % 2147483647;
  return seed;
}

const baseCorpus = [
  "https://www.facebook.com:8443/login.php?friendid=48291&hl=en#top",
  "http://home.myspace.com/index.cfm?channelid=90123&client=ca-fim_home_js",
  "https://pages.ebay.com/motors/express?groupid=7721&url=https%3A%2F%2Febay.com",
  "http://googleads.g.doubleclick.net/pagead/ads?client=ca-pub-9823&channel=homepage_us&hl=en",
  "Mozilla/5.0 (Windows NT 5.1; U; en-US) AppleWebKit/528.9 (KHTML, like Gecko) Chrome/2.0.157 Safari/528.9",
  "Mozilla/5.0 (Mac OS X 10.15.7) Gecko/20100101 Firefox/121.0 Opera/9.80",
  "Shockwave Flash 9.0 r115 Android 14.2 AppleWebKit/605.1.15",
  "<span class=\"head\"><b>Windows Live Hotmail</b></span><a href=http://www.hotmail.com>Sign Up</a>",
  "<div id=\"Mod-Info-JavaScriptHint\" data-role=\"dialog\"><meta name=ajaxUrl></div>",
  "#shoutbox .close ul.lang-selector input[type=submit] a.fieldBtnCancel",
  "{\"minDate\":\"/Date(-62135568000000)/\",\"maxDate\":\"/Date(253402300799999)/\",\"iso\":\"2026-12-29T14:38:42\"}",
  "2025-07-19 08:45:12 log client=74.125.75.17 user=ada.lovelace@webkit.org status=200",
  "SessionDDS2=111fbdf57db8b8480db18fbe2011e3a59; MSCulture=IP=74.125.75.1&IPCulture=en-US&timeZone=-8",
  "MC1=V=3&GUID=6aace9d661804f33; hpcli=W.H|L.|S.|R.; zip=94043; IP=66.249.85.130",
  "function checkMousePosition(e) { var panel = \"VwPanel_1\"; const flag = 'active'; return panel; }",
  "inputtext DOMControl_placeholder hidden_elem yui-u selected margin-top font-size border-radius",
  "contact support.team+js3@lists.webkit.org or bench-runner@google.com from 192.168.42.10",
  "class RegExpBench { while loopCount; for itemIndex; return \"escaped \\\"quote\\\" ok\"; }",
];

const items = [];
for (const base of baseCorpus) {
  items.push(base);
  for (let i = 1; i < 14; i++) {
    const pos = (nextRng() >> 16) % base.length;
    const chIdx = (nextRng() >> 16) % 70;
    const ch = alphabet.slice(chIdx, chIdx + 1);
    items.push(base.slice(0, pos) + ch + base.slice(pos + 1));
  }
}

function runPass() {
  let sum = 0;
  for (let i = 0; i < items.length; i++) {
    sum += scoreAll(items[i]);
  }
  return sum;
}

const pass1 = runPass();
let total = 0;
for (let r = 0; r < 20; r++) {
  total += runPass();
}
console.log(`${items.length} ${pass1} ${total}`);
