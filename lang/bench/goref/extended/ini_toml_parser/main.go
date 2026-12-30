package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type TokKind uint8

const (
	TokStr TokKind = iota + 1
	TokYes
	TokNo
	TokNum
	TokIdent
	TokLBracket
	TokRBracket
	TokLBrace
	TokRBrace
	TokEq
	TokComma
	TokDot
)

type Token struct {
	Start uint32
	End   uint32
	Kind  TokKind
}

type ParseErr struct {
	Line   int
	Column int
}

var (
	isIdentStart [256]bool
	isIdentCont  [256]bool
	isSpace      [256]bool
)

func init() {
	for c := 'a'; c <= 'z'; c++ {
		isIdentStart[c] = true
		isIdentCont[c] = true
	}
	for c := 'A'; c <= 'Z'; c++ {
		isIdentStart[c] = true
		isIdentCont[c] = true
	}
	isIdentStart['_'] = true
	isIdentCont['_'] = true
	isIdentCont['-'] = true
	for c := '0'; c <= '9'; c++ {
		isIdentCont[c] = true
	}
	isSpace[' '] = true
	isSpace['\t'] = true
	isSpace['\r'] = true
	isSpace['\n'] = true
}

func lineCol(src []byte, pos int) ParseErr {
	line, col := 1, 1
	if pos > len(src) {
		pos = len(src)
	}
	for i := 0; i < pos; i++ {
		if src[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return ParseErr{Line: line, Column: col}
}

func tokenize(src []byte, dst []Token) ([]Token, *ParseErr) {
	tokens := dst[:0]
	i, n := 0, len(src)
	for i < n {
		c := src[i]
		if isSpace[c] {
			i++
			for i < n && isSpace[src[i]] {
				i++
			}
			continue
		}
		if c == '#' {
			i++
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		switch c {
		case '[':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokLBracket})
			i++
		case ']':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokRBracket})
			i++
		case '{':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokLBrace})
			i++
		case '}':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokRBrace})
			i++
		case '=':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokEq})
			i++
		case ',':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokComma})
			i++
		case '.':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokDot})
			i++
		case '"':
			start := i
			i++
			closed := false
			for i < n {
				b := src[i]
				if b == '"' {
					i++
					closed = true
					break
				}
				if b == '\\' {
					i += 2
					continue
				}
				i++
			}
			if !closed {
				err := lineCol(src, start)
				return nil, &err
			}
			tokens = append(tokens, Token{Start: uint32(start), End: uint32(i), Kind: TokStr})
		default:
			if isIdentStart[c] {
				start := i
				i++
				for i < n && isIdentCont[src[i]] {
					i++
				}
				word := src[start:i]
				kind := TokIdent
				if len(word) == 4 && string(word) == "true" {
					kind = TokYes
				} else if len(word) == 5 && string(word) == "false" {
					kind = TokNo
				}
				tokens = append(tokens, Token{Start: uint32(start), End: uint32(i), Kind: kind})
			} else if c == '-' || (c >= '0' && c <= '9') {
				start := i
				if c == '-' {
					i++
					if i >= n {
						err := lineCol(src, start)
						return nil, &err
					}
				}
				if src[i] == '0' {
					i++
				} else if src[i] >= '1' && src[i] <= '9' {
					i++
					for i < n && src[i] >= '0' && src[i] <= '9' {
						i++
					}
				} else {
					err := lineCol(src, start)
					return nil, &err
				}
				tokens = append(tokens, Token{Start: uint32(start), End: uint32(i), Kind: TokNum})
			} else {
				err := lineCol(src, i)
				return nil, &err
			}
		}
	}
	return tokens, nil
}

type ValKind uint8

const (
	ValStr ValKind = iota
	ValInt
	ValBool
	ValArr
	ValTable
)

type TomlEntry struct {
	Key   string
	Value TomlVal
}

type TomlVal struct {
	Kind    ValKind
	StrVal  string
	IntVal  int64
	BoolVal bool
	Items   []TomlVal
	Entries []TomlEntry
}

type TomlSection struct {
	Name    string
	Entries []TomlEntry
}

