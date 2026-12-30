package main

import (
	"fmt"
	"strings"
)

type modeTag uint8

const (
	modeJS modeTag = iota
	modeJSNonExpressionParen
	modeInterpolationInTemplate
	modeInterpolationInJSX
	modeJSXTag
	modeJSXTagEnd
	modeJSXChildren
)

type modeEntry struct {
	tag     modeTag
	nesting int
}

const (
	tokRegex         uint32 = 1
	tokPunctuator    uint32 = 2
	tokPrivateIdent  uint32 = 3
	tokIdent         uint32 = 4
	tokString        uint32 = 5
	tokNumber        uint32 = 6
	tokNoSubTemplate uint32 = 7
	tokTemplateHead  uint32 = 8
	tokTemplateMid   uint32 = 9
	tokTemplateTail  uint32 = 10
	tokJSXPunctuator uint32 = 11
	tokJSXIdent      uint32 = 12
	tokJSXString     uint32 = 13
	tokJSXText       uint32 = 14
	tokWhiteSpace    uint32 = 15
	tokLineTerm      uint32 = 16
	tokMultiComment  uint32 = 17
	tokSingleComment uint32 = 18
	tokInvalid       uint32 = 19
	tokJSXInvalid    uint32 = 20
)

// Character classification bitmasks for fast single-load ASCII checks.
const (
	chDigit      uint8 = 1 << 0
	chHex        uint8 = 1 << 1
	chOct        uint8 = 1 << 2
	chIdentStart uint8 = 1 << 3
	chIdentCont  uint8 = 1 << 4
	chJSXCont    uint8 = 1 << 5
	chSpace      uint8 = 1 << 6
	chExprPre    uint8 = 1 << 7
)

var charFlags [256]uint8

func init() {
	for c := '0'; c <= '9'; c++ {
		charFlags[c] |= chDigit | chHex | chIdentCont | chJSXCont
		if c <= '7' {
			charFlags[c] |= chOct
		}
	}
	for c := 'A'; c <= 'Z'; c++ {
		charFlags[c] |= chIdentStart | chIdentCont | chJSXCont
		if c <= 'F' {
			charFlags[c] |= chHex
		}
	}
	for c := 'a'; c <= 'z'; c++ {
		charFlags[c] |= chIdentStart | chIdentCont | chJSXCont
		if c <= 'f' {
			charFlags[c] |= chHex
		}
	}
	charFlags['$'] |= chIdentStart | chIdentCont | chJSXCont
	charFlags['_'] |= chIdentStart | chIdentCont | chJSXCont
	charFlags['-'] |= chJSXCont

	charFlags[' '] |= chSpace
	charFlags['\t'] |= chSpace
	charFlags['\v'] |= chSpace
	charFlags['\f'] |= chSpace

	for _, c := range []byte{'{', '}', '(', '[', ',', ';', '<', '>', '=', '*', '%', '&', '|', '^', '!', '~', '?', ':'} {
		charFlags[c] |= chExprPre
	}
}

func isDigit(c byte) bool      { return charFlags[c]&chDigit != 0 }
func isHexDigit(c byte) bool   { return charFlags[c]&chHex != 0 }
func isOctDigit(c byte) bool   { return charFlags[c]&chOct != 0 }
func isBinDigit(c byte) bool   { return c == '0' || c == '1' }
func isIdentStart(c byte) bool { return charFlags[c]&chIdentStart != 0 }
func isIdentCont(c byte) bool  { return charFlags[c]&chIdentCont != 0 }
func isJSXCont(c byte) bool    { return charFlags[c]&chJSXCont != 0 }
func isSpace(c byte) bool      { return charFlags[c]&chSpace != 0 }
func isLineTerm(c byte) bool   { return c == '\n' || c == '\r' }

func isTokensPrecedingExpression(tok string) bool {
	n := len(tok)
	if n == 0 {
		return true
	}
	if charFlags[tok[n-1]]&chExprPre != 0 {
		return true
	}
	switch tok {
	case "/", "+", "-", "...",
		"?InterpolationInJSX",
		"?InterpolationInTemplate",
		"?NoLineTerminatorHere",
		"?NonExpressionParenEnd",
		"?UnaryIncDec":
		return true
	}
	return false
}

