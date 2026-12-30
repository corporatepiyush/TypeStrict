package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ---- Register, Instruction, and Keyword Classifiers ----

func isGPR(s string) bool {
	switch s {
	case "t0", "t1", "t2", "t3", "t4", "t5", "cfr", "a0", "a1", "a2", "a3",
		"r0", "r1", "sp", "lr", "pc",
		"csr0", "csr1", "csr2", "csr3", "csr4", "csr5", "csr6", "csr7", "csr8", "csr9":
		return true
	}
	return false
}

func isFPR(s string) bool {
	switch s {
	case "ft0", "ft1", "ft2", "ft3", "ft4", "ft5", "fa0", "fa1", "fa2", "fa3",
		"csfr0", "csfr1", "csfr2", "csfr3", "csfr4", "csfr5", "csfr6", "csfr7", "fr":
		return true
	}
	return false
}

func isRegisterName(s string) bool {
	return isGPR(s) || isFPR(s)
}

func isInstructionName(s string) bool {
	switch s {
	case "emit", "addi", "andi", "lshifti", "lshiftp", "lshiftq", "muli", "negi", "negp", "negq",
		"noti", "ori", "rshifti", "urshifti", "rshiftp", "urshiftp", "rshiftq", "urshiftq",
		"subi", "xori", "loadi", "loadis", "loadb", "loadbs", "loadh", "loadhs", "storei", "storeb",
		"loadd", "moved", "stored", "addd", "divd", "subd", "muld", "sqrtd", "ci2d", "fii2d", "fd2ii",
		"fq2d", "fd2q", "bdeq", "bdneq", "bdgt", "bdgteq", "bdlt", "bdlteq", "bdequn", "bdnequn",
		"bdgtun", "bdgtequn", "bdltun", "bdltequn", "btd2i", "td2i", "bcd2i", "movdz", "pop", "push",
		"move", "sxi2q", "zxi2q", "nop", "bieq", "bineq", "bia", "biaeq", "bib", "bibeq", "bigt",
		"bigteq", "bilt", "bilteq", "bbeq", "bbneq", "bba", "bbaeq", "bbb", "bbbeq", "bbgt", "bbgteq",
		"bblt", "bblteq", "btis", "btiz", "btinz", "btbs", "btbz", "btbnz", "jmp", "baddio", "baddis",
		"baddiz", "baddinz", "bsubio", "bsubis", "bsubiz", "bsubinz", "bmulio", "bmulis", "bmuliz",
		"bmulinz", "borio", "boris", "boriz", "borinz", "break", "call", "ret", "cbeq", "cbneq",
		"cba", "cbaeq", "cbb", "cbbeq", "cbgt", "cbgteq", "cblt", "cblteq", "cieq", "cineq", "cia",
		"ciaeq", "cib", "cibeq", "cigt", "cigteq", "cilt", "cilteq", "tis", "tiz", "tinz", "tbs",
		"tbz", "tbnz", "tps", "tpz", "tpnz", "peek", "poke", "bpeq", "bpneq", "bpa", "bpaeq", "bpb",
		"bpbeq", "bpgt", "bpgteq", "bplt", "bplteq", "addp", "mulp", "andp", "orp", "subp", "xorp",
		"loadp", "cpeq", "cpneq", "cpa", "cpaeq", "cpb", "cpbeq", "cpgt", "cpgteq", "cplt", "cplteq",
		"storep", "btps", "btpz", "btpnz", "baddpo", "baddps", "baddpz", "baddpnz", "tqs", "tqz",
		"tqnz", "bqeq", "bqneq", "bqa", "bqaeq", "bqb", "bqbeq", "bqgt", "bqgteq", "bqlt", "bqlteq",
		"addq", "mulq", "andq", "orq", "subq", "xorq", "loadq", "cqeq", "cqneq", "cqa", "cqaeq",
		"cqb", "cqbeq", "cqgt", "cqgteq", "cqlt", "cqlteq", "storeq", "btqs", "btqz", "btqnz",
		"baddqo", "baddqs", "baddqz", "baddqnz", "bo", "bs", "bz", "bnz", "leai", "leap", "memfence",
		"cdqi", "idivi", "clrbp", "mvlbl", "pcrtoaddr", "nopFixCortexA53Err835769",
		"smulli", "addis", "subis", "oris", "addps",
		"la", "movz", "movn", "setcallreg", "slt", "sltu", "pichdr",
		"cloopCrash", "cloopCallJSFunction", "cloopCallNative", "cloopCallSlowPath",
		"cloopCallSlowPathVoid", "cloopDo":
		return true
	}
	return false
}

func isKeywordWord(s string) bool {
	switch s {
	case "true", "false", "if", "then", "else", "elsif", "end", "and", "or", "not",
		"global", "macro", "const", "constexpr", "sizeof", "error", "include":
		return true
	}
	return false
}

func isKeywordName(s string) bool {
	return isKeywordWord(s) || isRegisterName(s) || isInstructionName(s)
}

func isBranchOp(op string) bool       { return len(op) > 0 && op[0] == 'b' }
func hasFallThroughOp(op string) bool { return op != "ret" && op != "jmp" }

// ---- Tokenizer ----

type tokKind uint8

const (
	tokWord tokKind = iota
	tokLabel
	tokLocalLabel
	tokInt
	tokStr
	tokPunct
	tokNL
	tokAnn
	tokEOF
)

type token struct {
	kind     tokKind
	isGlobal bool
	text     string
	intVal   int64
	line     int
}

func (t token) str() string {
	if t.kind == tokInt && t.text == "" {
		return strconv.FormatInt(t.intVal, 10)
	}
	return t.text
}

func isDigit(c byte) bool    { return c >= '0' && c <= '9' }
func isOctDigit(c byte) bool { return c >= '0' && c <= '7' }
func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f')
}

func hexVal(c byte) int64 {
	if c <= '9' {
		return int64(c - '0')
	}
	if c <= 'F' {
		return int64(c - 'A' + 10)
	}
	return int64(c - 'a' + 10)
}