func unquote(raw []byte) string {
	inner := raw[1 : len(raw)-1]
	if bytes.IndexByte(inner, '\\') < 0 {
		return string(inner)
	}
	s := string(inner)
	s = strings.ReplaceAll(s, `\n`, "\n")
	s = strings.ReplaceAll(s, `\t`, "\t")
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	return s
}

func appendQuoted(dst []byte, s string) []byte {
	dst = append(dst, '"')
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			dst = append(dst, '\\', '\\')
		case '"':
			dst = append(dst, '\\', '"')
		case '\n':
			dst = append(dst, '\\', 'n')
		case '\t':
			dst = append(dst, '\\', 't')
		default:
			dst = append(dst, s[i])
		}
	}
	return append(dst, '"')
}

type parser struct {
	src    []byte
	tokens []Token
	pos    int
	errPos int
	hasErr bool
}

func (p *parser) fail() {
	if !p.hasErr {
		if p.pos < len(p.tokens) {
			p.errPos = int(p.tokens[p.pos].Start)
		} else {
			p.errPos = len(p.src)
		}
		p.hasErr = true
	}
}

func (p *parser) expect(k TokKind) (Token, bool) {
	if p.pos >= len(p.tokens) || p.tokens[p.pos].Kind != k {
		p.fail()
		return Token{}, false
	}
	t := p.tokens[p.pos]
	p.pos++
	return t, true
}

func parseIntBytes(b []byte) int64 {
	i, n := 0, len(b)
	neg := false
	if i < n && b[i] == '-' {
		neg = true
		i++
	}
	var v int64
	for i < n {
		v = v*10 + int64(b[i]-'0')
		i++
	}
	if neg {
		return -v
	}
	return v
}

func (p *parser) parseVal() TomlVal {
	if p.pos >= len(p.tokens) {
		p.fail()
		return TomlVal{}
	}
	t := p.tokens[p.pos]
	switch t.Kind {
	case TokStr:
		p.pos++
		return TomlVal{Kind: ValStr, StrVal: unquote(p.src[t.Start:t.End])}
	case TokNum:
		p.pos++
		return TomlVal{Kind: ValInt, IntVal: parseIntBytes(p.src[t.Start:t.End])}
	case TokYes:
		p.pos++
		return TomlVal{Kind: ValBool, BoolVal: true}
	case TokNo:
		p.pos++
		return TomlVal{Kind: ValBool, BoolVal: false}
	case TokLBracket:
		p.pos++
		var items []TomlVal
		if p.pos < len(p.tokens) && p.tokens[p.pos].Kind != TokRBracket {
			for {
				v := p.parseVal()
				if p.hasErr {
					return TomlVal{}
				}
				items = append(items, v)
				if p.pos < len(p.tokens) && p.tokens[p.pos].Kind == TokComma {
					p.pos++
					continue
				}
				break
			}
		}
		if _, ok := p.expect(TokRBracket); !ok {
			return TomlVal{}
		}
		return TomlVal{Kind: ValArr, Items: items}
	case TokLBrace:
		p.pos++
		var entries []TomlEntry
		if p.pos < len(p.tokens) && p.tokens[p.pos].Kind != TokRBrace {
			for {
				kt, ok := p.expect(TokIdent)
				if !ok {
					return TomlVal{}
				}
				if _, ok := p.expect(TokEq); !ok {
					return TomlVal{}
				}
				v := p.parseVal()
				if p.hasErr {
					return TomlVal{}
				}
				entries = append(entries, TomlEntry{Key: string(p.src[kt.Start:kt.End]), Value: v})
				if p.pos < len(p.tokens) && p.tokens[p.pos].Kind == TokComma {
					p.pos++
					continue
				}
				break
			}
		}
		if _, ok := p.expect(TokRBrace); !ok {
			return TomlVal{}
		}
		return TomlVal{Kind: ValTable, Entries: entries}
	default:
		p.fail()
		return TomlVal{}
	}
}