func isTokensNotPrecedingObjectLiteral(tok string) bool {
	switch tok {
	case "", "=>", ";", "]", ")", "{", "}", "else",
		"?NoLineTerminatorHere", "?NonExpressionParenEnd":
		return true
	}
	return false
}

func isKeywordsWithExpressionAfter(tok string) bool {
	switch tok {
	case "await", "case", "default", "delete", "do", "else",
		"instanceof", "new", "return", "throw", "typeof", "void", "yield":
		return true
	}
	return false
}

func isKeywordsWithNoLineTerminatorAfter(tok string) bool {
	return tok == "return" || tok == "throw" || tok == "yield"
}

func isNonExpressionParenKeyword(tok string) bool {
	return tok == "for" || tok == "if" || tok == "while" || tok == "with"
}

func scanRegexBody(src string, i int) (end int, closed bool) {
	n := len(src)
	for i < n {
		c := src[i]
		if c == '\n' || c == '\r' {
			return i, false
		}
		if c == '/' {
			i++
			for i < n && isIdentCont(src[i]) {
				i++
			}
			return i, true
		}
		if c == '\\' {
			if i+1 < n && !isLineTerm(src[i+1]) {
				i += 2
				continue
			}
			return i + 1, false
		}
		if c == '[' {
			j := i + 1
			clsClosed := false
			for j < n {
				cc := src[j]
				if cc == '\n' || cc == '\r' {
					break
				}
				if cc == ']' {
					j++
					clsClosed = true
					break
				}
				if cc == '\\' {
					if j+1 < n && !isLineTerm(src[j+1]) {
						j += 2
						continue
					}
					break
				}
				j++
			}
			if clsClosed {
				i = j
			} else {
				i++
			}
			continue
		}
		i++
	}
	return i, false
}

func matchPunctuator(src string, pos int) int {
	n := len(src)
	c0 := src[pos]
	var c1, c2, c3 byte
	if pos+1 < n {
		c1 = src[pos+1]
	}
	if pos+2 < n {
		c2 = src[pos+2]
	}
	if pos+3 < n {
		c3 = src[pos+3]
	}
	switch c0 {
	case '-':
		if c1 == '-' || c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '+':
		if c1 == '+' || c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '=':
		if c1 == '>' {
			return pos + 2
		}
		if c1 == '=' {
			if c2 == '=' {
				return pos + 3
			}
			return pos + 2
		}
		return pos + 1
	case '.':
		if c1 == '.' && c2 == '.' {
			return pos + 3
		}
		if pos+1 < n && isDigit(c1) {
			return -1
		}
		return pos + 1
	case '?':
		if c1 == '.' && !(pos+2 < n && isDigit(c2)) {
			return pos + 2
		}
		if c1 == '?' {
			if c2 == '=' {
				return pos + 3
			}
			return pos + 2
		}
		return pos + 1
	case '&':
		if c1 == '&' {
			if c2 == '=' {
				return pos + 3
			}
			return pos + 2
		}
		if c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '|':
		if c1 == '|' {
			if c2 == '=' {
				return pos + 3
			}
			return pos + 2
		}
		if c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '*':
		if c1 == '*' {
			if c2 == '=' {
				return pos + 3
			}
			return pos + 2
		}
		if c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '<':
		if c1 == '<' {
			if c2 == '=' {
				return pos + 3
			}
			return pos + 2
		}
		if c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '>':
		if c1 == '>' {
			if c2 == '>' {
				if c3 == '=' {
					return pos + 4
				}
				return pos + 3
			}
			if c2 == '=' {
				return pos + 3
			}
			return pos + 2
		}
		if c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '!':
		if c1 == '=' {
			if c2 == '=' {
				return pos + 3
			}
			return pos + 2
		}
		return pos + 1
	case '%', '^':
		if c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '/':
		if c1 == '/' || c1 == '*' {
			return -1
		}
		if c1 == '=' {
			return pos + 2
		}
		return pos + 1
	case '~', ',', ':', ';', '[', ']', '(', ')', '{', '}':
		return pos + 1
	default:
		return -1
	}
}