func isAlpha(c byte) bool     { return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') }
func isWordCont(c byte) bool  { return isAlpha(c) || isDigit(c) || c == '_' || c == '.' }
func isLabelCont(c byte) bool { return isAlpha(c) || isDigit(c) || c == '_' }

func lexAsm(source string, out []token) []token {
	out = out[:0]
	n := len(source)
	pos := 0
	line := 1
	wsFound := false
	hasPendingAnn := false
	pendingGlobal := false
	pendingText := ""

	for pos < n {
		c := source[pos]
		var c1 byte
		if pos+1 < n {
			c1 = source[pos+1]
		}
		if c == '#' {
			pos++
			for pos < n && source[pos] != '\n' {
				pos++
			}
			wsFound = false
		} else if c == '/' && c1 == '/' {
			start := pos
			pos += 2
			for pos < n && source[pos] != '\n' {
				pos++
			}
			hasPendingAnn = true
			pendingGlobal = !wsFound
			pendingText = source[start:pos]
			wsFound = false
		} else if c == '\n' {
			if hasPendingAnn {
				out = append(out, token{kind: tokAnn, isGlobal: pendingGlobal, text: pendingText, line: line})
				hasPendingAnn = false
			}
			out = append(out, token{kind: tokNL, text: "\n", line: line})
			line++
			pos++
			wsFound = false
		} else if c == ' ' || c == '\t' || c == '\r' {
			pos++
			for pos < n {
				sc := source[pos]
				if sc == ' ' || sc == '\t' || sc == '\r' {
					pos++
				} else {
					break
				}
			}
			wsFound = true
		} else if isAlpha(c) {
			start := pos
			pos++
			for pos < n && isWordCont(source[pos]) {
				pos++
			}
			out = append(out, token{kind: tokWord, text: source[start:pos], line: line})
			wsFound = false
		} else if c == '.' {
			start := pos
			pos++
			for pos < n && isLabelCont(source[pos]) {
				pos++
			}
			out = append(out, token{kind: tokLocalLabel, text: source[start:pos], line: line})
			wsFound = false
		} else if c == '_' {
			start := pos
			pos++
			for pos < n && isLabelCont(source[pos]) {
				pos++
			}
			out = append(out, token{kind: tokLabel, text: source[start:pos], line: line})
			wsFound = false
		} else if c == '0' && c1 == 'x' && pos+2 < n && isHexDigit(source[pos+2]) {
			pos += 2
			var acc int64
			for pos < n && isHexDigit(source[pos]) {
				acc = acc*16 + hexVal(source[pos])
				pos++
			}
			out = append(out, token{kind: tokInt, intVal: acc, line: line})
			wsFound = false
		} else if c == '0' && pos+1 < n && isOctDigit(c1) {
			pos++
			var acc int64
			for pos < n && isOctDigit(source[pos]) {
				acc = acc*8 + int64(source[pos]-'0')
				pos++
			}
			out = append(out, token{kind: tokInt, intVal: acc, line: line})
			wsFound = false
		} else if isDigit(c) {
			start := pos
			var acc int64
			for pos < n && isDigit(source[pos]) {
				acc = acc*10 + int64(source[pos]-'0')
				pos++
			}
			out = append(out, token{kind: tokInt, text: source[start:pos], intVal: acc, line: line})
			wsFound = false
		} else if c == ':' && c1 == ':' {
			out = append(out, token{kind: tokPunct, text: "::", line: line})
			pos += 2
			wsFound = false
		} else if c == '"' {
			start := pos
			pos++
			for pos < n && source[pos] != '\n' {
				if source[pos] == '"' {
					pos++
					break
				}
				pos++
			}
			out = append(out, token{kind: tokStr, text: source[start:pos], line: line})
			wsFound = false
		} else {
			out = append(out, token{kind: tokPunct, text: source[pos : pos+1], line: line})
			pos++
			wsFound = false
		}
	}
	out = append(out, token{kind: tokEOF, line: line})
	return out
}

// ---- Flat Arena AST ----

type predKind uint8

const (
	pTrue predKind = iota
	pFalse
	pSetting
	pAnd
	pOr
	pNot
)

type predNode struct {
	kind  predKind
	name  string
	left  int32
	right int32
}

type opKind uint8

const (
	opImm opKind = iota
	opStrLit
	opReg
	opFPReg
	opVarRef
	opStructOffset
	opSizeOf
	opConstExpr
	opLabelRef
	opLocalLabelRef
	opAddImm
	opSubImm
	opMulImm
	opAndImm
	opOrImm
	opXorImm
	opNegImm
	opBitnotImm
	opAddr
	opBaseIndex
	opAbsAddr
	opMacroLambda
)

type opNode struct {
	kind  opKind
	val   int64
	name  string
	field string
	a     int32 // left / child / base / address / paramStart
	b     int32 // right / offset / paramCount
	c     int32 // index / bodyStart
	d     int32 // bodyCount
	scale int64
}

type nodeKind uint8

const (
	ndConstDecl nodeKind = iota
	ndError
	ndSkip
	ndIfThenElse
	ndMacroDef
	ndMacroCall
	ndInstr
	ndLabelDef
	ndLocalLabelDef
	ndGlobalDecl
	ndSeq
)

type astNode struct {
	kind       nodeKind
	name       string // name or opcode
	annotation string
	hasAnn     bool
	a          int32 // pred / valueOp / opStart / paramStart / itemsStart
	b          int32 // thenStart / opCount / paramCount / itemsCount
	c          int32 // thenCount / bodyStart
	d          int32 // elseStart / bodyCount
	e          int32 // elseCount
}

type astArena struct {
	preds     []predNode
	ops       []opNode
	nodes     []astNode
	opLists   []int32
	nodeLists []int32
	strLists  []string
	itemStack []int32
	tokBufs   [][]token
}

func newArena() *astArena {
	return &astArena{
		preds:     make([]predNode, 0, 128),
		ops:       make([]opNode, 0, 2048),
		nodes:     make([]astNode, 0, 1024),
		opLists:   make([]int32, 0, 1024),
		nodeLists: make([]int32, 0, 1024),
		strLists:  make([]string, 0, 128),
		itemStack: make([]int32, 0, 256),
		tokBufs: [][]token{
			make([]token, 0, 3072),
			make([]token, 0, 1024),
		},
	}
}

func (a *astArena) reset() {
	a.preds = a.preds[:0]
	a.ops = a.ops[:0]
	a.nodes = a.nodes[:0]
	a.opLists = a.opLists[:0]
	a.nodeLists = a.nodeLists[:0]
	a.strLists = a.strLists[:0]
	a.itemStack = a.itemStack[:0]
}

func (a *astArena) appendSingleNode(id int32) (start, count int32) {
	start = int32(len(a.nodeLists))
	a.nodeLists = append(a.nodeLists, id)
	return start, 1
}

func (a *astArena) addPred(p predNode) int32 {
	id := int32(len(a.preds))
	a.preds = append(a.preds, p)
	return id
}

func (a *astArena) addOp(o opNode) int32 {
	id := int32(len(a.ops))
	a.ops = append(a.ops, o)
	return id
}

func (a *astArena) addNode(n astNode) int32 {
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, n)
	return id
}

func (a *astArena) appendNodes(items []int32) (start, count int32) {
	start = int32(len(a.nodeLists))
	a.nodeLists = append(a.nodeLists, items...)
	return start, int32(len(items))
}

func (a *astArena) appendOps(items []int32) (start, count int32) {
	start = int32(len(a.opLists))
	a.opLists = append(a.opLists, items...)
	return start, int32(len(items))
}

func (a *astArena) appendStrs(items []string) (start, count int32) {
	start = int32(len(a.strLists))
	a.strLists = append(a.strLists, items...)
	return start, int32(len(items))
}

// ---- Recursive-Descent Parser ----

func isIdentTok(t token) bool { return t.kind == tokWord && !isKeywordName(t.text) }
func isRegTok(t token) bool   { return t.kind == tokWord && isRegisterName(t.text) }
func isVarTok(t token) bool   { return isIdentTok(t) || isRegTok(t) }
func isInstrTok(t token) bool { return t.kind == tokWord && isInstructionName(t.text) }

type asmParser struct {
	toks  []token
	pos   int
	depth int
	arena *astArena
	files map[string]string
}

var asmEOFTok = token{kind: tokEOF}

func (p *asmParser) peek() token {
	if p.pos < len(p.toks) {
		return p.toks[p.pos]
	}
	return asmEOFTok
}

func (p *asmParser) skipNL() {
	for p.pos < len(p.toks) && p.toks[p.pos].kind == tokNL {
		p.pos++
	}
}

func (p *asmParser) parsePredAtom() int32 {
	t := p.peek()
	switch t.text {
	case "not":
		p.pos++
		return p.arena.addPred(predNode{kind: pNot, left: p.parsePredAtom()})
	case "(":
		p.pos++
		p.skipNL()
		r := p.parsePred()
		p.pos++ // ')'
		return r
	case "true":
		p.pos++
		return p.arena.addPred(predNode{kind: pTrue})
	case "false":
		p.pos++
		return p.arena.addPred(predNode{kind: pFalse})
	default:
		p.pos++
		return p.arena.addPred(predNode{kind: pSetting, name: t.str()})
	}
}

func (p *asmParser) parsePredAnd() int32 {
	r := p.parsePredAtom()
	for p.peek().text == "and" {
		p.pos++
		p.skipNL()
		r = p.arena.addPred(predNode{kind: pAnd, left: r, right: p.parsePredAtom()})
	}
	return r
}

func (p *asmParser) parsePred() int32 {
	r := p.parsePredAnd()
	for p.peek().text == "or" {
		p.pos++
		p.skipNL()
		r = p.arena.addPred(predNode{kind: pOr, left: r, right: p.parsePredAnd()})
	}
	return r
}

func (p *asmParser) parseVariable() int32 {
	t := p.peek()
	p.pos++
	name := t.str()
	if isFPR(name) {
		return p.arena.addOp(opNode{kind: opFPReg, name: name})
	}
	if isGPR(name) {
		return p.arena.addOp(opNode{kind: opReg, name: name})
	}
	return p.arena.addOp(opNode{kind: opVarRef, name: name})
}

func (p *asmParser) parseColonColon(buf []string) []string {
	p.skipNL()
	buf = append(buf[:0], p.peek().str())
	p.pos++
	for p.peek().text == "::" {
		p.pos++
		buf = append(buf, p.peek().str())
		p.pos++
	}
	return buf
}

func (p *asmParser) parseTextInParens() string {
	p.pos++ // '('
	depth := 0
	var sb strings.Builder
	for {
		t := p.peek()
		if t.kind == tokEOF || (t.text == ")" && depth == 0) {
			break
		}
		s := t.str()
		if s == "(" {
			depth++
		} else if s == ")" {
			depth--
		}
		sb.WriteString(s)
		p.pos++
	}
	p.pos++ // ')'
	return sb.String()
}

