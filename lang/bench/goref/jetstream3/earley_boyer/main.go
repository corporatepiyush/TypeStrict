package main

import "fmt"

// ============================================================
// Part 1: Boyer Term-Rewriting Tautology Checker (nboyer)
// ============================================================

type termKind uint8

const (
	termVar termKind = iota
	termNum
	termApp
)

type termNode struct {
	kind     termKind
	sym      int32
	num      int64
	argStart int32
	argLen   int32
}

type lemma struct {
	lhs int32
	rhs int32
}

type binding struct {
	sym  int32
	term int32
}

type boyerEngine struct {
	symMap  map[string]int32
	nextSym int32

	symEqual int32
	symT     int32
	symF     int32
	symIf    int32
	symOr    int32

	nodes []termNode
	args  []int32

	trueTerm  int32
	falseTerm int32

	db           [][]lemma
	rewriteCount int
}

func newBoyerEngine() *boyerEngine {
	e := &boyerEngine{
		symMap: make(map[string]int32, 128),
		nodes:  make([]termNode, 0, 16384),
		args:   make([]int32, 0, 32768),
	}
	e.symEqual = e.intern("equal")
	e.symT = e.intern("t")
	e.symF = e.intern("f")
	e.symIf = e.intern("if")
	e.symOr = e.intern("or")
	e.trueTerm = e.newApp(e.symT, nil)
	e.falseTerm = e.newApp(e.symF, nil)
	return e
}

func (e *boyerEngine) intern(name string) int32 {
	if id, ok := e.symMap[name]; ok {
		return id
	}
	id := e.nextSym
	e.nextSym++
	e.symMap[name] = id
	return id
}

func (e *boyerEngine) newVar(sym int32) int32 {
	id := int32(len(e.nodes))
	e.nodes = append(e.nodes, termNode{kind: termVar, sym: sym})
	return id
}

func (e *boyerEngine) newNum(val int64) int32 {
	id := int32(len(e.nodes))
	e.nodes = append(e.nodes, termNode{kind: termNum, num: val})
	return id
}

func (e *boyerEngine) newApp(fn int32, args []int32) int32 {
	start := int32(len(e.args))
	if len(args) > 0 {
		e.args = append(e.args, args...)
	}
	id := int32(len(e.nodes))
	e.nodes = append(e.nodes, termNode{
		kind:     termApp,
		sym:      fn,
		argStart: start,
		argLen:   int32(len(args)),
	})
	return id
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\r' || c == '\t'
}

func tokenize(src string) []string {
	toks := make([]string, 0, len(src)/4)
	i := 0
	n := len(src)
	for i < n {
		c := src[i]
		if isSpace(c) {
			i++
		} else if c == '(' {
			toks = append(toks, "(")
			i++
		} else if c == ')' {
			toks = append(toks, ")")
			i++
		} else {
			j := i
			for j < n {
				ch := src[j]
				if isSpace(ch) || ch == '(' || ch == ')' {
					break
				}
				j++
			}
			toks = append(toks, src[i:j])
			i = j
		}
	}
	return toks
}