func matchUnicodeEscape(src string, pos int) int {
	n := len(src)
	if pos+2 >= n || src[pos] != '\\' || src[pos+1] != 'u' {
		return -1
	}
	if src[pos+2] == '{' {
		j := pos + 3
		for j < n && isHexDigit(src[j]) {
			j++
		}
		if j > pos+3 && j < n && src[j] == '}' {
			return j + 1
		}
		return -1
	}
	if pos+5 < n &&
		isHexDigit(src[pos+2]) && isHexDigit(src[pos+3]) &&
		isHexDigit(src[pos+4]) && isHexDigit(src[pos+5]) {
		return pos + 6
	}
	return -1
}

func matchIdentifier(src string, pos int) (end int, isPrivate bool) {
	n := len(src)
	start := pos
	if src[pos] == '#' {
		isPrivate = true
		start = pos + 1
		if start >= n {
			return -1, false
		}
	}
	i := start
	if isIdentStart(src[i]) {
		i++
	} else if src[i] == '\\' {
		esc := matchUnicodeEscape(src, i)
		if esc < 0 {
			return -1, false
		}
		i = esc
	} else {
		return -1, false
	}
	for i < n {
		c := src[i]
		if isIdentCont(c) {
			i++
		} else if c == '\\' {
			esc := matchUnicodeEscape(src, i)
			if esc < 0 {
				break
			}
			i = esc
		} else {
			break
		}
	}
	return i, isPrivate
}

func scanStringBody(src string, i int, quote byte) (end int, closed bool) {
	n := len(src)
	for i < n {
		c := src[i]
		if c == '\n' || c == '\r' {
			return i, false
		}
		if c == quote {
			return i + 1, true
		}
		if c == '\\' {
			if i+1 >= n {
				return i, false
			}
			if src[i+1] == '\r' && i+2 < n && src[i+2] == '\n' {
				i += 3
			} else {
				i += 2
			}
			continue
		}
		i++
	}
	return i, false
}

func scanSepDec(src string, i int) int {
	n := len(src)
	for i < n {
		if isDigit(src[i]) {
			i++
		} else if src[i] == '_' && i+1 < n && isDigit(src[i+1]) {
			i += 2
		} else {
			break
		}
	}
	return i
}

func scanSepHex(src string, i int) int {
	n := len(src)
	for i < n {
		if isHexDigit(src[i]) {
			i++
		} else if src[i] == '_' && i+1 < n && isHexDigit(src[i+1]) {
			i += 2
		} else {
			break
		}
	}
	return i
}

func scanSepOct(src string, i int) int {
	n := len(src)
	for i < n {
		if isOctDigit(src[i]) {
			i++
		} else if src[i] == '_' && i+1 < n && isOctDigit(src[i+1]) {
			i += 2
		} else {
			break
		}
	}
	return i
}

func scanSepBin(src string, i int) int {
	n := len(src)
	for i < n {
		if isBinDigit(src[i]) {
			i++
		} else if src[i] == '_' && i+1 < n && isBinDigit(src[i+1]) {
			i += 2
		} else {
			break
		}
	}
	return i
}

func scanExponent(src string, i int) int {
	n := len(src)
	if i >= n || (src[i] != 'e' && src[i] != 'E') {
		return i
	}
	j := i + 1
	if j < n && (src[j] == '+' || src[j] == '-') {
		j++
	}
	if j < n && isDigit(src[j]) {
		return scanSepDec(src, j+1)
	}
	return i
}

func scanFracAndExp(src string, i int) int {
	n := len(src)
	if i < n && src[i] == '.' {
		if i+1 < n && isDigit(src[i+1]) {
			i = scanSepDec(src, i+2)
		} else {
			i++
		}
	}
	return scanExponent(src, i)
}