func (p *asmParser) parseAddress(offset int32) int32 {
	p.pos++ // '['
	if p.peek().text == "]" {
		p.pos++
		return p.arena.addOp(opNode{kind: opAbsAddr, a: offset})
	}
	a := p.parseVariable()
	if p.peek().text == "]" {
		p.pos++
		return p.arena.addOp(opNode{kind: opAddr, a: a, b: offset})
	}
	p.pos++ // ','
	b := p.parseVariable()
	if p.peek().text == "]" {
		p.pos++
		return p.arena.addOp(opNode{kind: opBaseIndex, a: a, b: offset, c: b, scale: 1})
	}
	p.pos++ // ','
	sc := int64(1)
	if p.peek().kind == tokInt {
		sc = p.peek().intVal
	}
	p.pos += 2 // scale + ']'
	return p.arena.addOp(opNode{kind: opBaseIndex, a: a, b: offset, c: b, scale: sc})
}

func (p *asmParser) parseExprAtom() int32 {
	p.skipNL()
	t := p.peek()
	switch t.text {
	case "-":
		p.pos++
		return p.arena.addOp(opNode{kind: opNegImm, a: p.parseExprAtom()})
	case "~":
		p.pos++
		return p.arena.addOp(opNode{kind: opBitnotImm, a: p.parseExprAtom()})
	case "(":
		p.pos++
		e := p.parseExpr()
		p.pos++ // ')'
		return e
	case "sizeof":
		p.pos++
		var ccBuf [4]string
		names := p.parseColonColon(ccBuf[:0])
		return p.arena.addOp(opNode{kind: opSizeOf, name: strings.Join(names, "::")})
	case "constexpr":
		p.pos++
		p.skipNL()
		var val string
		if p.peek().text == "(" {
			val = p.parseTextInParens()
		} else {
			var ccBuf [4]string
			names := p.parseColonColon(ccBuf[:0])
			val = strings.Join(names, "::")
		}
		return p.arena.addOp(opNode{kind: opConstExpr, name: val})
	}
	if t.kind == tokInt {
		p.pos++
		return p.arena.addOp(opNode{kind: opImm, val: t.intVal})
	}
	if t.kind == tokStr {
		p.pos++
		val := ""
		if len(t.text) >= 2 {
			val = t.text[1 : len(t.text)-1]
		}
		return p.arena.addOp(opNode{kind: opStrLit, name: val})
	}
	if isIdentTok(t) {
		var ccBuf [4]string
		names := p.parseColonColon(ccBuf[:0])
		if len(names) > 1 {
			return p.arena.addOp(opNode{
				kind:  opStructOffset,
				name:  strings.Join(names[:len(names)-1], "::"),
				field: names[len(names)-1],
			})
		}
		return p.arena.addOp(opNode{kind: opVarRef, name: names[0]})
	}
	if isRegTok(t) {
		return p.parseVariable()
	}
	if t.kind == tokLabel {
		p.pos++
		return p.arena.addOp(opNode{kind: opLabelRef, name: t.text})
	}
	if t.kind == tokLocalLabel {
		p.pos++
		return p.arena.addOp(opNode{kind: opLocalLabelRef, name: t.text})
	}
	p.pos++
	return p.arena.addOp(opNode{kind: opImm, val: 0})
}

func (p *asmParser) parseExprMul() int32 {
	p.skipNL()
	r := p.parseExprAtom()
	for p.peek().text == "*" {
		p.pos++
		r = p.arena.addOp(opNode{kind: opMulImm, a: r, b: p.parseExprAtom()})
	}
	return r
}

func (p *asmParser) parseExprAdd() int32 {
	p.skipNL()
	r := p.parseExprMul()
	for {
		s := p.peek().text
		if s == "+" {
			p.pos++
			r = p.arena.addOp(opNode{kind: opAddImm, a: r, b: p.parseExprMul()})
		} else if s == "-" {
			p.pos++
			r = p.arena.addOp(opNode{kind: opSubImm, a: r, b: p.parseExprMul()})
		} else {
			break
		}
	}
	return r
}

func (p *asmParser) parseExprAnd() int32 {
	p.skipNL()
	r := p.parseExprAdd()
	for p.peek().text == "&" {
		p.pos++
		r = p.arena.addOp(opNode{kind: opAndImm, a: r, b: p.parseExprAdd()})
	}
	return r
}

func (p *asmParser) parseExpr() int32 {
	p.skipNL()
	r := p.parseExprAnd()
	for {
		s := p.peek().text
		if s == "|" {
			p.pos++
			r = p.arena.addOp(opNode{kind: opOrImm, a: r, b: p.parseExprAnd()})
		} else if s == "^" {
			p.pos++
			r = p.arena.addOp(opNode{kind: opXorImm, a: r, b: p.parseExprAnd()})
		} else {
			break
		}
	}
	return r
}

func couldBeExpr(t token) bool {
	return t.text == "-" || t.text == "~" || t.text == "constexpr" || t.text == "sizeof" ||
		t.text == "(" || t.kind == tokInt || t.kind == tokStr || isVarTok(t)
}

func (p *asmParser) parseOperand() int32 {
	p.skipNL()
	t := p.peek()
	if couldBeExpr(t) {
		e := p.parseExpr()
		if p.peek().text == "[" {
			return p.parseAddress(e)
		}
		return e
	}
	if t.text == "[" {
		zero := p.arena.addOp(opNode{kind: opImm, val: 0})
		return p.parseAddress(zero)
	}
	if t.kind == tokLabel {
		p.pos++
		return p.arena.addOp(opNode{kind: opLabelRef, name: t.text})
	}
	if t.kind == tokLocalLabel {
		p.pos++
		return p.arena.addOp(opNode{kind: opLocalLabelRef, name: t.text})
	}
	p.pos++
	return p.arena.addOp(opNode{kind: opImm, val: 0})
}

func (p *asmParser) parseMacroVars() (start, count int32) {
	p.skipNL()
	p.pos++ // '('
	var local [8]string
	vars := local[:0]
	for {
		p.skipNL()
		t := p.peek()
		if t.text == ")" || t.kind == tokEOF {
			p.pos++
			break
		}
		vars = append(vars, t.str())
		p.pos++
		p.skipNL()
		if p.peek().text == ")" {
			p.pos++
			break
		}
		p.pos++ // ','
	}
	return p.arena.appendStrs(vars)
}

func isSeqStop(t token, stopMode int) bool {
	return t.kind == tokEOF ||
		(stopMode == 1 && (t.text == "else" || t.text == "end" || t.text == "elsif")) ||
		(stopMode == 2 && t.text == "end")
}