func parseIntToken(tok string) (int64, bool) {
	if len(tok) == 0 {
		return 0, false
	}
	i := 0
	neg := false
	if tok[0] == '-' {
		if len(tok) == 1 {
			return 0, false
		}
		neg = true
		i = 1
	}
	var val int64
	for ; i < len(tok); i++ {
		c := tok[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		val = val*10 + int64(c-'0')
	}
	if neg {
		return -val, true
	}
	return val, true
}

func (e *boyerEngine) parseTermAt(toks []string, i int) (int32, int) {
	tok := toks[i]
	if tok == "(" {
		fn := e.intern(toks[i+1])
		pos := i + 2
		var argBuf [8]int32
		args := argBuf[:0]
		for pos < len(toks) && toks[pos] != ")" {
			var arg int32
			arg, pos = e.parseTermAt(toks, pos)
			args = append(args, arg)
		}
		return e.newApp(fn, args), pos + 1
	}
	if val, ok := parseIntToken(tok); ok {
		return e.newNum(val), i + 1
	}
	return e.newVar(e.intern(tok)), i + 1
}

func (e *boyerEngine) parseSexpr(src string) int32 {
	toks := tokenize(src)
	t, _ := e.parseTermAt(toks, 0)
	return t
}

func (e *boyerEngine) buildLemmaDb(src string) {
	toks := tokenize(src)
	forms := make([]int32, 0, 128)
	i := 0
	for i < len(toks) {
		var t int32
		t, i = e.parseTermAt(toks, i)
		forms = append(forms, t)
	}
	e.db = make([][]lemma, e.nextSym)
	for _, t := range forms {
		nd := e.nodes[t]
		if nd.kind == termApp && nd.sym == e.symEqual && nd.argLen == 2 {
			lhs := e.args[nd.argStart]
			rhs := e.args[nd.argStart+1]
			lhsNd := e.nodes[lhs]
			if lhsNd.kind == termApp {
				fn := lhsNd.sym
				e.db[fn] = append(e.db[fn], lemma{lhs: lhs, rhs: rhs})
			}
		}
	}
	// Prepend order (LIFO) matches original addLemma semantics
	for fn := range e.db {
		s := e.db[fn]
		for l, r := 0, len(s)-1; l < r; l, r = l+1, r-1 {
			s[l], s[r] = s[r], s[l]
		}
	}
}

func (e *boyerEngine) termEqual(x, y int32) bool {
	if x == y {
		return true
	}
	nx := e.nodes[x]
	ny := e.nodes[y]
	if nx.kind != ny.kind {
		return false
	}
	switch nx.kind {
	case termVar:
		return nx.sym == ny.sym
	case termNum:
		return nx.num == ny.num
	default:
		if nx.sym != ny.sym || nx.argLen != ny.argLen {
			return false
		}
		for i := int32(0); i < nx.argLen; i++ {
			if !e.termEqual(e.args[nx.argStart+i], e.args[ny.argStart+i]) {
				return false
			}
		}
		return true
	}
}

func lookupSubst(subst []binding, sym int32) (int32, bool) {
	for i := range subst {
		if subst[i].sym == sym {
			return subst[i].term, true
		}
	}
	return 0, false
}

func (e *boyerEngine) applySubst(subst []binding, t int32) int32 {
	nd := e.nodes[t]
	switch nd.kind {
	case termVar:
		if found, ok := lookupSubst(subst, nd.sym); ok {
			return found
		}
		return t
	case termNum:
		return t
	default:
		if nd.argLen == 0 {
			return t
		}
		var argBuf [8]int32
		newArgs := argBuf[:0]
		if int(nd.argLen) > len(argBuf) {
			newArgs = make([]int32, 0, nd.argLen)
		}
		argStart := nd.argStart
		argLen := nd.argLen
		fn := nd.sym
		for i := int32(0); i < argLen; i++ {
			newArgs = append(newArgs, e.applySubst(subst, e.args[argStart+i]))
		}
		return e.newApp(fn, newArgs)
	}
}

func (e *boyerEngine) unify(term, pat int32, subst []binding) ([]binding, bool) {
	np := e.nodes[pat]
	switch np.kind {
	case termVar:
		if bound, ok := lookupSubst(subst, np.sym); ok {
			if e.termEqual(term, bound) {
				return subst, true
			}
			return nil, false
		}
		return append(subst, binding{sym: np.sym, term: term}), true
	case termNum:
		nt := e.nodes[term]
		if nt.kind == termNum && nt.num == np.num {
			return subst, true
		}
		return nil, false
	default:
		nt := e.nodes[term]
		if nt.kind != termApp || nt.sym != np.sym || nt.argLen != np.argLen {
			return nil, false
		}
		cur := subst
		for i := int32(0); i < nt.argLen; i++ {
			var ok bool
			cur, ok = e.unify(e.args[nt.argStart+i], e.args[np.argStart+i], cur)
			if !ok {
				return nil, false
			}
		}
		return cur, true
	}
}

func (e *boyerEngine) rewrite(t int32) int32 {
	e.rewriteCount++
	nd := e.nodes[t]
	if nd.kind != termApp {
		return t
	}
	fn := nd.sym
	argStart := nd.argStart
	argLen := nd.argLen

	var argBuf [8]int32
	newArgs := argBuf[:0]
	if int(argLen) > len(argBuf) {
		newArgs = make([]int32, 0, argLen)
	}
	for i := int32(0); i < argLen; i++ {
		newArgs = append(newArgs, e.rewrite(e.args[argStart+i]))
	}

	if int(fn) < len(e.db) {
		lemmas := e.db[fn]
		if len(lemmas) > 0 {
			var substBuf [16]binding
			for i := range lemmas {
				lhsNd := e.nodes[lemmas[i].lhs]
				if lhsNd.argLen != argLen {
					continue
				}
				subst := substBuf[:0]
				matched := true
				for j := int32(0); j < argLen; j++ {
					var ok bool
					subst, ok = e.unify(newArgs[j], e.args[lhsNd.argStart+j], subst)
					if !ok {
						matched = false
						break
					}
				}
				if matched {
					return e.rewrite(e.applySubst(subst, lemmas[i].rhs))
				}
			}
		}
	}
	return e.newApp(fn, newArgs)
}

func (e *boyerEngine) termMember(x int32, lst []int32) bool {
	for _, y := range lst {
		if e.termEqual(x, y) {
			return true
		}
	}
	return false
}

func (e *boyerEngine) isTrue(x int32, trueLst []int32) bool {
	return e.termEqual(x, e.trueTerm) || e.termMember(x, trueLst)
}

func (e *boyerEngine) isFalse(x int32, falseLst []int32) bool {
	return e.termEqual(x, e.falseTerm) || e.termMember(x, falseLst)
}

func (e *boyerEngine) tautologyp(x int32, trueLst, falseLst *[]int32) bool {
	if e.isTrue(x, *trueLst) {
		return true
	}
	if e.isFalse(x, *falseLst) {
		return false
	}
	nd := e.nodes[x]
	if nd.kind == termApp && nd.sym == e.symIf && nd.argLen == 3 {
		test := e.args[nd.argStart]
		thenBr := e.args[nd.argStart+1]
		elseBr := e.args[nd.argStart+2]
		if e.isTrue(test, *trueLst) {
			return e.tautologyp(thenBr, trueLst, falseLst)
		}
		if e.isFalse(test, *falseLst) {
			return e.tautologyp(elseBr, trueLst, falseLst)
		}
		*trueLst = append(*trueLst, test)
		okThen := e.tautologyp(thenBr, trueLst, falseLst)
		*trueLst = (*trueLst)[:len(*trueLst)-1]
		if !okThen {
			return false
		}
		*falseLst = append(*falseLst, test)
		okElse := e.tautologyp(elseBr, trueLst, falseLst)
		*falseLst = (*falseLst)[:len(*falseLst)-1]
		return okElse
	}
	return false
}

const boyerLemmasSrc = "(equal (compile form) (reverse (codegen (optimize form) (nil)))) " +
	"(equal (eqp x y) (equal (fix x) (fix y))) " +
	"(equal (greaterp x y) (lessp y x)) " +
	"(equal (lesseqp x y) (not (lessp y x))) " +
	"(equal (greatereqp x y) (not (lessp x y))) " +
	"(equal (boolean x) (or (equal x (t)) (equal x (f)))) " +
	"(equal (iff x y) (and (implies x y) (implies y x))) " +
	"(equal (even1 x) (if (zerop x) (t) (odd (sub1 x)))) " +
	"(equal (countps- l pred) (countps-loop l pred (zero))) " +
	"(equal (fact- i) (fact-loop i 1)) " +
	"(equal (reverse- x) (reverse-loop x (nil))) " +
	"(equal (divides x y) (zerop (remainder y x))) " +
	"(equal (assume-true var alist) (cons (cons var (t)) alist)) " +
	"(equal (assume-false var alist) (cons (cons var (f)) alist)) " +
	"(equal (tautology-checker x) (tautologyp (normalize x) (nil))) " +
	"(equal (falsify x) (falsify1 (normalize x) (nil))) " +
	"(equal (prime x) (and (not (zerop x)) (not (equal x (add1 (zero)))) (prime1 x (sub1 x)))) " +
	"(equal (and p q) (if p (if q (t) (f)) (f))) " +
	"(equal (or p q) (if p (t) (if q (t) (f)))) " +
	"(equal (not p) (if p (f) (t))) " +
	"(equal (implies p q) (if p (if q (t) (f)) (t))) " +
	"(equal (fix x) (if (numberp x) x (zero))) " +
	"(equal (if (if a b c) d e) (if a (if b d e) (if c d e))) " +
	"(equal (zerop x) (or (equal x (zero)) (not (numberp x)))) " +
	"(equal (plus (plus x y) z) (plus x (plus y z))) " +
	"(equal (equal (plus a b) (zero)) (and (zerop a) (zerop b))) " +
	"(equal (difference x x) (zero)) " +
	"(equal (equal (plus a b) (plus a c)) (equal (fix b) (fix c))) " +
	"(equal (equal (zero) (difference x y)) (not (lessp y x))) " +
	"(equal (equal x (difference x y)) (and (numberp x) (or (equal x (zero)) (zerop y)))) " +
	"(equal (meaning (plus-tree (append x y)) a) (plus (meaning (plus-tree x) a) (meaning (plus-tree y) a))) " +
	"(equal (meaning (plus-tree (plus-fringe x)) a) (fix (meaning x a))) " +
	"(equal (append (append x y) z) (append x (append y z))) " +
	"(equal (reverse (append a b)) (append (reverse b) (reverse a))) " +
	"(equal (times x (plus y z)) (plus (times x y) (times x z))) " +
	"(equal (times (times x y) z) (times x (times y z))) " +
	"(equal (equal (times x y) (zero)) (or (zerop x) (zerop y))) " +
	"(equal (exec (append x y) pds envrn) (exec y (exec x pds envrn) envrn)) " +
	"(equal (mc-flatten x y) (append (flatten x) y)) " +
	"(equal (member x (append a b)) (or (member x a) (member x b))) " +
	"(equal (member x (reverse y)) (member x y)) " +
	"(equal (length (reverse x)) (length x)) " +
	"(equal (member a (intersect b c)) (and (member a b) (member a c))) " +
	"(equal (nth (zero) i) (zero)) " +
	"(equal (exp i (plus j k)) (times (exp i j) (exp i k))) " +
	"(equal (exp i (times j k)) (exp (exp i j) k)) " +
	"(equal (reverse-loop x y) (append (reverse x) y)) " +
	"(equal (reverse-loop x (nil)) (reverse x)) " +
	"(equal (count-list z (sort-lp x y)) (plus (count-list z x) (count-list z y))) " +
	"(equal (equal (append a b) (append a c)) (equal b c)) " +
	"(equal (plus (remainder x y) (times y (quotient x y))) (fix x)) " +
	"(equal (power-eval (big-plus1 l i base) base) (plus (power-eval l base) i)) " +
	"(equal (power-eval (big-plus x y i base) base) (plus i (plus (power-eval x base) (power-eval y base)))) " +
	"(equal (remainder y 1) (zero)) " +
	"(equal (lessp (remainder x y) y) (not (zerop y))) " +
	"(equal (remainder x x) (zero)) " +
	"(equal (lessp (quotient i j) i) (and (not (zerop i)) (or (zerop j) (not (equal j 1))))) " +
	"(equal (lessp (remainder x y) x) (and (not (zerop y)) (not (zerop x)) (not (lessp x y)))) " +
	"(equal (power-eval (power-rep i base) base) (fix i)) " +
	"(equal (power-eval (big-plus (power-rep i base) (power-rep j base) (zero) base) base) (plus i j)) " +
	"(equal (gcd x y) (gcd y x)) " +
	"(equal (nth (append a b) i) (append (nth a i) (nth b (difference i (length a))))) " +
	"(equal (difference (plus x y) x) (fix y)) " +
	"(equal (difference (plus y x) x) (fix y)) " +
	"(equal (difference (plus x y) (plus x z)) (difference y z)) " +
	"(equal (times x (difference c w)) (difference (times c x) (times w x))) " +
	"(equal (remainder (times x z) z) (zero)) " +
	"(equal (difference (plus b (plus a c)) a) (plus b c)) " +
	"(equal (difference (add1 (plus y z)) z) (add1 y)) " +
	"(equal (lessp (plus x y) (plus x z)) (lessp y z)) " +
	"(equal (lessp (times x z) (times y z)) (and (not (zerop z)) (lessp x y))) " +
	"(equal (lessp y (plus x y)) (not (zerop x))) " +
	"(equal (gcd (times x z) (times y z)) (times z (gcd x y))) " +
	"(equal (value (normalize x) a) (value x a)) " +
	"(equal (equal (flatten x) (cons y (nil))) (and (nlistp x) (equal x y))) " +
	"(equal (listp (gopher x)) (listp x)) " +
	"(equal (samefringe x y) (equal (flatten x) (flatten y))) " +
	"(equal (equal (greatest-factor x y) (zero)) (and (or (zerop y) (equal y 1)) (equal x (zero)))) " +
	"(equal (equal (greatest-factor x y) 1) (equal x 1)) " +
	"(equal (numberp (greatest-factor x y)) (not (and (or (zerop y) (equal y 1)) (not (numberp x))))) " +
	"(equal (times-list (append x y)) (times (times-list x) (times-list y))) " +
	"(equal (prime-list (append x y)) (and (prime-list x) (prime-list y))) " +
	"(equal (equal z (times w z)) (and (numberp z) (or (equal z (zero)) (equal w 1)))) " +
	"(equal (greatereqp x y) (not (lessp x y))) " +
	"(equal (equal x (times x y)) (or (equal x (zero)) (and (numberp x) (equal y 1)))) " +
	"(equal (remainder (times y x) y) (zero)) " +
	"(equal (equal (times a b) 1) (and (not (equal a (zero))) (not (equal b (zero))) (numberp a) (numberp b) (equal (sub1 a) (zero)) (equal (sub1 b) (zero)))) " +
	"(equal (lessp (length (delete x l)) (length l)) (member x l)) " +
	"(equal (sort2 (delete x l)) (delete x (sort2 l))) " +
	"(equal (dsort x) (sort2 x)) " +
	"(equal (length (cons x1 (cons x2 (cons x3 (cons x4 (cons x5 (cons x6 x7))))))) (plus 6 (length x7))) " +
	"(equal (difference (add1 (add1 x)) 2) (fix x)) " +
	"(equal (quotient (plus x (plus x y)) 2) (plus x (quotient y 2))) " +
	"(equal (sigma (zero) i) (quotient (times i (add1 i)) 2)) " +
	"(equal (plus x (add1 y)) (if (numberp y) (add1 (plus x y)) (add1 x))) " +
	"(equal (equal (difference x y) (difference z y)) (if (lessp x y) (not (lessp y z)) (if (lessp z y) (not (lessp y x)) (equal (fix x) (fix z))))) " +
	"(equal (meaning (plus-tree (delete x y)) a) (if (member x y) (difference (meaning (plus-tree y) a) (meaning x a)) (meaning (plus-tree y) a))) " +
	"(equal (times x (add1 y)) (if (numberp y) (plus x (times x y)) (fix x))) " +
	"(equal (nth (nil) i) (if (zerop i) (nil) (zero))) " +
	"(equal (last (append a b)) (if (listp b) (last b) (if (listp a) (cons (car (last a)) b) b))) " +
	"(equal (equal (lessp x y) z) (if (lessp x y) (equal (t) z) (equal (f) z))) " +
	"(equal (assignment x (append a b)) (if (assignedp x a) (assignment x a) (assignment x b))) " +
	"(equal (car (gopher x)) (if (listp x) (car (flatten x)) (zero))) " +
	"(equal (flatten (cdr (gopher x))) (if (listp x) (cdr (flatten x)) (cons (zero) (nil)))) " +
	"(equal (quotient (times y x) y) (if (zerop y) (zero) (fix x))) " +
	"(equal (get j (set i val mem)) (if (eqp j i) val (get j mem)))"

const boyerTermSrc = "(implies (and (implies x y) (and (implies y z) (and (implies z u) (implies u w)))) (implies x w))"

func (e *boyerEngine) runBoyerOnce(boyerSubst []binding, n int) (bool, int) {
	baseNodes := len(e.nodes)
	baseArgs := len(e.args)

	term := e.parseSexpr(boyerTermSrc)
	for i := 0; i < n; i++ {
		term = e.newApp(e.symOr, []int32{term, e.falseTerm})
	}
	goal := e.applySubst(boyerSubst, term)
	e.rewriteCount = 0
	rw := e.rewrite(goal)

	var trueBuf [32]int32
	var falseBuf [32]int32
	trueLst := trueBuf[:0]
	falseLst := falseBuf[:0]
	proved := e.tautologyp(rw, &trueLst, &falseLst)
	rewrites := e.rewriteCount

	e.nodes = e.nodes[:baseNodes]
	e.args = e.args[:baseArgs]
	return proved, rewrites
}

// ============================================================
// Part 2: Earley Context-Free Grammar Chart Parser
// ============================================================

type gramSym struct {
	isNT bool
	ntID int
	tok  string
}

type gramRule struct {
	id  int
	lhs int
	rhs []gramSym
}

type earleyItem struct {
	ruleID int
	dot    int
	origin int
}

type earleyChart struct {
	cols     [][]earleyItem
	seen     []bool
	numRules int
	maxDotP1 int
	nP1      int
	colSize  int
}

func (c *earleyChart) seenIdx(pos, ruleID, dot, origin int) int {
	return pos*c.colSize + (ruleID*c.maxDotP1+dot)*c.nP1 + origin
}

func (c *earleyChart) addItem(pos, ruleID, dot, origin int) {
	idx := c.seenIdx(pos, ruleID, dot, origin)
	if !c.seen[idx] {
		c.seen[idx] = true
		c.cols[pos] = append(c.cols[pos], earleyItem{ruleID: ruleID, dot: dot, origin: origin})
	}
}

func (c *earleyChart) hasCompleted(ruleID, dot, origin, endPos int) bool {
	return c.seen[c.seenIdx(endPos, ruleID, dot, origin)]
}

func earleyParse(rules []gramRule, startNt int, tokens []string) *earleyChart {
	n := len(tokens)
	maxDot := 0
	for _, r := range rules {
		if len(r.rhs) > maxDot {
			maxDot = len(r.rhs)
		}
	}
	numRules := len(rules)
	maxDotP1 := maxDot + 1
	nP1 := n + 1
	colSize := numRules * maxDotP1 * nP1

	c := &earleyChart{
		cols:     make([][]earleyItem, nP1),
		seen:     make([]bool, nP1*colSize),
		numRules: numRules,
		maxDotP1: maxDotP1,
		nP1:      nP1,
		colSize:  colSize,
	}
	for r := range rules {
		if rules[r].lhs == startNt {
			c.addItem(0, r, 0, 0)
		}
	}
	for pos := 0; pos <= n; pos++ {
		for idx := 0; idx < len(c.cols[pos]); idx++ {
			it := c.cols[pos][idx]
			rule := rules[it.ruleID]
			if it.dot >= len(rule.rhs) {
				origItems := c.cols[it.origin]
				for i := 0; i < len(origItems); i++ {
					prev := origItems[i]
					pr := rules[prev.ruleID]
					if prev.dot < len(pr.rhs) && pr.rhs[prev.dot].isNT && pr.rhs[prev.dot].ntID == rule.lhs {
						c.addItem(pos, prev.ruleID, prev.dot+1, prev.origin)
					}
				}
			} else {
				sym := rule.rhs[it.dot]
				if sym.isNT {
					for r := range rules {
						if rules[r].lhs == sym.ntID {
							c.addItem(pos, r, 0, pos)
						}
					}
				} else if pos < n && tokens[pos] == sym.tok {
					c.addItem(pos+1, it.ruleID, it.dot+1, it.origin)
				}
			}
		}
	}
	return c
}

type parseNode struct {
	isLeaf     bool
	ruleID     int32
	tok        string
	childStart int32
	childLen   int32
}

type parseArena struct {
	nodes    []parseNode
	children []int32
}

func (a *parseArena) newLeaf(tok string) int32 {
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, parseNode{isLeaf: true, tok: tok})
	return id
}