func parseToml(src []byte, tokScratch []Token) ([]TomlSection, []Token, *ParseErr) {
	toks, lexErr := tokenize(src, tokScratch)
	if lexErr != nil {
		return nil, tokScratch, lexErr
	}
	p := parser{src: src, tokens: toks}
	secs := make([]TomlSection, 0, 4)
	for p.pos < len(toks) && toks[p.pos].Kind == TokLBracket {
		p.pos++
		first, ok := p.expect(TokIdent)
		if !ok {
			err := lineCol(src, p.errPos)
			return nil, toks, &err
		}
		name := string(src[first.Start:first.End])
		for p.pos < len(toks) && toks[p.pos].Kind == TokDot {
			p.pos++
			nxt, ok := p.expect(TokIdent)
			if !ok {
				err := lineCol(src, p.errPos)
				return nil, toks, &err
			}
			name += "." + string(src[nxt.Start:nxt.End])
		}
		if _, ok := p.expect(TokRBracket); !ok {
			err := lineCol(src, p.errPos)
			return nil, toks, &err
		}
		entries := make([]TomlEntry, 0, 6)
		for p.pos < len(toks) && toks[p.pos].Kind == TokIdent {
			kt := toks[p.pos]
			p.pos++
			if _, ok := p.expect(TokEq); !ok {
				err := lineCol(src, p.errPos)
				return nil, toks, &err
			}
			v := p.parseVal()
			if p.hasErr {
				err := lineCol(src, p.errPos)
				return nil, toks, &err
			}
			entries = append(entries, TomlEntry{Key: string(src[kt.Start:kt.End]), Value: v})
		}
		secs = append(secs, TomlSection{Name: name, Entries: entries})
	}
	if p.pos != len(toks) {
		p.fail()
		err := lineCol(src, p.errPos)
		return nil, toks, &err
	}
	return secs, toks, nil
}

func appendVal(dst []byte, v *TomlVal) []byte {
	switch v.Kind {
	case ValStr:
		return appendQuoted(dst, v.StrVal)
	case ValInt:
		return strconv.AppendInt(dst, v.IntVal, 10)
	case ValBool:
		if v.BoolVal {
			return append(dst, "true"...)
		}
		return append(dst, "false"...)
	case ValArr:
		dst = append(dst, '[')
		for i := range v.Items {
			if i > 0 {
				dst = append(dst, ", "...)
			}
			dst = appendVal(dst, &v.Items[i])
		}
		return append(dst, ']')
	case ValTable:
		dst = append(dst, "{ "...)
		for i := range v.Entries {
			if i > 0 {
				dst = append(dst, ", "...)
			}
			dst = append(dst, v.Entries[i].Key...)
			dst = append(dst, " = "...)
			dst = appendVal(dst, &v.Entries[i].Value)
		}
		return append(dst, " }"...)
	}
	return dst
}

func serializeDoc(dst []byte, secs []TomlSection) []byte {
	for i := range secs {
		if i > 0 {
			dst = append(dst, "\n\n"...)
		}
		dst = append(dst, '[')
		dst = append(dst, secs[i].Name...)
		dst = append(dst, "]\n"...)
		for j := range secs[i].Entries {
			if j > 0 {
				dst = append(dst, '\n')
			}
			dst = append(dst, secs[i].Entries[j].Key...)
			dst = append(dst, " = "...)
			dst = appendVal(dst, &secs[i].Entries[j].Value)
		}
	}
	return dst
}

func findSec(secs []TomlSection, name string) *TomlSection {
	for i := range secs {
		if secs[i].Name == name {
			return &secs[i]
		}
	}
	return nil
}

func findEntry(entries []TomlEntry, key string) *TomlVal {
	for i := range entries {
		if entries[i].Key == key {
			return &entries[i].Value
		}
	}
	return nil
}