func (p *asmParser) parseSequence(stopMode int) (start, count int32) {
	base := len(p.arena.itemStack)

	for !isSeqStop(p.peek(), stopMode) {
		t := p.peek()
		switch t.kind {
		case tokNL:
			p.pos++
		case tokAnn:
			op := "localAnnotation"
			if t.isGlobal {
				op = "globalAnnotation"
			}
			p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{
				kind:       ndInstr,
				name:       op,
				annotation: t.text,
				hasAnn:     true,
			}))
			p.pos += 2
		case tokLabel:
			p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{kind: ndLabelDef, name: t.text}))
			p.pos += 2
		case tokLocalLabel:
			p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{kind: ndLocalLabelDef, name: t.text}))
			p.pos += 2
		default:
			switch t.text {
			case "const":
				p.pos++
				name := p.peek().str()
				p.pos += 2 // name + '='
				val := p.parseOperand()
				p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{kind: ndConstDecl, name: name, a: val}))
			case "error":
				p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{kind: ndError}))
				p.pos++
			case "if":
				p.pos++
				p.skipNL()
				pred := p.parsePred()
				if p.peek().text == "then" || p.peek().kind == tokNL {
					p.pos++
				}
				p.skipNL()
				thenStart, thenCount := p.parseSequence(1)
				skipNode := p.arena.addNode(astNode{kind: ndSkip})
				skipStart, skipCount := p.arena.appendSingleNode(skipNode)
				rootID := p.arena.addNode(astNode{
					kind: ndIfThenElse,
					a:    pred,
					b:    thenStart,
					c:    thenCount,
					d:    skipStart,
					e:    skipCount,
				})
				curID := rootID
				for p.peek().text == "elsif" {
					p.pos++
					p.skipNL()
					ePred := p.parsePred()
					if p.peek().text == "then" || p.peek().kind == tokNL {
						p.pos++
					}
					p.skipNL()
					eThenStart, eThenCount := p.parseSequence(1)
					eSkip := p.arena.addNode(astNode{kind: ndSkip})
					eSkipStart, eSkipCount := p.arena.appendSingleNode(eSkip)
					nextID := p.arena.addNode(astNode{
						kind: ndIfThenElse,
						a:    ePred,
						b:    eThenStart,
						c:    eThenCount,
						d:    eSkipStart,
						e:    eSkipCount,
					})
					nextListStart, nextListCount := p.arena.appendSingleNode(nextID)
					p.arena.nodes[curID].d = nextListStart
					p.arena.nodes[curID].e = nextListCount
					curID = nextID
				}
				if p.peek().text == "else" {
					p.pos++
					elseStart, elseCount := p.parseSequence(2)
					p.arena.nodes[curID].d = elseStart
					p.arena.nodes[curID].e = elseCount
					p.pos++ // 'end'
				} else {
					p.pos++ // 'end'
				}
				p.arena.itemStack = append(p.arena.itemStack, rootID)
			case "macro":
				p.pos++
				p.skipNL()
				name := p.peek().str()
				p.pos++
				pStart, pCount := p.parseMacroVars()
				bStart, bCount := p.parseSequence(2)
				p.pos++ // 'end'
				p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{
					kind: ndMacroDef,
					name: name,
					a:    pStart,
					b:    pCount,
					c:    bStart,
					d:    bCount,
				}))
			case "global":
				p.pos++
				p.skipNL()
				p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{kind: ndGlobalDecl, name: p.peek().str()}))
				p.pos++
			case "include":
				p.pos++
				modName := p.peek().str()
				p.pos++
				var incStart, incCount int32
				if src, ok := p.files[modName+".asm"]; ok {
					incStart, incCount = parseFileInto(src, p.files, p.arena, p.depth+1)
				}
				p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{
					kind: ndSeq,
					a:    incStart,
					b:    incCount,
				}))
			default:
				if isInstrTok(t) {
					opcode := t.text
					p.pos++
					nxt := p.peek()
					if isSeqStop(nxt, stopMode) {
						p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{kind: ndInstr, name: opcode}))
						break
					} else if nxt.kind == tokAnn {
						p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{
							kind:       ndInstr,
							name:       opcode,
							annotation: nxt.text,
							hasAnn:     true,
						}))
						p.pos += 2
					} else if nxt.kind == tokNL {
						p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{kind: ndInstr, name: opcode}))
						p.pos++
					} else {
						var opBuf [6]int32
						ops := opBuf[:0]
						hasAnn := false
						ann := ""
						for {
							ops = append(ops, p.parseOperand())
							nt := p.peek()
							if isSeqStop(nt, stopMode) {
								break
							}
							if nt.text == "," {
								p.pos++
								continue
							}
							if nt.kind == tokAnn {
								ann = nt.text
								hasAnn = true
								p.pos += 2
								break
							}
							if nt.kind == tokNL {
								p.pos++
								break
							}
							break
						}
						opStart, opCount := p.arena.appendOps(ops)
						p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{
							kind:       ndInstr,
							name:       opcode,
							annotation: ann,
							hasAnn:     hasAnn,
							a:          opStart,
							b:          opCount,
						}))
					}
				} else if isIdentTok(t) && p.pos+1 < len(p.toks) && p.toks[p.pos+1].text == "(" {
					name := t.text
					p.pos += 2 // name + '('
					var opBuf [6]int32
					ops := opBuf[:0]
					p.skipNL()
					if p.peek().text == ")" {
						p.pos++
					} else {
						for {
							p.skipNL()
							if p.peek().text == "macro" {
								p.pos++
								mpStart, mpCount := p.parseMacroVars()
								mbStart, mbCount := p.parseSequence(2)
								p.pos++ // 'end'
								ops = append(ops, p.arena.addOp(opNode{
									kind: opMacroLambda,
									a:    mpStart,
									b:    mpCount,
									c:    mbStart,
									d:    mbCount,
								}))
							} else {
								ops = append(ops, p.parseOperand())
							}
							p.skipNL()
							if p.peek().text == ")" {
								p.pos++
								break
							}
							p.pos++ // ','
						}
					}
					hasAnn := false
					ann := ""
					if p.peek().kind == tokAnn {
						ann = p.peek().text
						hasAnn = true
						p.pos += 2
					}
					opStart, opCount := p.arena.appendOps(ops)
					p.arena.itemStack = append(p.arena.itemStack, p.arena.addNode(astNode{
						kind:       ndMacroCall,
						name:       name,
						annotation: ann,
						hasAnn:     hasAnn,
						a:          opStart,
						b:          opCount,
					}))
				} else {
					p.pos++
				}
			}
		}
	}

	start, count = p.arena.appendNodes(p.arena.itemStack[base:])
	p.arena.itemStack = p.arena.itemStack[:base]
	return start, count
}

func parseFileInto(source string, files map[string]string, arena *astArena, depth int) (start, count int32) {
	for len(arena.tokBufs) <= depth {
		arena.tokBufs = append(arena.tokBufs, make([]token, 0, 1024))
	}
	toks := lexAsm(source, arena.tokBufs[depth])
	arena.tokBufs[depth] = toks
	p := asmParser{toks: toks, depth: depth, arena: arena, files: files}
	return p.parseSequence(0)
}

// ---- Canonical AST Dumper ----

func dumpPred(a *astArena, id int32, buf []byte) []byte {
	p := &a.preds[id]
	switch p.kind {
	case pTrue:
		return append(buf, "true"...)
	case pFalse:
		return append(buf, "false"...)
	case pSetting:
		return append(buf, p.name...)
	case pAnd:
		buf = append(buf, '(')
		buf = dumpPred(a, p.left, buf)
		buf = append(buf, " and "...)
		buf = dumpPred(a, p.right, buf)
		return append(buf, ')')
	case pOr:
		buf = append(buf, '(')
		buf = dumpPred(a, p.left, buf)
		buf = append(buf, " or "...)
		buf = dumpPred(a, p.right, buf)
		return append(buf, ')')
	case pNot:
		buf = append(buf, "(not"...)
		buf = dumpPred(a, p.left, buf)
		return append(buf, ')')
	}
	return buf
}

func dumpOp(a *astArena, id int32, buf []byte) []byte {
	o := &a.ops[id]
	switch o.kind {
	case opImm:
		return strconv.AppendInt(buf, o.val, 10)
	case opStrLit:
		buf = append(buf, '"')
		buf = append(buf, o.name...)
		return append(buf, '"')
	case opReg, opFPReg, opVarRef, opLabelRef, opLocalLabelRef:
		return append(buf, o.name...)
	case opStructOffset:
		buf = append(buf, o.name...)
		buf = append(buf, "::"...)
		return append(buf, o.field...)
	case opSizeOf:
		buf = append(buf, "sizeof "...)
		return append(buf, o.name...)
	case opConstExpr:
		buf = append(buf, "constexpr ("...)
		buf = append(buf, o.name...)
		return append(buf, ')')
	case opAddImm:
		buf = append(buf, '(')
		buf = dumpOp(a, o.a, buf)
		buf = append(buf, " + "...)
		buf = dumpOp(a, o.b, buf)
		return append(buf, ')')
	case opSubImm:
		buf = append(buf, '(')
		buf = dumpOp(a, o.a, buf)
		buf = append(buf, " - "...)
		buf = dumpOp(a, o.b, buf)
		return append(buf, ')')
	case opMulImm:
		buf = append(buf, '(')
		buf = dumpOp(a, o.a, buf)
		buf = append(buf, " * "...)
		buf = dumpOp(a, o.b, buf)
		return append(buf, ')')
	case opAndImm:
		buf = append(buf, '(')
		buf = dumpOp(a, o.a, buf)
		buf = append(buf, " & "...)
		buf = dumpOp(a, o.b, buf)
		return append(buf, ')')
	case opOrImm:
		buf = append(buf, '(')
		buf = dumpOp(a, o.a, buf)
		buf = append(buf, " | "...)
		buf = dumpOp(a, o.b, buf)
		return append(buf, ')')
	case opXorImm:
		buf = append(buf, '(')
		buf = dumpOp(a, o.a, buf)
		buf = append(buf, " ^ "...)
		buf = dumpOp(a, o.b, buf)
		return append(buf, ')')
	case opNegImm:
		buf = append(buf, "(-"...)
		buf = dumpOp(a, o.a, buf)
		return append(buf, ')')
	case opBitnotImm:
		buf = append(buf, "(~"...)
		buf = dumpOp(a, o.a, buf)
		return append(buf, ')')
	case opAddr:
		buf = dumpOp(a, o.b, buf)
		buf = append(buf, '[')
		buf = dumpOp(a, o.a, buf)
		return append(buf, ']')
	case opBaseIndex:
		buf = dumpOp(a, o.b, buf)
		buf = append(buf, '[')
		buf = dumpOp(a, o.a, buf)
		buf = append(buf, ", "...)
		buf = dumpOp(a, o.c, buf)
		buf = append(buf, ", "...)
		buf = strconv.AppendInt(buf, o.scale, 10)
		return append(buf, ']')
	case opAbsAddr:
		buf = dumpOp(a, o.a, buf)
		return append(buf, "[]"...)
	case opMacroLambda:
		buf = append(buf, "macro ("...)
		params := a.strLists[o.a : o.a+o.b]
		for i, ps := range params {
			if i > 0 {
				buf = append(buf, ", "...)
			}
			buf = append(buf, ps...)
		}
		buf = append(buf, ")\n"...)
		buf = dumpSeq(a, o.c, o.d, buf)
		return append(buf, "\nend"...)
	}
	return buf
}