func matchNumber(src string, pos int) int {
	n := len(src)
	c0 := src[pos]
	if c0 == '0' {
		if pos+1 < n {
			c1 := src[pos+1]
			switch c1 {
			case 'x', 'X':
				if pos+2 < n && isHexDigit(src[pos+2]) {
					end := scanSepHex(src, pos+3)
					if end < n && src[end] == 'n' {
						return end + 1
					}
					return end
				}
			case 'o', 'O':
				if pos+2 < n && isOctDigit(src[pos+2]) {
					end := scanSepOct(src, pos+3)
					if end < n && src[end] == 'n' {
						return end + 1
					}
					return end
				}
			case 'b', 'B':
				if pos+2 < n && isBinDigit(src[pos+2]) {
					end := scanSepBin(src, pos+3)
					if end < n && src[end] == 'n' {
						return end + 1
					}
					return end
				}
			case 'n':
				return pos + 2
			}
			if isDigit(c1) {
				i := pos + 1
				has89 := false
				for i < n && isDigit(src[i]) {
					if src[i] == '8' || src[i] == '9' {
						has89 = true
					}
					i++
				}
				if has89 {
					return scanFracAndExp(src, i)
				}
				return i
			}
		}
		return scanFracAndExp(src, pos+1)
	}
	if c0 >= '1' && c0 <= '9' {
		end := scanSepDec(src, pos+1)
		if end < n && src[end] == 'n' {
			return end + 1
		}
		return scanFracAndExp(src, end)
	}
	if c0 == '.' && pos+1 < n && isDigit(src[pos+1]) {
		return scanExponent(src, scanSepDec(src, pos+2))
	}
	return -1
}

// scanTemplateBody returns end and kind: 0 = unclosed, 1 = closed with `, 2 = ${.
func scanTemplateBody(src string, i int) (end int, kind int) {
	n := len(src)
	for i < n {
		c := src[i]
		if c == '`' {
			return i + 1, 1
		}
		if c == '$' && i+1 < n && src[i+1] == '{' {
			return i + 2, 2
		}
		if c == '\\' {
			if i+1 < n {
				i += 2
				continue
			}
			return i, 0
		}
		i++
	}
	return i, 0
}

type lexResult struct {
	count        int
	regexCount   int
	templateCnt  int
	jsxCount     int
	commentCount int
	checksum     uint32
}