func (a *parseArena) newNode(ruleID int, ch []int32) int32 {
	start := int32(len(a.children))
	a.children = append(a.children, ch...)
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, parseNode{
		isLeaf:     false,
		ruleID:     int32(ruleID),
		childStart: start,
		childLen:   int32(len(ch)),
	})
	return id
}

func (a *parseArena) countNodes(id int32) int {
	nd := a.nodes[id]
	if nd.isLeaf {
		return 1
	}
	sum := 1
	for i := int32(0); i < nd.childLen; i++ {
		sum += a.countNodes(a.children[nd.childStart+i])
	}
	return sum
}

func buildPrefix(arena *parseArena, chart *earleyChart, rules []gramRule, tokens []string, ruleID, dot, origin, endPos int) [][]int32 {
	if dot == 0 {
		if origin == endPos {
			return [][]int32{{}}
		}
		return nil
	}
	sym := rules[ruleID].rhs[dot-1]
	if !sym.isNT {
		if endPos > origin && tokens[endPos-1] == sym.tok && chart.hasCompleted(ruleID, dot-1, origin, endPos-1) {
			pref := buildPrefix(arena, chart, rules, tokens, ruleID, dot-1, origin, endPos-1)
			if len(pref) == 0 {
				return nil
			}
			leaf := arena.newLeaf(sym.tok)
			out := make([][]int32, len(pref))
			for i, p := range pref {
				cp := make([]int32, len(p)+1)
				copy(cp, p)
				cp[len(p)] = leaf
				out[i] = cp
			}
			return out
		}
		return nil
	}
	var acc [][]int32
	for k := origin; k <= endPos; k++ {
		if chart.hasCompleted(ruleID, dot-1, origin, k) {
			rightTrees := buildNtTrees(arena, chart, rules, tokens, sym.ntID, k, endPos)
			if len(rightTrees) > 0 {
				pref := buildPrefix(arena, chart, rules, tokens, ruleID, dot-1, origin, k)
				for _, rt := range rightTrees {
					for _, p := range pref {
						cp := make([]int32, len(p)+1)
						copy(cp, p)
						cp[len(p)] = rt
						acc = append(acc, cp)
					}
				}
			}
		}
	}
	return acc
}