func dumpNode(a *astArena, id int32, buf []byte) []byte {
	n := &a.nodes[id]
	switch n.kind {
	case ndConstDecl:
		buf = append(buf, "const "...)
		buf = append(buf, n.name...)
		buf = append(buf, " = "...)
		return dumpOp(a, n.a, buf)
	case ndError:
		return append(buf, "    error"...)
	case ndSkip:
		return append(buf, "    skip"...)
	case ndIfThenElse:
		buf = append(buf, "if "...)
		buf = dumpPred(a, n.a, buf)
		buf = append(buf, '\n')
		buf = dumpSeq(a, n.b, n.c, buf)
		buf = append(buf, "\nelse\n"...)
		buf = dumpSeq(a, n.d, n.e, buf)
		return append(buf, "\nend"...)
	case ndMacroDef:
		buf = append(buf, "macro "...)
		buf = append(buf, n.name...)
		buf = append(buf, '(')
		params := a.strLists[n.a : n.a+n.b]
		for i, ps := range params {
			if i > 0 {
				buf = append(buf, ", "...)
			}
			buf = append(buf, ps...)
		}
		buf = append(buf, ")\n"...)
		buf = dumpSeq(a, n.c, n.d, buf)
		return append(buf, "\nend"...)
	case ndMacroCall:
		buf = append(buf, "    "...)
		buf = append(buf, n.name...)
		buf = append(buf, '(')
		ops := a.opLists[n.a : n.a+n.b]
		for i, oid := range ops {
			if i > 0 {
				buf = append(buf, ", "...)
			}
			buf = dumpOp(a, oid, buf)
		}
		return append(buf, ')')
	case ndInstr:
		buf = append(buf, "    "...)
		buf = append(buf, n.name...)
		buf = append(buf, ' ')
		ops := a.opLists[n.a : n.a+n.b]
		for i, oid := range ops {
			if i > 0 {
				buf = append(buf, ", "...)
			}
			buf = dumpOp(a, oid, buf)
		}
		return buf
	case ndLabelDef, ndLocalLabelDef:
		buf = append(buf, n.name...)
		return append(buf, ':')
	case ndGlobalDecl:
		buf = append(buf, "global "...)
		return append(buf, n.name...)
	case ndSeq:
		return dumpSeq(a, n.a, n.b, buf)
	}
	return buf
}

func dumpSeq(a *astArena, start, count int32, buf []byte) []byte {
	items := a.nodeLists[start : start+count]
	for i, nid := range items {
		if i > 0 {
			buf = append(buf, '\n')
		}
		buf = dumpNode(a, nid, buf)
	}
	return buf
}

// ---- AST Lowering & Platform Resolution Pass ----

func hashStr(s string, h uint32) uint32 {
	for i := 0; i < len(s); i++ {
		h = (h*31 + uint32(s[i])) & 0x7fffffff
	}
	return h
}

func hashBytes(b []byte, h uint32) (lines int, hash uint32) {
	lines = 1
	for _, c := range b {
		if c == '\n' {
			lines++
		}
		h = (h*31 + uint32(c)) & 0x7fffffff
	}
	return lines, h
}

type macroEntry struct {
	paramStart int32
	paramCount int32
	bodyStart  int32
	bodyCount  int32
}

type constUndo struct {
	key     string
	prev    int32
	hadPrev bool
}

type macroUndo struct {
	key     string
	prev    macroEntry
	hadPrev bool
}

type lowerEnv struct {
	arena      *astArena
	settings   map[string]bool
	consts     map[string]int32
	macros     map[string]macroEntry
	constUndos []constUndo
	macroUndos []macroUndo
}

type lowerStats struct {
	instrCount  int
	branchCount int
	termCount   int
	addrCount   int
	structCount int
	labelCount  int
	constFolded int
	hash        uint32
}

func (e *lowerEnv) reset(settings map[string]bool) {
	e.settings = settings
	clear(e.consts)
	clear(e.macros)
	e.constUndos = e.constUndos[:0]
	e.macroUndos = e.macroUndos[:0]
}

func (e *lowerEnv) setConst(k string, v int32, recordUndo bool) {
	if recordUndo {
		prev, ok := e.consts[k]
		e.constUndos = append(e.constUndos, constUndo{key: k, prev: prev, hadPrev: ok})
	}
	e.consts[k] = v
}

func (e *lowerEnv) setMacro(k string, v macroEntry, recordUndo bool) {
	if recordUndo {
		prev, ok := e.macros[k]
		e.macroUndos = append(e.macroUndos, macroUndo{key: k, prev: prev, hadPrev: ok})
	}
	e.macros[k] = v
}

func (e *lowerEnv) unwind(cMark, mMark int) {
	for i := len(e.constUndos) - 1; i >= cMark; i-- {
		u := e.constUndos[i]
		if u.hadPrev {
			e.consts[u.key] = u.prev
		} else {
			delete(e.consts, u.key)
		}
	}
	e.constUndos = e.constUndos[:cMark]
	for i := len(e.macroUndos) - 1; i >= mMark; i-- {
		u := e.macroUndos[i]
		if u.hadPrev {
			e.macros[u.key] = u.prev
		} else {
			delete(e.macros, u.key)
		}
	}
	e.macroUndos = e.macroUndos[:mMark]
}

func evalPred(a *astArena, settings map[string]bool, id int32) bool {
	p := &a.preds[id]
	switch p.kind {
	case pTrue:
		return true
	case pFalse:
		return false
	case pSetting:
		return settings[p.name]
	case pAnd:
		return evalPred(a, settings, p.left) && evalPred(a, settings, p.right)
	case pOr:
		return evalPred(a, settings, p.left) || evalPred(a, settings, p.right)
	case pNot:
		return !evalPred(a, settings, p.left)
	}
	return false
}