func tokenize(src string, jsx bool) lexResult {
	n := len(src)
	pos := 0
	lastSig := ""
	var stackBuf [16]modeEntry
	stack := append(stackBuf[:0], modeEntry{tag: modeJS})
	var bracesBuf [32]bool
	braces := bracesBuf[:0]
	parenNesting := 0
	postfixIncDec := false

	var res lexResult

	record := func(tokType uint32, from, to int, closed bool) {
		tokLen := uint32(to - from)
		first := uint32(src[from])
		last := uint32(src[to-1])
		var cFlag uint32
		if closed {
			cFlag = 1
		}
		res.checksum = (res.checksum*31 + (tokType*131 + tokLen*17 + first*7 + last*3 + cFlag)) & 0x7fffffff
		res.count++
		switch tokType {
		case tokRegex:
			res.regexCount++
		case tokNoSubTemplate, tokTemplateHead, tokTemplateMid, tokTemplateTail:
			res.templateCnt++
		case tokJSXPunctuator, tokJSXIdent, tokJSXString, tokJSXText, tokJSXInvalid:
			res.jsxCount++
		case tokMultiComment, tokSingleComment:
			res.commentCount++
		}
		pos = to
	}

	for pos < n {
		mode := stack[len(stack)-1]
		c := src[pos]

		switch mode.tag {
		case modeJS, modeJSNonExpressionParen, modeInterpolationInTemplate, modeInterpolationInJSX:
			// Fast first-byte dispatch (semantically identical to the js-tokens priority order).
			if isSpace(c) {
				end := pos + 1
				for end < n && isSpace(src[end]) {
					end++
				}
				record(tokWhiteSpace, pos, end, true)
				continue
			}
			if isLineTerm(c) {
				end := pos + 1
				if c == '\r' && pos+1 < n && src[pos+1] == '\n' {
					end = pos + 2
				}
				postfixIncDec = false
				if isKeywordsWithNoLineTerminatorAfter(lastSig) {
					lastSig = "?NoLineTerminatorHere"
				}
				record(tokLineTerm, pos, end, true)
				continue
			}
			if isIdentStart(c) {
				end := pos + 1
				for end < n {
					cc := src[end]
					if isIdentCont(cc) {
						end++
					} else if cc == '\\' {
						esc := matchUnicodeEscape(src, end)
						if esc < 0 {
							break
						}
						end = esc
					} else {
						break
					}
				}
				word := src[pos:end]
				nextSig := word
				if isNonExpressionParenKeyword(word) && lastSig != "." && lastSig != "?." {
					nextSig = "?NonExpressionParenKeyword"
				}
				lastSig = nextSig
				postfixIncDec = !isKeywordsWithExpressionAfter(word)
				record(tokIdent, pos, end, true)
				continue
			}
			if isDigit(c) {
				numEnd := matchNumber(src, pos)
				lastSig = src[pos:numEnd]
				postfixIncDec = true
				record(tokNumber, pos, numEnd, true)
				continue
			}
			if c == '"' || c == '\'' {
				end, closed := scanStringBody(src, pos+1, c)
				lastSig = src[pos:end]
				postfixIncDec = true
				record(tokString, pos, end, closed)
				continue
			}
			if c == '`' {
				end, kind := scanTemplateBody(src, pos+1)
				if kind == 2 {
					lastSig = "?InterpolationInTemplate"
					stack = append(stack, modeEntry{tag: modeInterpolationInTemplate, nesting: len(braces)})
					postfixIncDec = false
					record(tokTemplateHead, pos, end, true)
				} else {
					lastSig = src[pos:end]
					postfixIncDec = true
					record(tokNoSubTemplate, pos, end, kind == 1)
				}
				continue
			}
			if c == '/' {
				if pos+1 < n && src[pos+1] == '*' {
					end := pos + 2
					closed := false
					hasNL := false
					for end < n {
						cc := src[end]
						if cc == '*' && end+1 < n && src[end+1] == '/' {
							end += 2
							closed = true
							break
						}
						if cc == '\n' || cc == '\r' {
							hasNL = true
						}
						end++
					}
					if hasNL {
						postfixIncDec = false
						if isKeywordsWithNoLineTerminatorAfter(lastSig) {
							lastSig = "?NoLineTerminatorHere"
						}
					}
					record(tokMultiComment, pos, end, closed)
					continue
				}
				if pos+1 < n && src[pos+1] == '/' {
					end := pos + 2
					for end < n && !isLineTerm(src[end]) {
						end++
					}
					postfixIncDec = false
					record(tokSingleComment, pos, end, true)
					continue
				}
				if isTokensPrecedingExpression(lastSig) || isKeywordsWithExpressionAfter(lastSig) {
					end, closed := scanRegexBody(src, pos+1)
					lastSig = src[pos:end]
					postfixIncDec = true
					record(tokRegex, pos, end, closed)
					continue
				}
				pEnd := pos + 1
				if pEnd < n && src[pEnd] == '=' {
					pEnd++
				}
				lastSig = src[pos:pEnd]
				postfixIncDec = false
				record(tokPunctuator, pos, pEnd, true)
				continue
			}
			if c == '#' || c == '\\' {
				if end, isPriv := matchIdentifier(src, pos); end >= 0 {
					word := src[pos:end]
					nextSig := word
					if isNonExpressionParenKeyword(word) && lastSig != "." && lastSig != "?." {
						nextSig = "?NonExpressionParenKeyword"
					}
					lastSig = nextSig
					postfixIncDec = !isKeywordsWithExpressionAfter(word)
					tokType := tokIdent
					if isPriv {
						tokType = tokPrivateIdent
					}
					record(tokType, pos, end, true)
					continue
				}
			} else if pEnd := matchPunctuator(src, pos); pEnd >= 0 {
				punct := src[pos:pEnd]
				switch punct {
				case "(":
					if lastSig == "?NonExpressionParenKeyword" {
						stack = append(stack, modeEntry{tag: modeJSNonExpressionParen, nesting: parenNesting})
					}
					parenNesting++
					lastSig = "("
					postfixIncDec = false
					record(tokPunctuator, pos, pEnd, true)
				case ")":
					parenNesting--
					if mode.tag == modeJSNonExpressionParen && parenNesting == mode.nesting {
						stack = stack[:len(stack)-1]
						lastSig = "?NonExpressionParenEnd"
						postfixIncDec = false
					} else {
						lastSig = ")"
						postfixIncDec = true
					}
					record(tokPunctuator, pos, pEnd, true)
				case "{":
					isExpr := !isTokensNotPrecedingObjectLiteral(lastSig) &&
						(isTokensPrecedingExpression(lastSig) || isKeywordsWithExpressionAfter(lastSig))
					braces = append(braces, isExpr)
					lastSig = "{"
					postfixIncDec = false
					record(tokPunctuator, pos, pEnd, true)
				case "}":
					if mode.tag == modeInterpolationInTemplate && len(braces) == mode.nesting {
						end, kind := scanTemplateBody(src, pos+1)
						if kind == 2 {
							lastSig = "?InterpolationInTemplate"
							postfixIncDec = false
							record(tokTemplateMid, pos, end, true)
						} else {
							stack = stack[:len(stack)-1]
							lastSig = src[pos:end]
							postfixIncDec = true
							record(tokTemplateTail, pos, end, kind == 1)
						}
						continue
					}
					if mode.tag == modeInterpolationInJSX && len(braces) == mode.nesting {
						stack = stack[:len(stack)-1]
						lastSig = "}"
						record(tokJSXPunctuator, pos, pos+1, true)
						continue
					}
					isExpr := false
					if len(braces) > 0 {
						isExpr = braces[len(braces)-1]
						braces = braces[:len(braces)-1]
					}
					postfixIncDec = isExpr
					if isExpr {
						lastSig = "?ExpressionBraceEnd"
					} else {
						lastSig = "}"
					}
					record(tokPunctuator, pos, pEnd, true)
				case "]":
					lastSig = "]"
					postfixIncDec = true
					record(tokPunctuator, pos, pEnd, true)
				case "++", "--":
					if postfixIncDec {
						lastSig = "?PostfixIncDec"
					} else {
						lastSig = "?UnaryIncDec"
					}
					record(tokPunctuator, pos, pEnd, true)
				case "<":
					if jsx && (isTokensPrecedingExpression(lastSig) || isKeywordsWithExpressionAfter(lastSig)) {
						stack = append(stack, modeEntry{tag: modeJSXTag})
						lastSig = "<"
						record(tokJSXPunctuator, pos, pos+1, true)
						continue
					}
					lastSig = "<"
					postfixIncDec = false
					record(tokPunctuator, pos, pEnd, true)
				default:
					lastSig = punct
					postfixIncDec = false
					record(tokPunctuator, pos, pEnd, true)
				}
				continue
			} else if c == '.' && pos+1 < n && isDigit(src[pos+1]) {
				numEnd := scanExponent(src, scanSepDec(src, pos+2))
				lastSig = src[pos:numEnd]
				postfixIncDec = true
				record(tokNumber, pos, numEnd, true)
				continue
			}

		case modeJSXTag, modeJSXTagEnd:
			// JSXPunctuator
			isJSXPunct := false
			switch c {
			case '<', '>', '.', ':', '=', '{', '}':
				isJSXPunct = true
			case '/':
				if pos+1 >= n || (src[pos+1] != '/' && src[pos+1] != '*') {
					isJSXPunct = true
				}
			}
			if isJSXPunct {
				pEnd := pos + 1
				switch c {
				case '<':
					stack = append(stack, modeEntry{tag: modeJSXTag})
					lastSig = "<"
				case '>':
					stack = stack[:len(stack)-1]
					if lastSig == "/" || mode.tag == modeJSXTagEnd {
						lastSig = "?JSX"
						postfixIncDec = true
					} else {
						stack = append(stack, modeEntry{tag: modeJSXChildren})
						lastSig = ">"
					}
				case '{':
					stack = append(stack, modeEntry{tag: modeInterpolationInJSX, nesting: len(braces)})
					lastSig = "?InterpolationInJSX"
					postfixIncDec = false
				case '/':
					if lastSig == "<" {
						stack = stack[:len(stack)-1]
						if len(stack) > 0 && stack[len(stack)-1].tag == modeJSXChildren {
							stack = stack[:len(stack)-1]
						}
						stack = append(stack, modeEntry{tag: modeJSXTagEnd})
					}
					lastSig = "/"
				default:
					lastSig = src[pos:pEnd]
				}
				record(tokJSXPunctuator, pos, pEnd, true)
				continue
			}

			// JSXIdentifier
			if isIdentStart(c) {
				end := pos + 1
				for end < n && isJSXCont(src[end]) {
					end++
				}
				lastSig = src[pos:end]
				record(tokJSXIdent, pos, end, true)
				continue
			}

			// JSXString
			if c == '"' || c == '\'' {
				end := pos + 1
				closed := false
				for end < n {
					if src[end] == c {
						end++
						closed = true
						break
					}
					end++
				}
				lastSig = src[pos:end]
				record(tokJSXString, pos, end, closed)
				continue
			}

		case modeJSXChildren:
			if c == '<' {
				stack = append(stack, modeEntry{tag: modeJSXTag})
				lastSig = "<"
				record(tokJSXPunctuator, pos, pos+1, true)
				continue
			}
			if c == '{' {
				stack = append(stack, modeEntry{tag: modeInterpolationInJSX, nesting: len(braces)})
				lastSig = "?InterpolationInJSX"
				postfixIncDec = false
				record(tokJSXPunctuator, pos, pos+1, true)
				continue
			}
			if c != '>' && c != '}' {
				end := pos + 1
				for end < n {
					cc := src[end]
					if cc == '<' || cc == '>' || cc == '{' || cc == '}' {
						break
					}
					end++
				}
				lastSig = src[pos:end]
				record(tokJSXText, pos, end, true)
				continue
			}
		}

		// Fallback: WhiteSpace, LineTerminatorSequence, MultiLineComment, SingleLineComment, Invalid.
		if isSpace(c) {
			end := pos + 1
			for end < n && isSpace(src[end]) {
				end++
			}
			record(tokWhiteSpace, pos, end, true)
			continue
		}
		if isLineTerm(c) {
			end := pos + 1
			if c == '\r' && pos+1 < n && src[pos+1] == '\n' {
				end = pos + 2
			}
			postfixIncDec = false
			if isKeywordsWithNoLineTerminatorAfter(lastSig) {
				lastSig = "?NoLineTerminatorHere"
			}
			record(tokLineTerm, pos, end, true)
			continue
		}
		if c == '/' && pos+1 < n && src[pos+1] == '*' {
			end := pos + 2
			closed := false
			hasNL := false
			for end < n {
				cc := src[end]
				if cc == '*' && end+1 < n && src[end+1] == '/' {
					end += 2
					closed = true
					break
				}
				if cc == '\n' || cc == '\r' {
					hasNL = true
				}
				end++
			}
			if hasNL {
				postfixIncDec = false
				if isKeywordsWithNoLineTerminatorAfter(lastSig) {
					lastSig = "?NoLineTerminatorHere"
				}
			}
			record(tokMultiComment, pos, end, closed)
			continue
		}
		if c == '/' && pos+1 < n && src[pos+1] == '/' {
			end := pos + 2
			for end < n && !isLineTerm(src[end]) {
				end++
			}
			postfixIncDec = false
			record(tokSingleComment, pos, end, true)
			continue
		}

		lastSig = src[pos : pos+1]
		postfixIncDec = false
		if mode.tag == modeJSXTag || mode.tag == modeJSXTagEnd || mode.tag == modeJSXChildren {
			record(tokJSXInvalid, pos, pos+1, true)
		} else {
			record(tokInvalid, pos, pos+1, true)
		}
	}

	return res
}