func buildNtTrees(arena *parseArena, chart *earleyChart, rules []gramRule, tokens []string, ntID, startPos, endPos int) []int32 {
	var out []int32
	for rIdx := range rules {
		r := rules[rIdx]
		if r.lhs == ntID && chart.hasCompleted(rIdx, len(r.rhs), startPos, endPos) {
			lists := buildPrefix(arena, chart, rules, tokens, rIdx, len(r.rhs), startPos, endPos)
			for _, children := range lists {
				out = append(out, arena.newNode(rIdx, children))
			}
		}
	}
	return out
}

func nt(id int) gramSym     { return gramSym{isNT: true, ntID: id} }
func tm(tok string) gramSym { return gramSym{isNT: false, tok: tok} }

var catalanGrammar = []gramRule{
	{id: 0, lhs: 0, rhs: []gramSym{tm("a")}},
	{id: 1, lhs: 0, rhs: []gramSym{nt(0), nt(0)}},
}

var exprGrammar = []gramRule{
	{id: 0, lhs: 0, rhs: []gramSym{nt(0), tm("+"), nt(0)}},
	{id: 1, lhs: 0, rhs: []gramSym{nt(0), tm("*"), nt(0)}},
	{id: 2, lhs: 0, rhs: []gramSym{tm("("), nt(0), tm(")")}},
	{id: 3, lhs: 0, rhs: []gramSym{tm("x")}},
}