func (e *lowerEnv) resolveOp(id int32, depth int) int32 {
	if depth > 8 {
		return id
	}
	o := &e.arena.ops[id]
	switch o.kind {
	case opVarRef:
		if bound, ok := e.consts[o.name]; ok {
			return e.resolveOp(bound, depth+1)
		}
		return id
	case opAddImm, opSubImm, opMulImm, opAndImm, opOrImm, opXorImm:
		kind, oa, ob := o.kind, o.a, o.b
		l := e.resolveOp(oa, depth)
		r := e.resolveOp(ob, depth)
		lo := &e.arena.ops[l]
		ro := &e.arena.ops[r]
		if lo.kind == opImm && ro.kind == opImm {
			var v int64
			switch kind {
			case opAddImm:
				v = lo.val + ro.val
			case opSubImm:
				v = lo.val - ro.val
			case opMulImm:
				v = lo.val * ro.val
			case opAndImm:
				v = lo.val & ro.val
			case opOrImm:
				v = lo.val | ro.val
			case opXorImm:
				v = lo.val ^ ro.val
			}
			return e.arena.addOp(opNode{kind: opImm, val: v})
		}
		if l == oa && r == ob {
			return id
		}
		return e.arena.addOp(opNode{kind: kind, a: l, b: r})
	case opNegImm:
		oa := o.a
		c := e.resolveOp(oa, depth)
		co := &e.arena.ops[c]
		if co.kind == opImm {
			return e.arena.addOp(opNode{kind: opImm, val: -co.val})
		}
		if c == oa {
			return id
		}
		return e.arena.addOp(opNode{kind: opNegImm, a: c})
	case opBitnotImm:
		oa := o.a
		c := e.resolveOp(oa, depth)
		co := &e.arena.ops[c]
		if co.kind == opImm {
			return e.arena.addOp(opNode{kind: opImm, val: ^co.val})
		}
		if c == oa {
			return id
		}
		return e.arena.addOp(opNode{kind: opBitnotImm, a: c})
	case opAddr:
		oa, ob := o.a, o.b
		b := e.resolveOp(oa, depth)
		off := e.resolveOp(ob, depth)
		if b == oa && off == ob {
			return id
		}
		return e.arena.addOp(opNode{kind: opAddr, a: b, b: off})
	case opBaseIndex:
		oa, ob, oc, scale := o.a, o.b, o.c, o.scale
		b := e.resolveOp(oa, depth)
		off := e.resolveOp(ob, depth)
		idx := e.resolveOp(oc, depth)
		if b == oa && off == ob && idx == oc {
			return id
		}
		return e.arena.addOp(opNode{kind: opBaseIndex, a: b, b: off, c: idx, scale: scale})
	case opAbsAddr:
		oa := o.a
		addr := e.resolveOp(oa, depth)
		if addr == oa {
			return id
		}
		return e.arena.addOp(opNode{kind: opAbsAddr, a: addr})
	default:
		return id
	}
}

func tallyOp(a *astArena, st *lowerStats, id int32) {
	o := &a.ops[id]
	switch o.kind {
	case opImm:
		st.constFolded++
		st.hash = (st.hash*31 + uint32(o.val&0xffff)) & 0x7fffffff
	case opStructOffset:
		st.structCount++
		st.hash = hashStr(o.field, hashStr(o.name, st.hash))
	case opAddr:
		tallyOp(a, st, o.a)
		tallyOp(a, st, o.b)
		st.addrCount++
	case opBaseIndex:
		tallyOp(a, st, o.a)
		tallyOp(a, st, o.c)
		tallyOp(a, st, o.b)
		st.addrCount++
		st.hash = (st.hash*31 + uint32(o.scale)) & 0x7fffffff
	case opAbsAddr:
		tallyOp(a, st, o.a)
		st.addrCount++
	case opAddImm, opSubImm, opMulImm, opAndImm, opOrImm, opXorImm:
		tallyOp(a, st, o.a)
		tallyOp(a, st, o.b)
	case opNegImm, opBitnotImm:
		tallyOp(a, st, o.a)
	case opReg, opFPReg, opLabelRef, opLocalLabelRef:
		st.hash = hashStr(o.name, st.hash)
	}
}

func (e *lowerEnv) lowerNodes(start, count int32, st *lowerStats, depth int) {
	a := e.arena
	recordUndo := depth > 0
	for i := int32(0); i < count; i++ {
		nid := a.nodeLists[start+i]
		n := &a.nodes[nid]
		switch n.kind {
		case ndConstDecl:
			resolved := e.resolveOp(n.a, 0)
			e.setConst(n.name, resolved, recordUndo)
			tallyOp(a, st, resolved)
		case ndIfThenElse:
			if evalPred(a, e.settings, n.a) {
				e.lowerNodes(n.b, n.c, st, depth)
			} else {
				e.lowerNodes(n.d, n.e, st, depth)
			}
		case ndMacroDef:
			e.setMacro(n.name, macroEntry{
				paramStart: n.a,
				paramCount: n.b,
				bodyStart:  n.c,
				bodyCount:  n.d,
			}, recordUndo)
		case ndMacroCall:
			if depth >= 6 {
				continue
			}
			def, ok := e.macros[n.name]
			var argBuf [8]int32
			resolvedArgs := argBuf[:0]
			for j := int32(0); j < n.b; j++ {
				resolvedArgs = append(resolvedArgs, e.resolveOp(a.opLists[n.a+j], 0))
			}
			if !ok {
				for _, oid := range resolvedArgs {
					tallyOp(a, st, oid)
				}
				st.instrCount++
				st.hash = hashStr(n.name, st.hash)
			} else {
				cMark := len(e.constUndos)
				mMark := len(e.macroUndos)
				lim := int(def.paramCount)
				if len(resolvedArgs) < lim {
					lim = len(resolvedArgs)
				}
				for j := 0; j < lim; j++ {
					pName := a.strLists[def.paramStart+int32(j)]
					argID := resolvedArgs[j]
					arg := &a.ops[argID]
					if arg.kind == opMacroLambda {
						e.setMacro(pName, macroEntry{
							paramStart: arg.a,
							paramCount: arg.b,
							bodyStart:  arg.c,
							bodyCount:  arg.d,
						}, true)
					} else {
						e.setConst(pName, argID, true)
					}
				}
				e.lowerNodes(def.bodyStart, def.bodyCount, st, depth+1)
				e.unwind(cMark, mMark)
			}
		case ndInstr:
			for j := int32(0); j < n.b; j++ {
				tallyOp(a, st, e.resolveOp(a.opLists[n.a+j], 0))
			}
			st.instrCount++
			if isBranchOp(n.name) {
				st.branchCount++
			}
			if !hasFallThroughOp(n.name) {
				st.termCount++
			}
			st.hash = hashStr(n.name, st.hash)
		case ndLabelDef, ndLocalLabelDef, ndGlobalDecl:
			st.labelCount++
			st.hash = hashStr(n.name, st.hash)
		case ndSeq:
			e.lowerNodes(n.a, n.b, st, depth)
		}
	}
}

// ---- Corpora ----

var initBytecodesAsm = strings.Join([]string{
	"# Autogenerated from JavaScriptCore/bytecode/BytecodeList.json",
	"setEntryAddress(0, _llint_op_enter)",
	"setEntryAddress(1, _llint_op_get_scope)",
	"setEntryAddress(2, _llint_op_create_direct_arguments)",
	"setEntryAddress(3, _llint_op_create_scoped_arguments)",
	"setEntryAddress(4, _llint_op_create_cloned_arguments)",
	"setEntryAddress(5, _llint_op_create_this)",
	"setEntryAddress(6, _llint_op_get_argument)",
	"setEntryAddress(7, _llint_op_argument_count)",
	"setEntryAddress(8, _llint_op_to_this)",
	"setEntryAddress(9, _llint_op_check_tdz)",
	"setEntryAddress(10, _llint_op_new_object)",
	"setEntryAddress(11, _llint_op_new_array)",
	"setEntryAddress(12, _llint_op_new_array_with_size)",
	"setEntryAddress(13, _llint_op_new_array_with_spread)",
	"setEntryAddress(14, _llint_op_spread)",
	"setEntryAddress(15, _llint_op_new_array_buffer)",
	"setEntryAddress(16, _llint_op_new_regexp)",
	"setEntryAddress(17, _llint_op_mov)",
	"setEntryAddress(18, _llint_op_not)",
	"setEntryAddress(19, _llint_op_eq)",
	"setEntryAddress(20, _llint_op_eq_null)",
	"setEntryAddress(21, _llint_op_neq)",
	"setEntryAddress(22, _llint_op_neq_null)",
	"setEntryAddress(23, _llint_op_stricteq)",
	"setEntryAddress(24, _llint_op_nstricteq)",
	"setEntryAddress(25, _llint_op_less)",
	"setEntryAddress(26, _llint_op_lesseq)",
	"setEntryAddress(27, _llint_op_greater)",
	"setEntryAddress(28, _llint_op_greatereq)",
	"setEntryAddress(29, _llint_op_inc)",
	"setEntryAddress(30, _llint_op_dec)",
	"setEntryAddress(31, _llint_op_to_number)",
	"setEntryAddress(32, _llint_op_to_string)",
	"setEntryAddress(33, _llint_op_negate)",
	"setEntryAddress(34, _llint_op_add)",
	"setEntryAddress(35, _llint_op_mul)",
	"setEntryAddress(36, _llint_op_div)",
	"setEntryAddress(37, _llint_op_mod)",
	"setEntryAddress(38, _llint_op_sub)",
	"setEntryAddress(39, _llint_op_pow)",
	"setEntryAddress(40, _llint_op_lshift)",
	"setEntryAddress(41, _llint_op_rshift)",
	"setEntryAddress(42, _llint_op_urshift)",
	"setEntryAddress(43, _llint_op_unsigned)",
	"setEntryAddress(44, _llint_op_bitand)",
	"setEntryAddress(45, _llint_op_bitxor)",
	"setEntryAddress(46, _llint_op_bitor)",
	"setEntryAddress(47, _llint_op_typeof)",
	"setEntryAddress(48, _llint_op_get_by_id)",
	"setEntryAddress(49, _llint_op_put_by_id)",
	"setEntryAddress(50, _llint_op_get_by_val)",
	"setEntryAddress(51, _llint_op_put_by_val)",
	"setEntryAddress(52, _llint_op_jmp)",
	"setEntryAddress(53, _llint_op_jtrue)",
	"setEntryAddress(54, _llint_op_jfalse)",
	"setEntryAddress(55, _llint_op_loop_hint)",
	"setEntryAddress(56, _llint_op_call)",
	"setEntryAddress(57, _llint_op_tail_call)",
	"setEntryAddress(58, _llint_op_ret)",
	"setEntryAddress(59, _llint_op_construct)",
	"setEntryAddress(60, _llint_op_debug)",
	"setEntryAddress(61, _llint_op_end)",
	"setEntryAddress(62, _llint_program_prologue)",
	"setEntryAddress(63, _llint_function_for_call_prologue)",
	"",
}, "\n")