func validateConfig(secs []TomlSection) (int64, int64) {
	var errCount int64
	svcSec := findSec(secs, "service")
	netSec := findSec(secs, "network.http")
	upSec := findSec(secs, "routing.upstream")

	var nameLen, hostLen, port, workers, upPort, upWeight int64

	var nameOk bool
	if svcSec != nil {
		if v := findEntry(svcSec.Entries, "name"); v != nil && v.Kind == ValStr {
			ln := int64(utf8.RuneCountInString(v.StrVal))
			if ln >= 3 && ln <= 32 && !strings.ContainsRune(v.StrVal, ' ') {
				nameOk = true
				nameLen = ln
			}
		}
	}
	if !nameOk {
		errCount++
	}

	var hostOk bool
	if netSec != nil {
		if v := findEntry(netSec.Entries, "host"); v != nil && v.Kind == ValStr {
			ln := int64(utf8.RuneCountInString(v.StrVal))
			if ln >= 4 && strings.ContainsRune(v.StrVal, '.') {
				hostOk = true
				hostLen = ln
			}
		}
	}
	if !hostOk {
		errCount++
	}

	var portOk bool
	if netSec != nil {
		if v := findEntry(netSec.Entries, "port"); v != nil && v.Kind == ValInt && v.IntVal >= 1 && v.IntVal <= 65535 {
			portOk = true
			port = v.IntVal
		}
	}
	if !portOk {
		errCount++
	}

	var workersOk bool
	if netSec != nil {
		if v := findEntry(netSec.Entries, "workers"); v != nil && v.Kind == ValInt && v.IntVal >= 1 && v.IntVal <= 256 {
			workersOk = true
			workers = v.IntVal
		}
	}
	if !workersOk {
		errCount++
	}

	var primEntries []TomlEntry
	if upSec != nil {
		if v := findEntry(upSec.Entries, "primary"); v != nil && v.Kind == ValTable {
			primEntries = v.Entries
		}
	}

	var upPortOk bool
	if primEntries != nil {
		if v := findEntry(primEntries, "port"); v != nil && v.Kind == ValInt && v.IntVal >= 1 && v.IntVal <= 65535 {
			upPortOk = true
			upPort = v.IntVal
		}
	}
	if !upPortOk {
		errCount++
	}

	var upWeightOk bool
	if primEntries != nil {
		if v := findEntry(primEntries, "weight"); v != nil && v.Kind == ValInt && v.IntVal >= 1 && v.IntVal <= 100 {
			upWeightOk = true
			upWeight = v.IntVal
		}
	}
	if !upWeightOk {
		errCount++
	}

	if errCount > 0 {
		return 0, errCount
	}
	return port + upPort + workers + upWeight + nameLen + hostLen, 0
}

type AstStats struct {
	values   int64
	intSum   int64
	strChars int64
}

func countVal(s *AstStats, v *TomlVal) {
	s.values++
	switch v.Kind {
	case ValStr:
		s.strChars += int64(utf8.RuneCountInString(v.StrVal))
	case ValInt:
		s.intSum += v.IntVal
	case ValArr:
		for i := range v.Items {
			countVal(s, &v.Items[i])
		}
	case ValTable:
		for i := range v.Entries {
			countVal(s, &v.Entries[i].Value)
		}
	}
}

var (
	envs    = [...]string{"prod", "staging", "canary", "dev"}
	regions = [...]string{"us-east", "eu-west", "ap-south", "us-west"}
)

