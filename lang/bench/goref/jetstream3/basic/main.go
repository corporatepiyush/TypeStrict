package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ---- Octane / ARES-6 Robert Jenkins 32-bit hash RNG ----

const initialRNGSeed uint32 = 49734321

func nextRNG(seed *uint32) float64 {
	s := *seed
	s = (s + 0x7ed55d16) + (s << 12)
	s = (s ^ 0xc761c23c) ^ (s >> 19)
	s = (s + 0x165667b1) + (s << 5)
	s = (s + 0xd3a2646c) ^ (s << 9)
	s = (s + 0xfd7046c5) + (s << 3)
	s = (s ^ 0xb55a4f09) ^ (s >> 16)
	*seed = s
	return float64(s&0x0fffffff) / float64(0x10000000)
}

// ---- Lexer ----

type tokKind uint8

const (
	tokUserLineNumber tokKind = iota
	tokKeyword
	tokIdent
	tokNumber
	tokString
	tokOp
	tokRemark
	tokNewLine
	tokEOF
)

type token struct {
	kind       tokKind
	text       string
	strVal     string
	numVal     float64
	intVal     int
	sourceLine int
	userLine   int
}

func isKeyword(w string) bool {
	switch w {
	case "base", "data", "def", "dim", "end", "for", "go", "gosub", "goto", "if",
		"input", "let", "next", "on", "option", "print", "randomize", "read",
		"restore", "return", "step", "stop", "sub", "then", "to":
		return true
	}
	return false
}

func asciiLower(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			b := make([]byte, len(s))
			for j := 0; j < len(s); j++ {
				c := s[j]
				if c >= 'A' && c <= 'Z' {
					c += 'a' - 'A'
				}
				b[j] = c
			}
			return string(b)
		}
	}
	return s
}

