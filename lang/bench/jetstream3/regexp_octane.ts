// Multi-pattern web corpus regex benchmark (JetStream 3.0 / Octane regexp).
// Exercises RE2-compatible named-group regexes over URLs, User-Agents, HTML, CSS,
// emails, cookies, dates, JS tokens, IPv4, and mutated corpus variants.

const urlRe = regex("(?<scheme>https?|ftp)://(?<host>[a-zA-Z0-9.-]+)(?::(?<port>\\d{2,5}))?(?<path>/[^?#\\s]*)?(?:\\?(?<query>[^#\\s]*))?(?:#(?<frag>\\S*))?");
const uaEngineRe = regex("(?<engine>AppleWebKit|Safari|Chrome|Gecko|Firefox|Opera)/(?<major>\\d{1,4})\\.(?<minor>\\d{1,4})(?:\\.(?<patch>\\d{1,4}))?");
const osRe = regex("(?<os>Windows NT|Mac OS X|Linux|Android)(?:\\s+(?<ver>[0-9._]+))?");
const emailRe = regex("(?<local>[a-zA-Z0-9._%+-]+)@(?<domain>[a-zA-Z0-9-]+(?:\\.[a-zA-Z0-9-]+)*)\\.(?<tld>[a-zA-Z]{2,6})");
const htmlTagRe = regex("<(?<tag>[a-zA-Z][a-zA-Z0-9]*)(?:\\s+(?<attr>[a-zA-Z-]+)=(?:\"(?<qval>[^\"]*)\"|(?<uval>[^\\s>]+)))?\\s*/?>");
const cssSelRe = regex("(?<prefix>[#.:])(?<ident>[a-zA-Z_][a-zA-Z0-9_-]*)(?:\\[(?<attr>[a-zA-Z_-]+)=(?<val>[^\\]]+)\\])?");
const jsonDateRe = regex("/Date\\((?<neg>-)?(?<ts>\\d+)\\)/");
const isoDateRe = regex("(?<year>\\d{4})-(?<month>\\d{2})-(?<day>\\d{2})(?:[T ](?<hour>\\d{2}):(?<min>\\d{2}):(?<sec>\\d{2}))?");
const queryParamRe = regex("[?&](?<key>friendid|channelid|groupid|client|channel|hl|url)=(?<val>[^&#\\s]*)");
const cookieKvRe = regex("(?<key>[A-Za-z_][A-Za-z0-9_-]{1,24})=(?<val>[^;&\\s]{1,48})");
const quotedStrRe = regex("\"(?<dq>(?:[^\"\\\\]|\\\\.)*)\"|'(?<sq>(?:[^'\\\\]|\\\\.)*)'");
const jsDeclRe = regex("\\b(?<kw>function|return|const|var|class|while|for)\\s+(?<ident>[a-zA-Z_$][a-zA-Z0-9_$]*)");
const cssPropRe = regex("(?<head>[a-z]{2,12})-(?<tail>[a-z]{2,12})");
const ipv4Re = regex("(?<o1>\\d{1,3})\\.(?<o2>\\d{1,3})\\.(?<o3>\\d{1,3})\\.(?<o4>\\d{1,3})");
const classWordRe = regex("(?:^|\\s)(?<cls>DOMControl_placeholder|hidden_elem|yui-u|selected|active|disabled)(?:\\s|$)");
const domainRe = regex("(?<sub>[a-z0-9-]+\\.)?(?<site>ebay|facebook|myspace|google|webkit)\\.(?<tld>com|org|net|de)");

const optStrLen = (o: Option<string>): Int => o.map((s) => s.length()).orElse(0);
const optIntVal = (o: Option<Int>): Int => o.orElse(0);

const scoreUrl = (s: string): Int =>
  match(urlRe.find(s), {
    some: (r) =>
      r.value.scheme.length() +
      r.value.host.length() +
      optIntVal(r.value.port) % 1000 +
      optStrLen(r.value.path) +
      optStrLen(r.value.query) +
      optStrLen(r.value.frag),
    none: () => 0,
  });

const scoreUa = (s: string): Int =>
  match(uaEngineRe.find(s), {
    some: (r) => r.value.engine.length() + r.value.major + r.value.minor + optIntVal(r.value.patch),
    none: () => 0,
  }) +
  match(osRe.find(s), {
    some: (r) => r.value.os.length() + optStrLen(r.value.ver),
    none: () => 0,
  });

const scoreEmail = (s: string): Int =>
  match(emailRe.find(s), {
    some: (r) => r.value.local.length() + r.value.domain.length() + r.value.tld.length(),
    none: () => 0,
  });