var jsParserCorpus = strings.Join([]string{
	"\"use strict\";",
	"/* Stateful JavaScript tokenizer benchmark corpus",
	" * Exercises regex vs division, templates, comments, numbers, and keywords.",
	" */",
	"function scanModule(input, options) {",
	"  const flags = options?.flags ?? 0x1f_ff;",
	"  const mask = 0b1010_0101n | 0o755n;",
	"  let index = 0, line = 1, col = 0, total = 0.0;",
	"  const rxIdent = /^[a-zA-Z_$][a-zA-Z0-9_$]*$/;",
	"  const rxComment = /\\/\\*(?:[^*]|\\*(?!\\/))*\\*\\//g;",
	"  const rxSlash = /[^\\/\\\\\\[]+(?:\\\\.[^\\/\\\\\\[]*|\\[(?:[^\\]\\\\]|\\\\.)*\\])*/;",
	"  for (let i = 0; i < input.length; i++) {",
	"    const ch = input[i];",
	"    if (ch === \"/\" && input[i + 1] !== \"/\") /foo[a/b]bar/gi.test(input);",
	"    const ratio = (total + 1.5e-3) / (i + 1) / 2.0;",
	"    const shifted = (flags >>> 2) + (flags << 1);",
	"    total += ratio ** 2 - (shifted & 255) % 17;",
	"    if (total > 1_000_000) {",
	"      return /* newline triggers ASI",
	"      */ /done/i;",
	"    }",
	"  }",
	"  class TokenizerState {",
	"    #depth = 0;",
	"    #tokens = [];",
	"    constructor(src) { this.src = src; }",
	"    advance(step = 1) {",
	"      this.#depth++;",
	"      const prev = --index + ++col;",
	"      const post = index++ / 4 + col-- / 2;",
	"      return typeof prev === \"number\" ? post : void 0;",
	"    }",
	"    format(name, count) {",
	"      return `tok:${name}=${count} (${{ ok: count > 0, msg: `nested:${count * 2 + 1}` }.msg})`;",
	"    }",
	"  }",
	"  const state = new TokenizerState(input);",
	"  const arrow = (x, y) => ({ sum: x + y, prod: x * y, div: x / y });",
	"  while (line < 10) /loop\\d+/u.exec(state.format(\"line\", line++));",
	"  // Single line comment with /slashes/ and \"quotes\" and `backticks`",
	"  const hex = 0xDEAD_BEEF, oct = 0o777, bin = 0b1100_1010, sci = .25e+4, big = 123_456n;",
	"  const esc = \"escaped \\\"quote\\\" and \\\\ slash\\nline2\";",
	"  const single = 'single\\'quoted\\\\str';",
	"  const plainTpl = `plain template with \\$ and \\` escapes`;",
	"  const spread = [...[1, 2, 3], arrow(hex, oct).div];",
	"  return { total, mask, rxIdent, rxComment, rxSlash, state, sci, big, esc, single, plainTpl, spread, bin };",
	"}",
	"",
}, "\n")

