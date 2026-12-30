package main

import (
	"fmt"
	"regexp"
)

var (
	urlRe        = regexp.MustCompile(`(?P<scheme>https?|ftp)://(?P<host>[a-zA-Z0-9.-]+)(?::(?P<port>\d{2,5}))?(?P<path>/[^?#\s]*)?(?:\?(?P<query>[^#\s]*))?(?:#(?P<frag>\S*))?`)
	uaEngineRe   = regexp.MustCompile(`(?P<engine>AppleWebKit|Safari|Chrome|Gecko|Firefox|Opera)/(?P<major>\d{1,4})\.(?P<minor>\d{1,4})(?:\.(?P<patch>\d{1,4}))?`)
	osRe         = regexp.MustCompile(`(?P<os>Windows NT|Mac OS X|Linux|Android)(?:\s+(?P<ver>[0-9._]+))?`)
	emailRe      = regexp.MustCompile(`(?P<local>[a-zA-Z0-9._%+-]+)@(?P<domain>[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*)\.(?P<tld>[a-zA-Z]{2,6})`)
	htmlTagRe    = regexp.MustCompile(`<(?P<tag>[a-zA-Z][a-zA-Z0-9]*)(?:\s+(?P<attr>[a-zA-Z-]+)=(?:"(?P<qval>[^"]*)"|(?P<uval>[^\s>]+)))?\s*/?>`)
	cssSelRe     = regexp.MustCompile(`(?P<prefix>[#.:])(?P<ident>[a-zA-Z_][a-zA-Z0-9_-]*)(?:\[(?P<attr>[a-zA-Z_-]+)=(?P<val>[^\]]+)\])?`)
	jsonDateRe   = regexp.MustCompile(`/Date\((?P<ts>-?\d{1,15})\)/`)
	isoDateRe    = regexp.MustCompile(`(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})(?:[T ](?P<hour>\d{2}):(?P<min>\d{2}):(?P<sec>\d{2}))?`)
	queryParamRe = regexp.MustCompile(`[?&](?P<key>friendid|channelid|groupid|client|channel|hl|url)=(?P<val>[^&#\s]*)`)
	cookieKvRe   = regexp.MustCompile(`(?P<key>[A-Za-z_][A-Za-z0-9_-]{1,24})=(?P<val>[^;&\s]{1,48})`)
	quotedStrRe  = regexp.MustCompile(`"(?P<dq>(?:[^"\\]|\\.)*)"|'(?P<sq>(?:[^'\\]|\\.)*)'`)
	jsDeclRe     = regexp.MustCompile(`\b(?P<kw>function|return|const|var|class|while|for)\s+(?P<ident>[a-zA-Z_$][a-zA-Z0-9_$]*)`)
	cssPropRe    = regexp.MustCompile(`(?P<head>[a-z]{2,12})-(?P<tail>[a-z]{2,12})`)
	ipv4Re       = regexp.MustCompile(`(?P<o1>\d{1,3})\.(?P<o2>\d{1,3})\.(?P<o3>\d{1,3})\.(?P<o4>\d{1,3})`)
	classWordRe  = regexp.MustCompile(`(?:^|\s)(?P<cls>DOMControl_placeholder|hidden_elem|yui-u|selected|active|disabled)(?:\s|$)`)
	domainRe     = regexp.MustCompile(`(?P<sub>[a-z0-9-]+\.)?(?P<site>ebay|facebook|myspace|google|webkit)\.(?P<tld>com|org|net|de)`)
)

func parseInt64(s string) int64 {
	if len(s) == 0 {
		return 0
	}
	neg := false
	i := 0
	if s[0] == '-' {
		neg = true
		i = 1
	}
	var v int64
	for ; i < len(s); i++ {
		v = v*10 + int64(s[i]-'0')
	}
	if neg {
		return -v
	}
	return v
}

func groupLen(m []int, g int) int64 {
	start := m[2*g]
	if start < 0 {
		return 0
	}
	return int64(m[2*g+1] - start)
}

func groupInt(s string, m []int, g int) int64 {
	start := m[2*g]
	if start < 0 {
		return 0
	}
	return parseInt64(s[start:m[2*g+1]])
}