var lowLevelInterpreterAsm = strings.Join([]string{
	"# Extracted from WebKit JavaScriptCore/llint/LowLevelInterpreter.asm",
	"if ARMv7k",
	"end",
	"if ARMv7s",
	"end",
	"",
	"const PtrSize = 8",
	"if JSVALUE64",
	"    const CallFrameHeaderSlots = 5",
	"else",
	"    const CallFrameHeaderSlots = 4",
	"    const CallFrameAlignSlots = 1",
	"end",
	"const SlotSize = 8",
	"const JSEnvironmentRecord_variables = (sizeof JSEnvironmentRecord + SlotSize - 1) & ~(SlotSize - 1)",
	"const DirectArguments_storage = (sizeof DirectArguments + SlotSize - 1) & ~(SlotSize - 1)",
	"const StackAlignment = 16",
	"const StackAlignmentSlots = 2",
	"const StackAlignmentMask = StackAlignment - 1",
	"const CallerFrameAndPCSize = 2 * PtrSize",
	"const CallerFrame = 0",
	"const ReturnPC = CallerFrame + PtrSize",
	"const CodeBlock = ReturnPC + PtrSize",
	"const Callee = CodeBlock + SlotSize",
	"const ArgumentCount = Callee + SlotSize",
	"const ThisArgumentOffset = ArgumentCount + SlotSize",
	"const FirstArgumentOffset = ThisArgumentOffset + SlotSize",
	"const CallFrameHeaderSize = ThisArgumentOffset",
	"",
	"if JSVALUE64",
	"    const TagBitTypeOther = 0x2",
	"    const TagBitBool      = 0x4",
	"    const TagBitUndefined = 0x8",
	"    const ValueEmpty      = 0x0",
	"    const ValueFalse      = TagBitTypeOther | TagBitBool",
	"    const ValueTrue       = TagBitTypeOther | TagBitBool | 1",
	"    const ValueUndefined  = TagBitTypeOther | TagBitUndefined",
	"    const ValueNull       = TagBitTypeOther",
	"    const TagTypeNumber   = 0xffff000000000000",
	"    const TagMask         = TagTypeNumber | TagBitTypeOther",
	"else",
	"    const Int32Tag = -1",
	"    const BooleanTag = -2",
	"    const NullTag = -3",
	"    const UndefinedTag = -4",
	"    const CellTag = -5",
	"end",
	"",
	"const PutByIdPrimaryTypeMask = constexpr PutByIdPrimaryTypeMask",
	"const ResolveTypeMask = constexpr GetPutInfo::typeBits",
	"const MarkedBlockSize = constexpr (sizeof(void*) * 4096)",
	"const MarkedBlockMask = ~(MarkedBlockSize - 1)",
	"const BlackThreshold = 010",
	"const ArithProfileInt = 0x100000",
	"const ArithProfileNumber = 0x200000",
	"",
	"if X86_64 or ARM64 or C_LOOP",
	"    const maxFrameExtentForSlowPathCall = 0",
	"elsif ARM or ARMv7_TRADITIONAL or ARMv7",
	"    const maxFrameExtentForSlowPathCall = 24",
	"elsif X86 or X86_WIN",
	"    const maxFrameExtentForSlowPathCall = 40",
	"elsif MIPS",
	"    const maxFrameExtentForSlowPathCall = 40",
	"elsif X86_64_WIN",
	"    const maxFrameExtentForSlowPathCall = 64",
	"end",
	"",
	"if X86_64 or X86_64_WIN or ARM64",
	"    const CalleeSaveSpaceAsVirtualRegisters = 3",
	"else",
	"    const CalleeSaveSpaceAsVirtualRegisters = 0",
	"end",
	"const CalleeSaveSpaceStackAligned = (CalleeSaveSpaceAsVirtualRegisters * SlotSize + StackAlignment - 1) & ~StackAlignmentMask",
	"",
	"if JSVALUE64",
	"    const PC = t4",
	"    if ARM64",
	"        const PB = csr7",
	"        const tagTypeNumber = csr8",
	"        const tagMask = csr9",
	"    elsif X86_64",
	"        const PB = csr2",
	"        const tagTypeNumber = csr3",
	"        const tagMask = csr4",
	"    elsif C_LOOP",
	"        const PB = csr0",
	"        const tagTypeNumber = csr1",
	"        const tagMask = csr2",
	"    end",
	"    macro loadisFromInstruction(offset, dest)",
	"        loadis offset * 8[PB, PC, 8], dest",
	"    end",
	"    macro loadpFromInstruction(offset, dest)",
	"        loadp offset * 8[PB, PC, 8], dest",
	"    end",
	"    macro storeisToInstruction(value, offset)",
	"        storei value, offset * 8[PB, PC, 8]",
	"    end",
	"else",
	"    const PC = t4",
	"    macro loadisFromInstruction(offset, dest)",
	"        loadis offset * 4[PC], dest",
	"    end",
	"end",
	"",
	"if BIG_ENDIAN",
	"    const TagOffset = 0",
	"    const PayloadOffset = 4",
	"else",
	"    const TagOffset = 4",
	"    const PayloadOffset = 0",
	"end",
	"",
	"macro crash()",
	"    if C_LOOP",
	"        cloopCrash",
	"    else",
	"        call _llint_crash",
	"    end",
	"end",
	"",
	"macro assert(assertion)",
	"    if ASSERT_ENABLED",
	"        assertion(.ok)",
	"        crash()",
	"    .ok:",
	"    end",
	"end",
	"",
	"macro preserveCallerPCAndCFR()",
	"    if C_LOOP or ARM or ARMv7 or MIPS",
	"        push lr",
	"        push cfr",
	"    elsif X86 or X86_WIN or X86_64 or X86_64_WIN",
	"        push cfr",
	"    elsif ARM64",
	"        push cfr, lr",
	"    else",
	"        error",
	"    end",
	"    move sp, cfr",
	"end",
	"",
	"macro restoreCallerPCAndCFR()",
	"    move cfr, sp",
	"    if C_LOOP or ARM or ARMv7 or MIPS",
	"        pop cfr",
	"        pop lr",
	"    elsif X86 or X86_WIN or X86_64 or X86_64_WIN",
	"        pop cfr",
	"    elsif ARM64",
	"        pop lr, cfr",
	"    end",
	"end",
	"",
	"macro preserveCalleeSavesUsedByLLInt()",
	"    subp CalleeSaveSpaceStackAligned, sp",
	"    if ARM64",
	"        emit \"stp x27, x28, [x29, #-16]\"",
	"        emit \"stp xzr, x26, [x29, #-32]\"",
	"    elsif X86_64",
	"        storep csr4, -8[cfr]",
	"        storep csr3, -16[cfr]",
	"        storep csr2, -24[cfr]",
	"    end",
	"end",
	"",
	"macro restoreCalleeSavesUsedByLLInt()",
	"    if ARM64",
	"        emit \"ldp xzr, x26, [x29, #-32]\"",
	"        emit \"ldp x27, x28, [x29, #-16]\"",
	"    elsif X86_64",
	"        loadp -24[cfr], csr2",
	"        loadp -16[cfr], csr3",
	"        loadp -8[cfr], csr4",
	"    end",
	"end",
	"",
	"macro getFrameRegisterSizeForCodeBlock(codeBlock, size)",
	"    loadi CodeBlock::m_numCalleeLocals[codeBlock], size",
	"    lshiftp 3, size",
	"    addp maxFrameExtentForSlowPathCall, size",
	"end",
	"",
	"macro restoreStackPointerAfterCall()",
	"    loadp CodeBlock[cfr], t2",
	"    getFrameRegisterSizeForCodeBlock(t2, t2)",
	"    if ARMv7",
	"        subp cfr, t2, t2",
	"        move t2, sp",
	"    else",
	"        subp cfr, t2, sp",
	"    end",
	"end",
	"",
	"macro checkStackPointerAlignment(tempReg, location)",
	"    if not (ARM64 or C_LOOP)",
	"        andp sp, StackAlignmentMask, tempReg",
	"        btpz tempReg, .stackPointerOkay",
	"        move location, tempReg",
	"        break",
	"    .stackPointerOkay:",
	"    end",
	"end",
	"",
	"macro arrayProfile(cellAndIndexingType, profile, scratch)",
	"    const cell = cellAndIndexingType",
	"    const indexingType = cellAndIndexingType",
	"    loadi JSCell::m_structureID[cell], scratch",
	"    storei scratch, ArrayProfile::m_lastSeenStructureID[profile]",
	"    loadb JSCell::m_indexingTypeAndMisc[cell], indexingType",
	"end",
	"",
	"macro checkSwitchToJIT(increment, action)",
	"    loadp CodeBlock[cfr], t0",
	"    baddis increment, CodeBlock::m_llintExecuteCounter + BaselineExecutionCounter::m_counter[t0], .continue",
	"    action()",
	".continue:",
	"end",
	"",
	"macro callOpcodeSlowPath(slowPath)",
	"    call slowPath",
	"    restoreStackPointerAfterCall()",
	"end",
	"",
	"macro dispatch(advance)",
	"    addp advance, PC",
	"    jmp [PB, PC, 8]",
	"end",
	"",
	"macro prepareForTailCall(callee, temp1, temp2, temp3)",
	"    restoreCalleeSavesUsedByLLInt()",
	"    loadi PayloadOffset + ArgumentCount[cfr], temp2",
	"    loadp CodeBlock[cfr], temp1",
	"    loadp CodeBlock::m_numParameters[temp1], temp1",
	"    bilteq temp1, temp2, .noArityFixup",
	"    move temp1, temp2",
	".noArityFixup:",
	"    muli SlotSize, temp2",
	"    addi StackAlignment - 1 + CallFrameHeaderSize, temp2",
	"    andi ~StackAlignmentMask, temp2",
	"    move cfr, temp1",
	"    addp temp2, temp1",
	"    subp temp2, temp1",
	"    loadp [cfr], cfr",
	".copyLoop:",
	"    subi PtrSize, temp2",
	"    loadp [sp, temp2, 1], temp3",
	"    storep temp3, [temp1, temp2, 1]",
	"    btinz temp2, .copyLoop",
	"    move temp1, sp",
	"    jmp callee",
	"end",
	"",
	"// Global entry points",
	"global _llint_program_prologue",
	"global _llint_function_for_call_prologue",
	"",
	"_llint_program_prologue:",
	"    preserveCallerPCAndCFR()",
	"    preserveCalleeSavesUsedByLLInt()",
	"    checkStackPointerAlignment(t2, 0xbad0001)",
	"    loadp CodeBlock[cfr], t1 // load current code block",
	"    loadp CodeBlock::m_instructions[t1], PB",
	"    move 0, PC",
	"    loadp 0x1000[], t3",
	"    dispatch(0)",
	"",
	"_llint_op_add:",
	"    loadisFromInstruction(2, t0)",
	"    loadisFromInstruction(3, t1)",
	"    loadq [cfr, t0, 8], t0",
	"    loadq [cfr, t1, 8], t1",
	"    baddio t1, t0, .slowAdd",
	"    loadisFromInstruction(1, t2)",
	"    storeq t0, [cfr, t2, 8]",
	"    dispatch(5)",
	".slowAdd:",
	"    callOpcodeSlowPath(_slow_path_add)",
	"    dispatch(5)",
	"",
	"_llint_op_get_by_val:",
	"    loadisFromInstruction(2, t0)",
	"    loadisFromInstruction(3, t1)",
	"    arrayProfile(t0, t3, t2)",
	"    loadp JSObject::m_butterfly[t0], t2",
	"    loadq [t2, t1, 8], t0",
	"    loadisFromInstruction(1, t3)",
	"    storeq t0, [cfr, t3, 8]",
	"    dispatch(6)",
	"",
	"_llint_op_tail_call:",
	"    loadpFromInstruction(1, t0)",
	"    prepareForTailCall(t0, t1, t2, t3)",
	"",
	"_llint_op_loop_hint:",
	"    checkSwitchToJIT(",
	"        10,",
	"        macro ()",
	"            callOpcodeSlowPath(_llint_replace)",
	"        end)",
	"    assert(macro (ok) bilt t0, 1024, ok end)",
	"    dispatch(1)",
	"",
	"_llint_op_debug:",
	"    loadp CodeBlock[cfr], t0",
	"    loadi CodeBlock::m_debuggerRequests[t0], t0",
	"    btiz t0, .opDebugDone",
	"    callOpcodeSlowPath(_llint_slow_path_debug)",
	".opDebugDone:",
	"    dispatch(constexpr op_debug_length)",
	"",
	"_llint_op_ret:",
	"    restoreCalleeSavesUsedByLLInt()",
	"    restoreCallerPCAndCFR()",
	"    ret",
	"",
	"include InitBytecodes",
	"",
}, "\n")