func makeConfigSource(dst []byte, i int64) []byte {
	bad := i%25 == 24
	httpPort := 8000 + (i % 50000)
	if bad {
		httpPort = 70000 + i
	}
	workers := 2 + (i % 64)
	upPort := 9000 + ((i * 17) % 20000)
	upWeight := 1 + (i % 100)
	negBias := -10 - (i % 500)
	env := envs[i%4]
	reg := regions[(i*3)%4]

	dst = append(dst, "# Generated config #"...)
	dst = strconv.AppendInt(dst, i, 10)
	dst = append(dst, "\n[service]\nname = \""...)
	if bad && i%50 == 49 {
		dst = append(dst, 'x')
	} else {
		dst = append(dst, "svc-"...)
		dst = append(dst, env...)
		dst = append(dst, '-')
		dst = strconv.AppendInt(dst, i%97, 10)
	}
	dst = append(dst, "\"\nenv = \""...)
	dst = append(dst, env...)
	dst = append(dst, "\"\nenabled = "...)
	dst = strconv.AppendBool(dst, i%3 != 0)
	dst = append(dst, "\nbanner = \"node \\\""...)
	dst = strconv.AppendInt(dst, i, 10)
	dst = append(dst, "\\\"\\n\\tpath\\\\v"...)
	dst = strconv.AppendInt(dst, i%9, 10)
	dst = append(dst, "\"\nbias = "...)
	dst = strconv.AppendInt(dst, negBias, 10)
	dst = append(dst, "\n\n# HTTP listener settings\n[network.http]\nhost = \"api-"...)
	dst = strconv.AppendInt(dst, i%19, 10)
	dst = append(dst, '.')
	dst = append(dst, reg...)
	dst = append(dst, ".internal\"\nport = "...)
	dst = strconv.AppendInt(dst, httpPort, 10)
	dst = append(dst, "\nworkers = "...)
	dst = strconv.AppendInt(dst, workers, 10)
	dst = append(dst, "\ntls = "...)
	dst = strconv.AppendBool(dst, i%2 == 0)
	dst = append(dst, "\nports_alt = ["...)
	dst = strconv.AppendInt(dst, 8080+i%10, 10)
	dst = append(dst, ", "...)
	dst = strconv.AppendInt(dst, 8443+i%10, 10)
	dst = append(dst, ", ["...)
	dst = strconv.AppendInt(dst, 10+i%5, 10)
	dst = append(dst, ", "...)
	dst = strconv.AppendInt(dst, 20+i%7, 10)
	dst = append(dst, "]]\n\n[limits]\nmax_conn = "...)
	dst = strconv.AppendInt(dst, 1024+i%4096, 10)
	dst = append(dst, "\ntimeouts = ["...)
	dst = strconv.AppendInt(dst, 50+i%50, 10)
	dst = append(dst, ", "...)
	dst = strconv.AppendInt(dst, 200+i%100, 10)
	dst = append(dst, ", "...)
	dst = strconv.AppendInt(dst, 1000+i%500, 10)
	dst = append(dst, "]\nmatrix = [["...)
	dst = strconv.AppendInt(dst, i%11, 10)
	dst = append(dst, ", "...)
	dst = strconv.AppendInt(dst, i%13, 10)
	dst = append(dst, "], ["...)
	dst = strconv.AppendInt(dst, -1-i%7, 10)
	dst = append(dst, ", "...)
	dst = strconv.AppendInt(dst, 100+i%29, 10)
	dst = append(dst, "]]\ntags = [\"edge\", \"region-"...)
	dst = append(dst, reg...)
	dst = append(dst, "\", \"tier-"...)
	dst = strconv.AppendInt(dst, i%3, 10)
	dst = append(dst, "\"]\n\n[routing.upstream]\nprimary = { host = \"up-"...)
	dst = strconv.AppendInt(dst, i%13, 10)
	dst = append(dst, '.')
	dst = append(dst, reg...)
	dst = append(dst, ".svc\", port = "...)
	dst = strconv.AppendInt(dst, upPort, 10)
	dst = append(dst, ", weight = "...)
	dst = strconv.AppendInt(dst, upWeight, 10)
	dst = append(dst, ", active = true }\nbackup = { host = \"bk-"...)
	dst = strconv.AppendInt(dst, i%11, 10)
	dst = append(dst, '.')
	dst = append(dst, reg...)
	dst = append(dst, ".svc\", port = "...)
	dst = strconv.AppendInt(dst, upPort+1, 10)
	dst = append(dst, ", weight = "...)
	dst = strconv.AppendInt(dst, 101-upWeight, 10)
	dst = append(dst, ", active = "...)
	dst = strconv.AppendBool(dst, i%5 != 0)
	dst = append(dst, " }\nretries = { count = "...)
	dst = strconv.AppendInt(dst, 1+i%5, 10)
	dst = append(dst, ", backoff = ["...)
	dst = strconv.AppendInt(dst, 10+i%20, 10)
	dst = append(dst, ", "...)
	dst = strconv.AppendInt(dst, 40+i%40, 10)
	dst = append(dst, ", "...)
	dst = strconv.AppendInt(dst, 160+i%80, 10)
	dst = append(dst, "] }\n"...)
	for k := int64(0); k < 12; k++ {
		seed := i*13 + k*7
		p := 10000 + (seed*37)%40000
		dst = append(dst, "\n[routing.rule_"...)
		dst = strconv.AppendInt(dst, k, 10)
		dst = append(dst, "]\nmatch = \"/v"...)
		dst = strconv.AppendInt(dst, 1+seed%3, 10)
		dst = append(dst, "/svc-"...)
		dst = strconv.AppendInt(dst, seed%19, 10)
		dst = append(dst, "/items\"\nenabled = "...)
		dst = strconv.AppendBool(dst, seed%4 != 0)
		dst = append(dst, "\npriority = "...)
		dst = strconv.AppendInt(dst, -50+seed%200, 10)
		dst = append(dst, "\nheader = \"X-Trace-\\\""...)
		dst = strconv.AppendInt(dst, seed%99, 10)
		dst = append(dst, "\\\"\\treg\\\\"...)
		dst = append(dst, reg...)
		dst = append(dst, "\"\nweights = ["...)
		dst = strconv.AppendInt(dst, 1+seed%10, 10)
		dst = append(dst, ", "...)
		dst = strconv.AppendInt(dst, 10+seed%20, 10)
		dst = append(dst, ", ["...)
		dst = strconv.AppendInt(dst, seed%7, 10)
		dst = append(dst, ", "...)
		dst = strconv.AppendInt(dst, seed%13, 10)
		dst = append(dst, "]]\ntarget = { host = \"ep-"...)
		dst = strconv.AppendInt(dst, seed%23, 10)
		dst = append(dst, '.')
		dst = append(dst, reg...)
		dst = append(dst, ".svc\", port = "...)
		dst = strconv.AppendInt(dst, p, 10)
		dst = append(dst, ", tls = "...)
		dst = strconv.AppendBool(dst, seed%2 == 0)
		dst = append(dst, ", tags = [\"r"...)
		dst = strconv.AppendInt(dst, k, 10)
		dst = append(dst, "\", \""...)
		dst = append(dst, reg...)
		dst = append(dst, "\"] }\n"...)
	}
	return dst
}