var jsxSourceCode = strings.Join([]string{
	"",
	"",
	"function Comment(props) {",
	"  return (",
	"    <div className=\"Comment\">",
	"      <div className=\"UserInfo\">",
	"        <Avatar user={props.author} />",
	"        <div className=\"UserInfo-name\">",
	"          {props.author.name}",
	"        </div>",
	"      </div>",
	"      <div className=\"Comment-text\">",
	"        {props.text}",
	"      </div>",
	"      <div className=\"Comment-date\">",
	"        {formatDate(props.date)}",
	"      </div>",
	"    </div>",
	"  );",
	"}",
	"",
	"",
}, "\n")

func main() {
	tokens := 0
	regexes := 0
	templates := 0
	jsx := 0
	comments := 0
	var checksum uint32

	for i := 0; i < 800; i++ {
		r := tokenize(jsParserCorpus, false)
		tokens += r.count
		regexes += r.regexCount
		templates += r.templateCnt
		jsx += r.jsxCount
		comments += r.commentCount
		checksum = (checksum*131 + r.checksum) & 0x7fffffff
	}
	for i := 0; i < 2000; i++ {
		r := tokenize(jsxSourceCode, true)
		tokens += r.count
		regexes += r.regexCount
		templates += r.templateCnt
		jsx += r.jsxCount
		comments += r.commentCount
		checksum = (checksum*131 + r.checksum) & 0x7fffffff
	}
	fmt.Printf("%d %d %d %d %d %d\n", tokens, regexes, templates, jsx, comments, checksum)
}