func isSpace(c byte) bool      { return c == ' ' || c == '\t' || c == '\r' }
func isDigit(c byte) bool      { return c >= '0' && c <= '9' }
func isIdentStart(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' }
func isIdentCont(c byte) bool  { return isIdentStart(c) || isDigit(c) }

func lex(source string, out []token) []token {
	out = out[:0]
	n := len(source)
	lineStart := 0
	srcLine := 0
	for {
		lineEnd := lineStart
		for lineEnd < n && source[lineEnd] != '\n' {
			lineEnd++
		}
		srcLine++
		line := source[lineStart:lineEnd]
		ln := len(line)
		i := 0
		for i < ln && isSpace(line[i]) {
			i++
		}
		if i < ln {
			numStart := i
			uLine := 0
			for i < ln && isDigit(line[i]) {
				uLine = uLine*10 + int(line[i]-'0')
				i++
			}
			out = append(out, token{
				kind:       tokUserLineNumber,
				text:       line[numStart:i],
				intVal:     uLine,
				sourceLine: srcLine,
				userLine:   uLine,
			})
			for {
				for i < ln && isSpace(line[i]) {
					i++
				}
				if i >= ln {
					break
				}
				ch := line[i]
				if isIdentStart(ch) {
					s := i
					i++
					for i < ln && isIdentCont(line[i]) {
						i++
					}
					raw := line[s:i]
					low := asciiLower(raw)
					if low == "rem" {
						out = append(out, token{
							kind:       tokRemark,
							text:       line[s:],
							sourceLine: srcLine,
							userLine:   uLine,
						})
						break
					}
					k := tokIdent
					if isKeyword(low) {
						k = tokKeyword
					}
					out = append(out, token{
						kind:       k,
						text:       raw,
						strVal:     low,
						sourceLine: srcLine,
						userLine:   uLine,
					})
				} else if isDigit(ch) || (ch == '.' && i+1 < ln && isDigit(line[i+1])) {
					s := i
					if ch == '.' {
						i++
						for i < ln && isDigit(line[i]) {
							i++
						}
					} else {
						for i < ln && isDigit(line[i]) {
							i++
						}
						if i < ln && line[i] == '.' {
							i++
							for i < ln && isDigit(line[i]) {
								i++
							}
						}
					}
					if i < ln && (line[i] == 'e' || line[i] == 'E') {
						expOrig := i
						i++
						if i < ln && (line[i] == '+' || line[i] == '-') {
							i++
						}
						if i < ln && isDigit(line[i]) {
							for i < ln && isDigit(line[i]) {
								i++
							}
						} else {
							i = expOrig
						}
					}
					raw := line[s:i]
					v, _ := strconv.ParseFloat(raw, 64)
					out = append(out, token{
						kind:       tokNumber,
						text:       raw,
						numVal:     v,
						sourceLine: srcLine,
						userLine:   uLine,
					})
				} else if ch == '"' {
					s := i
					i++
					segStart := i
					var sb strings.Builder
					escaped := false
					for i < ln {
						if line[i] == '"' {
							if i+1 < ln && line[i+1] == '"' {
								if !escaped {
									escaped = true
								}
								sb.WriteString(line[segStart : i+1])
								i += 2
								segStart = i
							} else {
								if escaped {
									sb.WriteString(line[segStart:i])
								}
								i++
								break
							}
						} else {
							i++
						}
					}
					var val string
					if escaped {
						val = sb.String()
					} else if i > s+1 && line[i-1] == '"' {
						val = line[segStart : i-1]
					} else {
						val = line[segStart:i]
					}
					out = append(out, token{
						kind:       tokString,
						text:       line[s:i],
						strVal:     val,
						sourceLine: srcLine,
						userLine:   uLine,
					})
				} else if i+1 < ln && ((ch == '<' && (line[i+1] == '>' || line[i+1] == '=')) || (ch == '>' && line[i+1] == '=')) {
					out = append(out, token{
						kind:       tokOp,
						text:       line[i : i+2],
						sourceLine: srcLine,
						userLine:   uLine,
					})
					i += 2
				} else {
					out = append(out, token{
						kind:       tokOp,
						text:       line[i : i+1],
						sourceLine: srcLine,
						userLine:   uLine,
					})
					i++
				}
			}
			out = append(out, token{
				kind:       tokNewLine,
				text:       "\n",
				sourceLine: srcLine,
				userLine:   uLine,
			})
		}
		if lineEnd >= n {
			break
		}
		lineStart = lineEnd + 1
	}
	out = append(out, token{kind: tokEOF, text: "<eof>", sourceLine: srcLine + 1})
	return out
}

// ---- AST (flat arena representation) ----

type exprKind uint8

const (
	exConst exprKind = iota
	exApply
	exPow
	exMul
	exDiv
	exNeg
	exAdd
	exSub
)

type builtinKind uint8

const (
	biNone builtinKind = iota
	biRnd
	biAbs
	biAtn
	biCos
	biExp
	biInt
	biLog
	biSgn
	biSin
	biSqr
	biTan
)

func classifyBuiltin(name string) builtinKind {
	switch name {
	case "rnd":
		return biRnd
	case "abs":
		return biAbs
	case "atn":
		return biAtn
	case "cos":
		return biCos
	case "exp":
		return biExp
	case "int":
		return biInt
	case "log":
		return biLog
	case "sgn":
		return biSgn
	case "sin":
		return biSin
	case "sqr":
		return biSqr
	case "tan":
		return biTan
	default:
		return biNone
	}
}

type numExpr struct {
	kind    exprKind
	builtin builtinKind
	sym     int32
	left    int32 // or argStart for exApply
	right   int32 // or argCount for exApply
	val     float64
}

type strExpr struct {
	isVar bool
	sym   int32
	val   string
}

type cmpOp uint8

const (
	cmpEq cmpOp = iota
	cmpNe
	cmpLt
	cmpGt
	cmpLe
	cmpGe
)

func parseCmpOp(s string) cmpOp {
	switch s {
	case "=":
		return cmpEq
	case "<>":
		return cmpNe
	case "<":
		return cmpLt
	case ">":
		return cmpGt
	case "<=":
		return cmpLe
	default:
		return cmpGe
	}
}

type condExpr struct {
	isStr  bool
	op     cmpOp
	leftN  int32
	rightN int32
	leftS  strExpr
	rightS strExpr
}

type varRef struct {
	sym      int32
	argStart int32
	argCount int32
}

type printItemKind uint8

const (
	piComma printItemKind = iota
	piTab
	piStr
	piNum
)

type printItem struct {
	kind printItemKind
	expr int32
	strE strExpr
}

type dimItem struct {
	sym    int32
	nBound int8
	b0     int
	b1     int
}

type stmtKind uint8

const (
	stNoop stmtKind = iota
	stDef
	stLetNum
	stLetStr
	stGoto
	stGosub
	stIf
	stReturn
	stStop
	stOn
	stFor
	stNext
	stPrint
	stRead
	stRestore
	stDim
	stEnd
)

type stmt struct {
	lineNumber int
	kind       stmtKind

	// Common payload fields (kept compact and flat)
	sym        int32
	expr       int32
	expr2      int32
	expr3      int32
	target     int
	forSlot    int32
	strE       strExpr
	varR       varRef
	cond       condExpr
	rangeStart int32
	rangeCount int32
}

type program struct {
	exprs      []numExpr
	exprArgs   []int32
	paramSyms  []int32
	targets    []int
	printItems []printItem
	readVars   []varRef
	dimItems   []dimItem
	stmts      []stmt
	data       []float64
	base       int

	numSyms  map[string]int32
	strSyms  map[string]int32
	numCount int32
	strCount int32
	forCount int32
}

func (p *program) reset() {
	p.exprs = p.exprs[:0]
	p.exprArgs = p.exprArgs[:0]
	p.paramSyms = p.paramSyms[:0]
	p.targets = p.targets[:0]
	p.printItems = p.printItems[:0]
	p.readVars = p.readVars[:0]
	p.dimItems = p.dimItems[:0]
	p.stmts = p.stmts[:0]
	p.data = p.data[:0]
	p.base = 0
	clear(p.numSyms)
	clear(p.strSyms)
	p.numCount = 0
	p.strCount = 0
	p.forCount = 0
}

func (p *program) internNum(name string) int32 {
	if id, ok := p.numSyms[name]; ok {
		return id
	}
	id := p.numCount
	p.numCount++
	p.numSyms[name] = id
	return id
}

func (p *program) internStr(name string) int32 {
	if id, ok := p.strSyms[name]; ok {
		return id
	}
	id := p.strCount
	p.strCount++
	p.strSyms[name] = id
	return id
}

func (p *program) addExpr(e numExpr) int32 {
	id := int32(len(p.exprs))
	p.exprs = append(p.exprs, e)
	return id
}

// ---- Recursive-Descent Parser ----

type parser struct {
	toks []token
	pos  int
	prog *program
}

var eofTok = token{kind: tokEOF, text: "<eof>"}

func (p *parser) peek(off int) token {
	idx := p.pos + off
	if idx < len(p.toks) {
		return p.toks[idx]
	}
	return eofTok
}

func (p *parser) next() token {
	if p.pos < len(p.toks) {
		t := p.toks[p.pos]
		p.pos++
		return t
	}
	return eofTok
}

func (p *parser) isStrExpr() bool {
	t := p.peek(0)
	if t.kind == tokString {
		return true
	}
	if t.kind == tokIdent {
		return p.peek(1).text == "$"
	}
	return false
}

func (p *parser) parseNumArgs() (start, count int32) {
	var local [4]int32
	args := local[:0]
	for {
		args = append(args, p.parseNumExpr())
		if p.peek(0).text != "," {
			break
		}
		p.next()
	}
	p.next() // ')'
	start = int32(len(p.prog.exprArgs))
	p.prog.exprArgs = append(p.prog.exprArgs, args...)
	return start, int32(len(args))
}

func (p *parser) parsePrimary() int32 {
	t := p.next()
	switch t.kind {
	case tokIdent:
		name := t.strVal
		bi := classifyBuiltin(name)
		var sym int32
		if bi == biNone {
			sym = p.prog.internNum(name)
		}
		var argStart, argCount int32
		if p.peek(0).text == "(" {
			p.next()
			argStart, argCount = p.parseNumArgs()
		}
		return p.prog.addExpr(numExpr{
			kind:    exApply,
			builtin: bi,
			sym:     sym,
			left:    argStart,
			right:   argCount,
		})
	case tokNumber:
		return p.prog.addExpr(numExpr{kind: exConst, val: t.numVal})
	case tokOp:
		if t.text == "(" {
			e := p.parseNumExpr()
			p.next() // ')'
			return e
		}
	}
	return p.prog.addExpr(numExpr{kind: exConst, val: 0})
}

func (p *parser) parseFactor() int32 {
	e := p.parsePrimary()
	for p.peek(0).text == "^" {
		p.next()
		r := p.parsePrimary()
		e = p.prog.addExpr(numExpr{kind: exPow, left: e, right: r})
	}
	return e
}

func (p *parser) parseTerm() int32 {
	e := p.parseFactor()
	for {
		op := p.peek(0).text
		if op == "*" {
			p.next()
			r := p.parseFactor()
			e = p.prog.addExpr(numExpr{kind: exMul, left: e, right: r})
		} else if op == "/" {
			p.next()
			r := p.parseFactor()
			e = p.prog.addExpr(numExpr{kind: exDiv, left: e, right: r})
		} else {
			break
		}
	}
	return e
}

func (p *parser) parseNumExpr() int32 {
	neg := false
	t := p.peek(0).text
	if t == "+" {
		p.next()
	} else if t == "-" {
		neg = true
		p.next()
	}
	e := p.parseTerm()
	if neg {
		e = p.prog.addExpr(numExpr{kind: exNeg, left: e})
	}
	for {
		op := p.peek(0).text
		if op == "+" {
			p.next()
			r := p.parseTerm()
			e = p.prog.addExpr(numExpr{kind: exAdd, left: e, right: r})
		} else if op == "-" {
			p.next()
			r := p.parseTerm()
			e = p.prog.addExpr(numExpr{kind: exSub, left: e, right: r})
		} else {
			break
		}
	}
	return e
}

func (p *parser) parseStrExpr() strExpr {
	t := p.next()
	if t.kind == tokString {
		return strExpr{isVar: false, val: t.strVal}
	}
	if t.kind == tokIdent {
		p.next() // '$'
		return strExpr{isVar: true, sym: p.prog.internStr(t.strVal)}
	}
	return strExpr{}
}

func (p *parser) parseVarRef() varRef {
	sym := p.prog.internNum(p.next().strVal)
	var argStart, argCount int32
	if p.peek(0).text == "(" {
		p.next()
		argStart, argCount = p.parseNumArgs()
	}
	return varRef{sym: sym, argStart: argStart, argCount: argCount}
}

func (p *parser) parseCond() condExpr {
	if p.isStrExpr() {
		l := p.parseStrExpr()
		op := parseCmpOp(p.next().text)
		r := p.parseStrExpr()
		return condExpr{isStr: true, op: op, leftS: l, rightS: r}
	}
	l := p.parseNumExpr()
	op := parseCmpOp(p.next().text)
	r := p.parseNumExpr()
	return condExpr{isStr: false, op: op, leftN: l, rightN: r}
}

func (p *parser) parseIntTok() int {
	t := p.next()
	v, _ := strconv.Atoi(t.text)
	return v
}

func (p *parser) parseStatement() int {
	lineTok := p.next()
	lineNum := lineTok.intVal
	cmdTok := p.next()
	s := stmt{lineNumber: lineNum, kind: stNoop}

	if cmdTok.kind == tokKeyword {
		switch cmdTok.strVal {
		case "def":
			name := p.next().strVal
			sym := p.prog.internNum(name)
			pStart := int32(len(p.prog.paramSyms))
			var pCount int32
			if p.peek(0).text == "(" {
				p.next()
				for {
					p.prog.paramSyms = append(p.prog.paramSyms, p.prog.internNum(p.next().strVal))
					pCount++
					if p.peek(0).text != "," {
						break
					}
					p.next()
				}
				p.next() // ')'
			}
			if p.peek(0).text == "=" {
				p.next()
			}
			s.kind = stDef
			s.sym = sym
			s.rangeStart = pStart
			s.rangeCount = pCount
			s.expr = p.parseNumExpr()
		case "let":
			if p.peek(1).text == "$" {
				sym := p.prog.internStr(p.next().strVal)
				p.next() // '$'
				p.next() // '='
				s.kind = stLetStr
				s.sym = sym
				s.strE = p.parseStrExpr()
			} else {
				vr := p.parseVarRef()
				p.next() // '='
				s.kind = stLetNum
				s.varR = vr
				s.expr = p.parseNumExpr()
			}
		case "goto":
			s.kind = stGoto
			s.target = p.parseIntTok()
		case "gosub":
			s.kind = stGosub
			s.target = p.parseIntTok()
		case "go":
			sub := p.next().strVal
			if sub == "to" {
				s.kind = stGoto
			} else {
				s.kind = stGosub
			}
			s.target = p.parseIntTok()
		case "if":
			s.kind = stIf
			s.cond = p.parseCond()
			p.next() // 'then'
			s.target = p.parseIntTok()
		case "return":
			s.kind = stReturn
		case "stop":
			s.kind = stStop
		case "on":
			s.kind = stOn
			s.expr = p.parseNumExpr()
			if p.peek(0).strVal == "go" {
				p.next()
				p.next()
			} else {
				p.next()
			}
			tStart := int32(len(p.prog.targets))
			var tCount int32
			for {
				p.prog.targets = append(p.prog.targets, p.parseIntTok())
				tCount++
				if p.peek(0).text != "," {
					break
				}
				p.next()
			}
			s.rangeStart = tStart
			s.rangeCount = tCount
		case "for":
			sym := p.prog.internNum(p.next().strVal)
			p.next() // '='
			initE := p.parseNumExpr()
			p.next() // 'to'
			limE := p.parseNumExpr()
			var stepE int32
			if p.peek(0).strVal == "step" {
				p.next()
				stepE = p.parseNumExpr()
			} else {
				stepE = p.prog.addExpr(numExpr{kind: exConst, val: 1.0})
			}
			if p.peek(0).kind == tokNewLine {
				p.next()
			}
			slot := p.prog.forCount
			p.prog.forCount++
			forIdx := len(p.prog.stmts)
			p.prog.stmts = append(p.prog.stmts, stmt{
				lineNumber: lineNum,
				kind:       stFor,
				sym:        sym,
				expr:       initE,
				expr2:      limE,
				expr3:      stepE,
				forSlot:    slot,
			})
			lastIdx := p.parseStatements()
			p.prog.stmts[forIdx].target = p.prog.stmts[lastIdx].lineNumber
			p.prog.stmts[lastIdx].target = lineNum
			p.prog.stmts[lastIdx].forSlot = slot
			return forIdx
		case "next":
			s.kind = stNext
			s.sym = p.prog.internNum(p.next().strVal)
		case "print":
			s.kind = stPrint
			pStart := int32(len(p.prog.printItems))
			var pCount int32
			for {
				t := p.peek(0)
				if t.kind == tokNewLine || t.kind == tokEOF {
					break
				}
				if t.text == "," {
					p.next()
					p.prog.printItems = append(p.prog.printItems, printItem{kind: piComma})
					pCount++
				} else if t.text == ";" {
					p.next()
				} else if t.strVal == "tab" {
					p.next()
					p.next() // '('
					e := p.parseNumExpr()
					if p.peek(0).text == ")" {
						p.next()
					}
					p.prog.printItems = append(p.prog.printItems, printItem{kind: piTab, expr: e})
					pCount++
				} else if p.isStrExpr() {
					p.prog.printItems = append(p.prog.printItems, printItem{kind: piStr, strE: p.parseStrExpr()})
					pCount++
				} else {
					p.prog.printItems = append(p.prog.printItems, printItem{kind: piNum, expr: p.parseNumExpr()})
					pCount++
				}
			}
			s.rangeStart = pStart
			s.rangeCount = pCount
		case "read":
			s.kind = stRead
			rStart := int32(len(p.prog.readVars))
			var rCount int32
			for {
				p.prog.readVars = append(p.prog.readVars, p.parseVarRef())
				rCount++
				if p.peek(0).text != "," {
					break
				}
				p.next()
			}
			s.rangeStart = rStart
			s.rangeCount = rCount
		case "restore":
			s.kind = stRestore
		case "data":
			for {
				sign := 1.0
				if p.peek(0).text == "+" {
					p.next()
				} else if p.peek(0).text == "-" {
					sign = -1.0
					p.next()
				}
				p.prog.data = append(p.prog.data, sign*p.next().numVal)
				if p.peek(0).text != "," {
					break
				}
				p.next()
			}
			s.kind = stNoop
		case "dim":
			s.kind = stDim
			dStart := int32(len(p.prog.dimItems))
			var dCount int32
			for {
				sym := p.prog.internNum(p.next().strVal)
				p.next() // '('
				b0 := p.parseIntTok()
				di := dimItem{sym: sym, nBound: 1, b0: b0}
				if p.peek(0).text == "," {
					p.next()
					di.b1 = p.parseIntTok()
					di.nBound = 2
				}
				p.next() // ')'
				p.prog.dimItems = append(p.prog.dimItems, di)
				dCount++
				if p.peek(0).text != "," {
					break
				}
				p.next()
			}
			s.rangeStart = dStart
			s.rangeCount = dCount
		case "option":
			p.next() // 'base'
			p.prog.base = p.parseIntTok()
			s.kind = stNoop
		case "end":
			s.kind = stEnd
		}
	}

	idx := len(p.prog.stmts)
	p.prog.stmts = append(p.prog.stmts, s)
	if p.peek(0).kind == tokNewLine {
		p.next()
	}
	return idx
}

func (p *parser) parseStatements() int {
	for {
		idx := p.parseStatement()
		k := p.prog.stmts[idx].kind
		if k == stNext || k == stEnd || p.peek(0).kind == tokEOF {
			return idx
		}
	}
}

func sortStmts(stmts []stmt) {
	for i := 1; i < len(stmts); i++ {
		cur := stmts[i]
		j := i - 1
		for j >= 0 && stmts[j].lineNumber > cur.lineNumber {
			stmts[j+1] = stmts[j]
			j--
		}
		stmts[j+1] = cur
	}
}

func findCeilingStmt(stmts []stmt, target int) int {
	lo, hi := 0, len(stmts)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if stmts[mid].lineNumber < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(stmts) {
		return lo
	}
	return -1
}

// ---- Runtime Interpreter ----

type valKind uint8

const (
	valUnset valKind = iota
	valScalar
	valArray1
	valArray2
	valFunc
)

type value struct {
	kind       valKind
	num        float64
	dim1       int
	dim2       int
	arr        []float64
	paramStart int32
	paramCount int32
	expr       int32
}

type forState struct {
	active bool
	sym    int32
	limit  float64
	step   float64
}

type runner struct {
	toks      []token
	prog      program
	values    []value
	strings   []string
	forStates []forState
	subStack  []int
	lineBuf   []byte
	rng       uint32
	outLen    int
	outLines  int
	outHash   uint32
}

func newRunner() *runner {
	return &runner{
		toks: make([]token, 0, 256),
		prog: program{
			exprs:      make([]numExpr, 0, 128),
			exprArgs:   make([]int32, 0, 64),
			paramSyms:  make([]int32, 0, 16),
			targets:    make([]int, 0, 16),
			printItems: make([]printItem, 0, 16),
			readVars:   make([]varRef, 0, 16),
			dimItems:   make([]dimItem, 0, 8),
			stmts:      make([]stmt, 0, 64),
			data:       make([]float64, 0, 32),
			numSyms:    make(map[string]int32, 32),
			strSyms:    make(map[string]int32, 8),
		},
		subStack: make([]int, 0, 16),
		lineBuf:  make([]byte, 0, 128),
	}
}

func signFloat(x float64) float64 {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}

func (r *runner) emitLine(b []byte) {
	h := r.outHash
	for _, c := range b {
		h = (h*31 + uint32(c)) & 0x7fffffff
	}
	h = (h*31 + 10) & 0x7fffffff
	r.outHash = h
	r.outLen += len(b) + 1
	r.outLines++
}

func (r *runner) evalNum(id int32) float64 {
	e := &r.prog.exprs[id]
	// Fast path for scalar variable lookups (no args, not builtin).
	if e.kind == exApply && e.builtin == biNone && e.right == 0 {
		v := &r.values[e.sym]
		if v.kind == valScalar {
			return v.num
		}
	}
	switch e.kind {
	case exConst:
		return e.val
	case exNeg:
		return -r.evalNum(e.left)
	case exPow:
		return math.Pow(r.evalNum(e.left), r.evalNum(e.right))
	case exMul:
		return r.evalNum(e.left) * r.evalNum(e.right)
	case exDiv:
		return r.evalNum(e.left) / r.evalNum(e.right)
	case exAdd:
		return r.evalNum(e.left) + r.evalNum(e.right)
	case exSub:
		return r.evalNum(e.left) - r.evalNum(e.right)
	case exApply:
		if e.builtin != biNone {
			switch e.builtin {
			case biRnd:
				return nextRNG(&r.rng)
			case biAbs:
				return math.Abs(r.evalNum(r.prog.exprArgs[e.left]))
			case biAtn:
				return math.Atan(r.evalNum(r.prog.exprArgs[e.left]))
			case biCos:
				return math.Cos(r.evalNum(r.prog.exprArgs[e.left]))
			case biExp:
				return math.Exp(r.evalNum(r.prog.exprArgs[e.left]))
			case biInt:
				return math.Floor(r.evalNum(r.prog.exprArgs[e.left]))
			case biLog:
				return math.Log(r.evalNum(r.prog.exprArgs[e.left]))
			case biSgn:
				return signFloat(r.evalNum(r.prog.exprArgs[e.left]))
			case biSin:
				return math.Sin(r.evalNum(r.prog.exprArgs[e.left]))
			case biSqr:
				return math.Sqrt(r.evalNum(r.prog.exprArgs[e.left]))
			case biTan:
				return math.Tan(r.evalNum(r.prog.exprArgs[e.left]))
			}
		}
		var argBuf [4]float64
		args := argBuf[:0]
		for i := int32(0); i < e.right; i++ {
			args = append(args, r.evalNum(r.prog.exprArgs[e.left+i]))
		}
		v := &r.values[e.sym]
		switch v.kind {
		case valScalar:
			return v.num
		case valArray1:
			idx := int(math.Floor(args[0]))
			if idx >= 0 && idx < len(v.arr) {
				return v.arr[idx]
			}
			return 0
		case valArray2:
			idx := int(math.Floor(args[0]))*v.dim2 + int(math.Floor(args[1]))
			if idx >= 0 && idx < len(v.arr) {
				return v.arr[idx]
			}
			return 0
		case valFunc:
			type savedVar struct {
				sym int32
				val value
			}
			var savedBuf [4]savedVar
			saved := savedBuf[:0]
			pStart := v.paramStart
			pCount := v.paramCount
			bodyExpr := v.expr
			for i := int32(0); i < pCount; i++ {
				psym := r.prog.paramSyms[pStart+i]
				saved = append(saved, savedVar{sym: psym, val: r.values[psym]})
				r.values[psym] = value{kind: valScalar, num: args[i]}
			}
			res := r.evalNum(bodyExpr)
			for i := len(saved) - 1; i >= 0; i-- {
				r.values[saved[i].sym] = saved[i].val
			}
			return res
		}
		return 0
	}
	return 0
}

func (r *runner) evalStr(e strExpr) string {
	if !e.isVar {
		return e.val
	}
	return r.strings[e.sym]
}

func (r *runner) evalCond(c *condExpr) bool {
	if c.isStr {
		l := r.evalStr(c.leftS)
		rv := r.evalStr(c.rightS)
		if c.op == cmpEq {
			return l == rv
		}
		return l != rv
	}
	l := r.evalNum(c.leftN)
	rv := r.evalNum(c.rightN)
	switch c.op {
	case cmpEq:
		return l == rv
	case cmpNe:
		return l != rv
	case cmpLt:
		return l < rv
	case cmpGt:
		return l > rv
	case cmpLe:
		return l <= rv
	default:
		return l >= rv
	}
}

func (r *runner) assignVar(vr varRef, val float64) {
	if vr.argCount == 0 {
		r.values[vr.sym] = value{kind: valScalar, num: val}
		return
	}
	if vr.argCount == 1 {
		idx := int(math.Floor(r.evalNum(r.prog.exprArgs[vr.argStart])))
		entry := &r.values[vr.sym]
		if entry.kind != valArray1 {
			*entry = value{kind: valArray1, arr: make([]float64, 11)}
		}
		if idx >= 0 && idx < len(entry.arr) {
			entry.arr[idx] = val
		}
		return
	}
	i0 := int(math.Floor(r.evalNum(r.prog.exprArgs[vr.argStart])))
	i1 := int(math.Floor(r.evalNum(r.prog.exprArgs[vr.argStart+1])))
	entry := &r.values[vr.sym]
	if entry.kind != valArray2 {
		*entry = value{kind: valArray2, dim1: 11, dim2: 11, arr: make([]float64, 121)}
	}
	idx := i0*entry.dim2 + i1
	if idx >= 0 && idx < len(entry.arr) {
		entry.arr[idx] = val
	}
}

func appendFormattedNum(dst []byte, v float64) []byte {
	if v == 0 {
		return append(dst, '0')
	}
	iv := int64(v)
	if float64(iv) == v && math.Abs(v) < 1e15 {
		return strconv.AppendInt(dst, iv, 10)
	}
	return strconv.AppendFloat(dst, v, 'g', -1, 64)
}

func (r *runner) run(source string) (outLen, outLines int, outHash uint32) {
	r.toks = lex(source, r.toks)
	r.prog.reset()
	p := parser{toks: r.toks, prog: &r.prog}
	p.parseStatements()
	sortStmts(r.prog.stmts)

	nNum := int(r.prog.numCount)
	if cap(r.values) < nNum {
		r.values = make([]value, nNum)
	} else {
		r.values = r.values[:nNum]
		clear(r.values)
	}
	nStr := int(r.prog.strCount)
	if cap(r.strings) < nStr {
		r.strings = make([]string, nStr)
	} else {
		r.strings = r.strings[:nStr]
		clear(r.strings)
	}
	nFor := int(r.prog.forCount)
	if cap(r.forStates) < nFor {
		r.forStates = make([]forState, nFor)
	} else {
		r.forStates = r.forStates[:nFor]
		clear(r.forStates)
	}
	r.subStack = r.subStack[:0]
	dataIndex := 0
	nextLine := 0
	hasNext := true
	r.rng = initialRNGSeed
	r.outLen = 0
	r.outLines = 0
	r.outHash = 0

	stmts := r.prog.stmts
	for hasNext {
		idx := findCeilingStmt(stmts, nextLine)
		if idx < 0 {
			break
		}
		st := &stmts[idx]
		nextLine = st.lineNumber + 1
		switch st.kind {
		case stDef:
			r.values[st.sym] = value{
				kind:       valFunc,
				paramStart: st.rangeStart,
				paramCount: st.rangeCount,
				expr:       st.expr,
			}
		case stLetNum:
			r.assignVar(st.varR, r.evalNum(st.expr))
		case stLetStr:
			r.strings[st.sym] = r.evalStr(st.strE)
		case stGoto:
			nextLine = st.target
		case stGosub:
			r.subStack = append(r.subStack, nextLine)
			nextLine = st.target
		case stIf:
			if r.evalCond(&st.cond) {
				nextLine = st.target
			}
		case stReturn:
			if len(r.subStack) > 0 {
				nextLine = r.subStack[len(r.subStack)-1]
				r.subStack = r.subStack[:len(r.subStack)-1]
			} else {
				hasNext = false
			}
		case stStop, stEnd:
			hasNext = false
		case stOn:
			ti := int(math.Floor(r.evalNum(st.expr))) - 1
			if ti >= 0 && ti < int(st.rangeCount) {
				nextLine = r.prog.targets[int(st.rangeStart)+ti]
			} else {
				hasNext = false
			}
		case stFor:
			initial := r.evalNum(st.expr)
			limit := r.evalNum(st.expr2)
			step := r.evalNum(st.expr3)
			r.values[st.sym] = value{kind: valScalar, num: initial}
			r.forStates[st.forSlot] = forState{
				active: true,
				sym:    st.sym,
				limit:  limit,
				step:   step,
			}
			if (initial-limit)*signFloat(step) > 0 {
				nextLine = st.target + 1
			}
		case stNext:
			fs := &r.forStates[st.forSlot]
			if fs.active {
				cur := 0.0
				if r.values[fs.sym].kind == valScalar {
					cur = r.values[fs.sym].num
				}
				updated := cur + fs.step
				r.values[fs.sym] = value{kind: valScalar, num: updated}
				if (updated-fs.limit)*signFloat(fs.step) <= 0 {
					nextLine = st.target + 1
				}
			}
		case stPrint:
			buf := r.lineBuf[:0]
			items := r.prog.printItems[st.rangeStart : st.rangeStart+st.rangeCount]
			for i := range items {
				it := &items[i]
				switch it.kind {
				case piComma:
					for len(buf)%14 != 0 {
						buf = append(buf, ' ')
					}
				case piTab:
					col := int(math.Round(r.evalNum(it.expr)))
					if col < 1 {
						col = 1
					}
					for len(buf)%col != 0 {
						buf = append(buf, ' ')
					}
				case piStr:
					buf = append(buf, r.evalStr(it.strE)...)
				case piNum:
					buf = appendFormattedNum(buf, r.evalNum(it.expr))
				}
			}
			r.lineBuf = buf
			r.emitLine(buf)
		case stRead:
			rv := r.prog.readVars[st.rangeStart : st.rangeStart+st.rangeCount]
			for _, vr := range rv {
				v := 0.0
				if dataIndex < len(r.prog.data) {
					v = r.prog.data[dataIndex]
				}
				dataIndex++
				r.assignVar(vr, v)
			}
		case stRestore:
			dataIndex = 0
		case stDim:
			dims := r.prog.dimItems[st.rangeStart : st.rangeStart+st.rangeCount]
			for _, d := range dims {
				if d.nBound == 1 {
					r.values[d.sym] = value{kind: valArray1, arr: make([]float64, d.b0+1)}
				} else {
					d1 := d.b0 + 1
					d2 := d.b1 + 1
					r.values[d.sym] = value{kind: valArray2, dim1: d1, dim2: d2, arr: make([]float64, d1*d2)}
				}
			}
		case stNoop:
		}
	}
	return r.outLen, r.outLines, r.outHash
}

var programs = []string{
	"10 print \"hello, world!\"\n20 end",
	"10 let x = 0\n20 let x = x + 1\n30 print x\n40 if x < 10 then 20\n50 end",
	"10 print int(rnd * 100)\n20 end\n",
	"10 let value = int(rnd * 2000)\n20 print value\n30 if value <> 100 then 10\n40 end",
	strings.Join([]string{
		"10 dim a(2000)",
		"20 for i = 2 to 2000",
		"30 let a(i) = 1",
		"40 next i",
		"50 for i = 2 to sqr(2000)",
		"60 if a(i) = 0 then 100",
		"70 for j = i ^ 2 to 2000 step i",
		"80 let a(j) = 0",
		"90 next j",
		"100 next i",
		"110 for i = 2 to 2000",
		"120 if a(i) = 0 then 140",
		"130 print i",
		"140 next i",
		"150 end",
		"",
	}, "\n"),
	strings.Join([]string{
		"10 rem Matrix, DEF, DATA/READ, GOSUB/RETURN, string comparison",
		"20 def f(x, y) = x * x + 3 * y - 1",
		"30 dim m(10, 10)",
		"40 data 3, 5, 7, 11, 13, 17, 19, 23",
		"50 let acc = 0",
		"60 for i = 1 to 8",
		"70 read v",
		"80 let acc = acc + f(i, v)",
		"90 next i",
		"100 restore",
		"110 read firstv",
		"120 let tag$ = \"ok\"",
		"130 if tag$ <> \"ok\" then 250",
		"140 for r = 0 to 10",
		"150 for c = 0 to 10",
		"160 let m(r, c) = r * 11 + c",
		"170 next c",
		"180 next r",
		"190 let diag = 0",
		"200 for k = 0 to 10",
		"210 gosub 300",
		"220 next k",
		"230 print tag$; \":\"; acc; \":\"; firstv; \":\"; diag",
		"240 goto 320",
		"250 print \"FAIL\"",
		"260 goto 320",
		"300 let diag = diag + m(k, k) + abs(-k) * sgn(k - 5)",
		"310 return",
		"320 end",
	}, "\n"),
}

func main() {
	r := newRunner()
	totalLen := 0
	totalLines := 0
	var totalHash uint32

	for round := 0; round < 20; round++ {
		for _, prog := range programs {
			oLen, oLines, oHash := r.run(prog)
			totalLen += oLen
			totalLines += oLines
			totalHash = (totalHash*131 + oHash) & 0x7fffffff
		}
	}
	fmt.Printf("%d %d %d\n", totalLen, totalLines, totalHash)
}