func fnvUpdate(buf []byte, h uint32) uint32 {
	for _, b := range buf {
		h ^= uint32(b)
		h *= 16777619
	}
	return h
}

func main() {
	var parsedOk, validOk, validErrs, canonicalMatch, canonicalBytes, portSum int64
	checksum := uint32(2166136261)
	var stats AstStats
	srcBuf := make([]byte, 0, 1024)
	canonBuf := make([]byte, 0, 1024)
	againBuf := make([]byte, 0, 1024)
	tokScratch := make([]Token, 0, 256)

	for i := int64(0); i < 600; i++ {
		src := makeConfigSource(srcBuf[:0], i)
		secs, toks, err := parseToml(src, tokScratch)
		tokScratch = toks
		if err != nil {
			continue
		}
		parsedOk++
		canon := serializeDoc(canonBuf[:0], secs)
		canonicalBytes += int64(len(canon))
		checksum = fnvUpdate(canon, checksum)
		secs2, toks2, err2 := parseToml(canon, tokScratch)
		tokScratch = toks2
		if err2 == nil {
			again := serializeDoc(againBuf[:0], secs2)
			if bytes.Equal(again, canon) {
				canonicalMatch++
			}
		}
		for s := range secs {
			for e := range secs[s].Entries {
				countVal(&stats, &secs[s].Entries[e].Value)
			}
		}
		pAdd, eCnt := validateConfig(secs)
		if eCnt == 0 {
			validOk++
			portSum += pAdd
		} else {
			validErrs += eCnt
		}
	}

	_, _, badErr := parseToml([]byte("[bad\nkey = 1"), tokScratch)
	badSyntax := "ok"
	if badErr != nil {
		badSyntax = fmt.Sprintf("err@%d:%d", badErr.Line, badErr.Column)
	}
	fmt.Fprintf(os.Stdout, "configs=600 parsed=%d valid=%d errs=%d canonOk=%d canonBytes=%d vals=%d intSum=%d strChars=%d portSum=%d checksum=%d syntax=%s\n",
		parsedOk, validOk, validErrs, canonicalMatch, canonicalBytes, stats.values, stats.intSum, stats.strChars, portSum, checksum, badSyntax)
}