func runEarleyOnce(arena *parseArena) (int, int, int, int) {
	arena.nodes = arena.nodes[:0]
	arena.children = arena.children[:0]

	toks7 := []string{"a", "a", "a", "a", "a", "a", "a"}
	chart7 := earleyParse(catalanGrammar, 0, toks7)
	trees7 := buildNtTrees(arena, chart7, catalanGrammar, toks7, 0, 0, 7)

	toks8 := []string{"a", "a", "a", "a", "a", "a", "a", "a"}
	chart8 := earleyParse(catalanGrammar, 0, toks8)
	trees8 := buildNtTrees(arena, chart8, catalanGrammar, toks8, 0, 0, 8)

	exprToks := []string{"x", "+", "x", "*", "x", "+", "x", "*", "x", "+", "x"}
	exprChart := earleyParse(exprGrammar, 0, exprToks)
	eTrees := buildNtTrees(arena, exprChart, exprGrammar, exprToks, 0, 0, len(exprToks))

	nodes := 0
	for _, t := range trees7 {
		nodes += arena.countNodes(t)
	}
	for _, t := range trees8 {
		nodes += arena.countNodes(t)
	}
	for _, t := range eTrees {
		nodes += arena.countNodes(t)
	}
	return len(trees7), len(trees8), len(eTrees), nodes
}