func main() {
	asmFiles := map[string]string{
		"LowLevelInterpreter.asm": lowLevelInterpreterAsm,
		"InitBytecodes.asm":       initBytecodesAsm,
	}
	x64Settings := map[string]bool{
		"JSVALUE64":      true,
		"X86_64":         true,
		"ASSERT_ENABLED": true,
	}
	arm64Settings := map[string]bool{
		"JSVALUE64":      true,
		"ARM64":          true,
		"ASSERT_ENABLED": true,
	}

	arena := newArena()
	dumpBuf := make([]byte, 0, 16384)
	env := lowerEnv{
		arena:      arena,
		consts:     make(map[string]int32, 64),
		macros:     make(map[string]macroEntry, 32),
		constUndos: make([]constUndo, 0, 32),
		macroUndos: make([]macroUndo, 0, 16),
	}

	dumpLines := 0
	var dumpHash uint32
	instrTotal := 0
	branchTotal := 0
	addrTotal := 0
	structTotal := 0
	foldTotal := 0
	var lowerHash uint32

	for i := 0; i < 120; i++ {
		arena.reset()
		rootStart, rootCount := parseFileInto(lowLevelInterpreterAsm, asmFiles, arena, 0)

		dumpBuf = dumpSeq(arena, rootStart, rootCount, dumpBuf[:0])
		dLines, dh := hashBytes(dumpBuf, 0)
		dumpLines += dLines
		dumpHash = (dumpHash*131 + dh) & 0x7fffffff

		parsedOps := len(arena.ops)

		var sX64 lowerStats
		env.reset(x64Settings)
		env.lowerNodes(rootStart, rootCount, &sX64, 0)

		arena.ops = arena.ops[:parsedOps]

		var sArm64 lowerStats
		env.reset(arm64Settings)
		env.lowerNodes(rootStart, rootCount, &sArm64, 0)

		instrTotal += sX64.instrCount + sArm64.instrCount
		branchTotal += sX64.branchCount + sArm64.branchCount
		addrTotal += sX64.addrCount + sArm64.addrCount
		structTotal += sX64.structCount + sArm64.structCount
		foldTotal += sX64.constFolded + sArm64.constFolded
		lowerHash = ((lowerHash*131+sX64.hash)*31 + sArm64.hash) & 0x7fffffff
	}

	fmt.Printf("%d %d %d %d %d %d %d %d\n",
		dumpLines, dumpHash, instrTotal, branchTotal, addrTotal, structTotal, foldTotal, lowerHash)
}