const scoreHtmlCss = (s: string): Int =>
  match(htmlTagRe.find(s), {
    some: (r) => r.value.tag.length() + optStrLen(r.value.attr) + optStrLen(r.value.qval) + optStrLen(r.value.uval),
    none: () => 0,
  }) +
  match(cssSelRe.find(s), {
    some: (r) => r.value.prefix.length() + r.value.ident.length() + optStrLen(r.value.attr) + optStrLen(r.value.val),
    none: () => 0,
  }) +
  match(cssPropRe.find(s), {
    some: (r) => r.value.head.length() + r.value.tail.length(),
    none: () => 0,
  });

const scoreDates = (s: string): Int =>
  match(jsonDateRe.find(s), {
    some: (r) => r.value.ts % 100000,
    none: () => 0,
  }) +
  match(isoDateRe.find(s), {
    some: (r) => r.value.year + r.value.month + r.value.day + optIntVal(r.value.hour) + optIntVal(r.value.min) + optIntVal(r.value.sec),
    none: () => 0,
  });

const scoreParamsCookies = (s: string): Int =>
  match(queryParamRe.find(s), {
    some: (r) => r.value.key.length() + r.value.val.length(),
    none: () => 0,
  }) +
  match(cookieKvRe.find(s), {
    some: (r) => r.value.key.length() + r.value.val.length(),
    none: () => 0,
  });

const scoreCodeNet = (s: string): Int =>
  match(quotedStrRe.find(s), {
    some: (r) => optStrLen(r.value.dq) + optStrLen(r.value.sq),
    none: () => 0,
  }) +
  match(jsDeclRe.find(s), {
    some: (r) => r.value.kw.length() + r.value.ident.length(),
    none: () => 0,
  }) +
  match(ipv4Re.find(s), {
    some: (r) => r.value.o1 + r.value.o2 + r.value.o3 + r.value.o4,
    none: () => 0,
  }) +
  match(classWordRe.find(s), {
    some: (r) => r.value.cls.length(),
    none: () => 0,
  }) +
  match(domainRe.find(s), {
    some: (r) => optStrLen(r.value.sub) + r.value.site.length() + r.value.tld.length(),
    none: () => 0,
  });

const scoreAll = (s: string): Int =>
  scoreUrl(s) + scoreUa(s) + scoreEmail(s) + scoreHtmlCss(s) + scoreDates(s) + scoreParamsCookies(s) + scoreCodeNet(s);

// Deterministic corpus variant generator (inspired by Octane computeInputVariants)
const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.:/@=?";

const nextRng = (seed: Int): Int => (seed * 48271 + 12345) % 2147483647;

type VariantAcc = { readonly items: List<string>; readonly seed: Int };

const genVariantsLoop = (base: string, baseLen: Int, i: Int, count: Int, st: VariantAcc): VariantAcc => {
  const s1 = nextRng(st.seed);
  const pos = baseLen > 0 ? s1.shiftRight(16) % baseLen.nonZero().orElse(1) : 0;
  const s2 = nextRng(s1);
  const chIdx = s2.shiftRight(16) % 70;
  const ch = alphabet.slice(chIdx, chIdx + 1);
  const mutated = base.slice(0, pos) + ch + base.slice(pos + 1, baseLen);
  return i >= count
    ? st
    : genVariantsLoop(base, baseLen, i + 1, count, { items: st.items.append(mutated), seed: s2 });
};

const baseCorpus: List<string> = list(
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
);

const buildCorpus = (bases: List<string>, idx: Int, perBase: Int, st: VariantAcc): VariantAcc => {
  const base = idx < bases.len() ? bases.at(idx) : "";
  return idx >= bases.len()
    ? st
    : buildCorpus(
        bases,
        idx + 1,
        perBase,
        genVariantsLoop(base, base.length(), 1, perBase, { items: st.items.append(base), seed: st.seed }),
      );
};

const runCorpusPass = (items: List<string>, i: Int, sum: Int): Int =>
  i >= items.len() ? sum : runCorpusPass(items, i + 1, sum + scoreAll(items.at(i)));

const runPasses = (items: List<string>, r: Int, limit: Int, sum: Int): Int =>
  r >= limit ? sum : runPasses(items, r + 1, limit, sum + runCorpusPass(items, 0, 0));

const run = (): string => {
  const built = buildCorpus(baseCorpus, 0, 14, { items: list<string>(), seed: 424242 });
  const pass1 = runCorpusPass(built.items, 0, 0);
  const total = runPasses(built.items, 0, 20, 0);
  return `${built.items.len().show()} ${pass1.show()} ${total.show()}`;
};

export const main: Main = run();