func main() {
	eng := newBoyerEngine()
	eng.buildLemmaDb(boyerLemmasSrc)

	boyerSubst := []binding{
		{sym: eng.intern("x"), term: eng.parseSexpr("(f (plus (plus a b) (plus c (zero))))")},
		{sym: eng.intern("y"), term: eng.parseSexpr("(f (times (times a b) (plus c d)))")},
		{sym: eng.intern("z"), term: eng.parseSexpr("(f (reverse (append (append a b) (nil))))")},
		{sym: eng.intern("u"), term: eng.parseSexpr("(equal (plus a b) (difference x y))")},
		{sym: eng.intern("w"), term: eng.parseSexpr("(lessp (remainder a b) (member a (length b)))")},
	}

	arena := &parseArena{
		nodes:    make([]parseNode, 0, 16384),
		children: make([]int32, 0, 32768),
	}

	rewrites := 0
	provedAll := true
	earleyTrees7 := 0
	earleyTrees8 := 0
	exprTrees := 0
	totalNodes := 0

	for r := 0; r < 4; r++ {
		proved, rw := eng.runBoyerOnce(boyerSubst, 0)
		t7, t8, et, nodes := runEarleyOnce(arena)
		rewrites += rw
		provedAll = provedAll && proved
		earleyTrees7 = t7
		earleyTrees8 = t8
		exprTrees = et
		totalNodes += nodes
	}

	fmt.Printf("%t %d %d %d %d %d\n", provedAll, rewrites, earleyTrees7, earleyTrees8, exprTrees, totalNodes)
}