func scoreAll(s string) int64 {
	var sum int64
	if m := urlRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2) + (groupInt(s, m, 3) % 1000) +
			groupLen(m, 4) + groupLen(m, 5) + groupLen(m, 6)
	}
	if m := uaEngineRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupInt(s, m, 2) + groupInt(s, m, 3) + groupInt(s, m, 4)
	}
	if m := osRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2)
	}
	if m := emailRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2) + groupLen(m, 3)
	}
	if m := htmlTagRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2) + groupLen(m, 3) + groupLen(m, 4)
	}
	if m := cssSelRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2) + groupLen(m, 3) + groupLen(m, 4)
	}
	if m := cssPropRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2)
	}
	if m := jsonDateRe.FindStringSubmatchIndex(s); m != nil {
		ts := groupInt(s, m, 1)
		if ts < 0 {
			ts = -ts
		}
		sum += ts % 100000
	}
	if m := isoDateRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupInt(s, m, 1) + groupInt(s, m, 2) + groupInt(s, m, 3) +
			groupInt(s, m, 4) + groupInt(s, m, 5) + groupInt(s, m, 6)
	}
	if m := queryParamRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2)
	}
	if m := cookieKvRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2)
	}
	if m := quotedStrRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2)
	}
	if m := jsDeclRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2)
	}
	if m := ipv4Re.FindStringSubmatchIndex(s); m != nil {
		sum += groupInt(s, m, 1) + groupInt(s, m, 2) + groupInt(s, m, 3) + groupInt(s, m, 4)
	}
	if m := classWordRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1)
	}
	if m := domainRe.FindStringSubmatchIndex(s); m != nil {
		sum += groupLen(m, 1) + groupLen(m, 2) + groupLen(m, 3)
	}
	return sum
}

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.:/@=?"

var baseCorpus = []string{
	`https://www.facebook.com:8443/login.php?friendid=48291&hl=en#top`,
	`http://home.myspace.com/index.cfm?channelid=90123&client=ca-fim_home_js`,
	`https://pages.ebay.com/motors/express?groupid=7721&url=https%3A%2F%2Febay.com`,
	`http://googleads.g.doubleclick.net/pagead/ads?client=ca-pub-9823&channel=homepage_us&hl=en`,
	`Mozilla/5.0 (Windows NT 5.1; U; en-US) AppleWebKit/528.9 (KHTML, like Gecko) Chrome/2.0.157 Safari/528.9`,
	`Mozilla/5.0 (Mac OS X 10.15.7) Gecko/20100101 Firefox/121.0 Opera/9.80`,
	`Shockwave Flash 9.0 r115 Android 14.2 AppleWebKit/605.1.15`,
	`<span class="head"><b>Windows Live Hotmail</b></span><a href=http://www.hotmail.com>Sign Up</a>`,
	`<div id="Mod-Info-JavaScriptHint" data-role="dialog"><meta name=ajaxUrl></div>`,
	`#shoutbox .close ul.lang-selector input[type=submit] a.fieldBtnCancel`,
	`{"minDate":"/Date(-62135568000000)/","maxDate":"/Date(253402300799999)/","iso":"2026-12-29T14:38:42"}`,
	`2025-07-19 08:45:12 log client=74.125.75.17 user=ada.lovelace@webkit.org status=200`,
	`SessionDDS2=111fbdf57db8b8480db18fbe2011e3a59; MSCulture=IP=74.125.75.1&IPCulture=en-US&timeZone=-8`,
	`MC1=V=3&GUID=6aace9d661804f33; hpcli=W.H|L.|S.|R.; zip=94043; IP=66.249.85.130`,
	`function checkMousePosition(e) { var panel = "VwPanel_1"; const flag = 'active'; return panel; }`,
	`inputtext DOMControl_placeholder hidden_elem yui-u selected margin-top font-size border-radius`,
	`contact support.team+js3@lists.webkit.org or bench-runner@google.com from 192.168.42.10`,
	`class RegExpBench { while loopCount; for itemIndex; return "escaped \"quote\" ok"; }`,
}

func buildCorpus() []string {
	items := make([]string, 0, len(baseCorpus)*14)
	var seed int64 = 424242
	nextRng := func() int64 {
		seed = (seed*48271 + 12345) % 2147483647
		return seed
	}
	var buf []byte
	for _, base := range baseCorpus {
		items = append(items, base)
		baseLen := int64(len(base))
		for i := 1; i < 14; i++ {
			pos := int((nextRng() >> 16) % baseLen)
			chIdx := int((nextRng() >> 16) % 70)
			buf = append(buf[:0], base...)
			buf[pos] = alphabet[chIdx]
			items = append(items, string(buf))
		}
	}
	return items
}

func runPass(items []string) int64 {
	var sum int64
	for _, s := range items {
		sum += scoreAll(s)
	}
	return sum
}

func main() {
	items := buildCorpus()
	pass1 := runPass(items)
	var total int64
	for r := 0; r < 20; r++ {
		total += runPass(items)
	}
	fmt.Printf("%d %d %d\n", len(items), pass1, total)
}
