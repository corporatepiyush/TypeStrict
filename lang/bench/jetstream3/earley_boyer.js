"use strict";

// ============================================================
// Part 1: Boyer Term-Rewriting Tautology Checker (nboyer)
// ============================================================

const trueTerm = { tag: "app", fn: "t", args: [] };
const falseTerm = { tag: "app", fn: "f", args: [] };

function tokenize(src) {
  const toks = [];
  let i = 0;
  const n = src.length;
  while (i < n) {
    const c = src.charCodeAt(i);
    if (c === 32 || c === 10 || c === 13 || c === 9) {
      i++;
    } else if (c === 40) {
      toks.push("(");
      i++;
    } else if (c === 41) {
      toks.push(")");
      i++;
    } else {
      let j = i;
      while (j < n) {
        const ch = src.charCodeAt(j);
        if (ch === 32 || ch === 10 || ch === 13 || ch === 9 || ch === 40 || ch === 41) break;
        j++;
      }
      toks.push(src.slice(i, j));
      i = j;
    }
  }
  return toks;
}

function parseTermAt(toks, i) {
  const tok = toks[i];
  if (tok === "(") {
    const fn = toks[i + 1];
    let pos = i + 2;
    const args = [];
    while (pos < toks.length && toks[pos] !== ")") {
      const r = parseTermAt(toks, pos);
      args.push(r.term);
      pos = r.next;
    }
    return { term: { tag: "app", fn, args }, next: pos + 1 };
  }
  if (/^-?\d+$/.test(tok)) {
    return { term: { tag: "num", value: parseInt(tok, 10) }, next: i + 1 };
  }
  return { term: { tag: "var", name: tok }, next: i + 1 };
}

function parseSexpr(src) {
  return parseTermAt(tokenize(src), 0).term;
}

function buildLemmaDb(src) {
  const toks = tokenize(src);
  const db = new Map();
  let i = 0;
  while (i < toks.length) {
    const r = parseTermAt(toks, i);
    i = r.next;
    const t = r.term;
    if (t.tag === "app" && t.fn === "equal" && t.args.length === 2 && t.args[0].tag === "app") {
      const fn = t.args[0].fn;
      const prev = db.get(fn) || [];
      db.set(fn, [{ lhs: t.args[0], rhs: t.args[1] }, ...prev]);
    }
  }
  return db;
}

function lookupSubst(subst, name) {
  for (let i = 0; i < subst.length; i++) {
    if (subst[i].name === name) return subst[i].term;
  }
  return null;
}

function applySubst(subst, term) {
  if (term.tag === "var") {
    const found = lookupSubst(subst, term.name);
    return found !== null ? found : term;
  }
  if (term.tag === "num") return term;
  return { tag: "app", fn: term.fn, args: term.args.map((a) => applySubst(subst, a)) };
}

function termEqual(x, y) {
  if (x.tag !== y.tag) return false;
  if (x.tag === "var") return x.name === y.name;
  if (x.tag === "num") return x.value === y.value;
  if (x.fn !== y.fn || x.args.length !== y.args.length) return false;
  for (let i = 0; i < x.args.length; i++) {
    if (!termEqual(x.args[i], y.args[i])) return false;
  }
  return true;
}

function termMember(x, lst) {
  for (let i = 0; i < lst.length; i++) {
    if (termEqual(x, lst[i])) return true;
  }
  return false;
}

function unify(term, pat, subst) {
  if (pat.tag === "var") {
    const bound = lookupSubst(subst, pat.name);
    if (bound !== null) return termEqual(term, bound) ? subst : null;
    return [...subst, { name: pat.name, term }];
  }
  if (pat.tag === "num") {
    return term.tag === "num" && term.value === pat.value ? subst : null;
  }
  if (term.tag !== "app" || term.fn !== pat.fn || term.args.length !== pat.args.length) return null;
  let cur = subst;
  for (let i = 0; i < term.args.length; i++) {
    cur = unify(term.args[i], pat.args[i], cur);
    if (cur === null) return null;
  }
  return cur;
}

let rewriteCount = 0;
function rewrite(db, term) {
  rewriteCount++;
  if (term.tag !== "app") return term;
  const newArgs = new Array(term.args.length);
  for (let i = 0; i < term.args.length; i++) {
    newArgs[i] = rewrite(db, term.args[i]);
  }
  const rebuilt = { tag: "app", fn: term.fn, args: newArgs };
  const lemmas = db.get(term.fn);
  if (lemmas) {
    for (let i = 0; i < lemmas.length; i++) {
      const subst = unify(rebuilt, lemmas[i].lhs, []);
      if (subst !== null) {
        return rewrite(db, applySubst(subst, lemmas[i].rhs));
      }
    }
  }
  return rebuilt;
}

function isTrue(x, trueLst) {
  return termEqual(x, trueTerm) || termMember(x, trueLst);
}

function isFalse(x, falseLst) {
  return termEqual(x, falseTerm) || termMember(x, falseLst);
}

function tautologyp(x, trueLst, falseLst) {
  if (isTrue(x, trueLst)) return true;
  if (isFalse(x, falseLst)) return false;
  if (x.tag === "app" && x.fn === "if" && x.args.length === 3) {
    const [test, thenBr, elseBr] = x.args;
    if (isTrue(test, trueLst)) return tautologyp(thenBr, trueLst, falseLst);
    if (isFalse(test, falseLst)) return tautologyp(elseBr, trueLst, falseLst);
    return (
      tautologyp(thenBr, [...trueLst, test], falseLst) &&
      tautologyp(elseBr, trueLst, [...falseLst, test])
    );
  }
  return false;
}

const boyerLemmasSrc =
  "(equal (compile form) (reverse (codegen (optimize form) (nil)))) " +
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
  "(equal (get j (set i val mem)) (if (eqp j i) val (get j mem)))";

const boyerTermSrc =
  "(implies (and (implies x y) (and (implies y z) (and (implies z u) (implies u w)))) (implies x w))";

const boyerSubst = [
  { name: "x", term: parseSexpr("(f (plus (plus a b) (plus c (zero))))") },
  { name: "y", term: parseSexpr("(f (times (times a b) (plus c d)))") },
  { name: "z", term: parseSexpr("(f (reverse (append (append a b) (nil))))") },
  { name: "u", term: parseSexpr("(equal (plus a b) (difference x y))") },
  { name: "w", term: parseSexpr("(lessp (remainder a b) (member a (length b)))") },
];

function runBoyerOnce(db, n) {
  let term = parseSexpr(boyerTermSrc);
  for (let i = 0; i < n; i++) {
    term = { tag: "app", fn: "or", args: [term, falseTerm] };
  }
  const goal = applySubst(boyerSubst, term);
  rewriteCount = 0;
  const rw = rewrite(db, goal);
  const proved = tautologyp(rw, [], []);
  return { proved, rewrites: rewriteCount };
}

// ============================================================
// Part 2: Earley Context-Free Grammar Chart Parser
// ============================================================

const itemKey = (ruleId, dot, origin) => ruleId * 100000 + dot * 1000 + origin;

function addItem(col, item) {
  const k = itemKey(item.ruleId, item.dot, item.origin);
  if (!col.seen.has(k)) {
    col.seen.add(k);
    col.items.push(item);
  }
}

function earleyParse(rules, startNt, tokens) {
  const n = tokens.length;
  const chart = Array.from({ length: n + 1 }, () => ({ items: [], seen: new Set() }));
  for (let r = 0; r < rules.length; r++) {
    if (rules[r].lhs === startNt) addItem(chart[0], { ruleId: r, dot: 0, origin: 0 });
  }
  for (let pos = 0; pos <= n; pos++) {
    const col = chart[pos];
    for (let idx = 0; idx < col.items.length; idx++) {
      const it = col.items[idx];
      const rule = rules[it.ruleId];
      if (it.dot >= rule.rhs.length) {
        const origItems = chart[it.origin].items;
        for (let i = 0; i < origItems.length; i++) {
          const prev = origItems[i];
          const pr = rules[prev.ruleId];
          if (prev.dot < pr.rhs.length && pr.rhs[prev.dot].tag === "nt" && pr.rhs[prev.dot].id === rule.lhs) {
            addItem(chart[pos], { ruleId: prev.ruleId, dot: prev.dot + 1, origin: prev.origin });
          }
        }
      } else {
        const sym = rule.rhs[it.dot];
        if (sym.tag === "nt") {
          for (let r = 0; r < rules.length; r++) {
            if (rules[r].lhs === sym.id) addItem(chart[pos], { ruleId: r, dot: 0, origin: pos });
          }
        } else if (pos < n && tokens[pos] === sym.tok) {
          addItem(chart[pos + 1], { ruleId: it.ruleId, dot: it.dot + 1, origin: it.origin });
        }
      }
    }
  }
  return chart;
}

function hasCompleted(chart, ruleId, dot, origin, endPos) {
  return chart[endPos].seen.has(itemKey(ruleId, dot, origin));
}

function buildPrefix(chart, rules, tokens, ruleId, dot, origin, endPos) {
  if (dot === 0) return origin === endPos ? [[]] : [];
  const sym = rules[ruleId].rhs[dot - 1];
  if (sym.tag === "term") {
    if (endPos > origin && tokens[endPos - 1] === sym.tok && hasCompleted(chart, ruleId, dot - 1, origin, endPos - 1)) {
      const pref = buildPrefix(chart, rules, tokens, ruleId, dot - 1, origin, endPos - 1);
      const leaf = { tag: "leaf", tok: sym.tok };
      return pref.map((p) => [...p, leaf]);
    }
    return [];
  }
  const acc = [];
  for (let k = origin; k <= endPos; k++) {
    if (hasCompleted(chart, ruleId, dot - 1, origin, k)) {
      const rightTrees = buildNtTrees(chart, rules, tokens, sym.id, k, endPos);
      if (rightTrees.length > 0) {
        const pref = buildPrefix(chart, rules, tokens, ruleId, dot - 1, origin, k);
        for (const rt of rightTrees) {
          for (const p of pref) acc.push([...p, rt]);
        }
      }
    }
  }
  return acc;
}

function buildNtTrees(chart, rules, tokens, ntId, startPos, endPos) {
  const out = [];
  for (let rIdx = 0; rIdx < rules.length; rIdx++) {
    const r = rules[rIdx];
    if (r.lhs === ntId && hasCompleted(chart, rIdx, r.rhs.length, startPos, endPos)) {
      const lists = buildPrefix(chart, rules, tokens, rIdx, r.rhs.length, startPos, endPos);
      for (const children of lists) {
        out.push({ tag: "node", ruleId: rIdx, children });
      }
    }
  }
  return out;
}

function countTreeNodes(t) {
  if (t.tag === "leaf") return 1;
  let sum = 1;
  for (const ch of t.children) sum += countTreeNodes(ch);
  return sum;
}

const nt = (id) => ({ tag: "nt", id });
const tm = (tok) => ({ tag: "term", tok });

const catalanGrammar = [
  { id: 0, lhs: 0, rhs: [tm("a")] },
  { id: 1, lhs: 0, rhs: [nt(0), nt(0)] },
];

const exprGrammar = [
  { id: 0, lhs: 0, rhs: [nt(0), tm("+"), nt(0)] },
  { id: 1, lhs: 0, rhs: [nt(0), tm("*"), nt(0)] },
  { id: 2, lhs: 0, rhs: [tm("("), nt(0), tm(")")] },
  { id: 3, lhs: 0, rhs: [tm("x")] },
];

function runEarleyOnce() {
  const toks7 = Array(7).fill("a");
  const chart7 = earleyParse(catalanGrammar, 0, toks7);
  const trees7 = buildNtTrees(chart7, catalanGrammar, toks7, 0, 0, 7);

  const toks8 = Array(8).fill("a");
  const chart8 = earleyParse(catalanGrammar, 0, toks8);
  const trees8 = buildNtTrees(chart8, catalanGrammar, toks8, 0, 0, 8);

  const exprToks = ["x", "+", "x", "*", "x", "+", "x", "*", "x", "+", "x"];
  const exprChart = earleyParse(exprGrammar, 0, exprToks);
  const eTrees = buildNtTrees(exprChart, exprGrammar, exprToks, 0, 0, exprToks.length);

  let nodes = 0;
  for (const t of trees7) nodes += countTreeNodes(t);
  for (const t of trees8) nodes += countTreeNodes(t);
  for (const t of eTrees) nodes += countTreeNodes(t);
  return { trees7: trees7.length, trees8: trees8.length, exprTrees: eTrees.length, nodes };
}

const db = buildLemmaDb(boyerLemmasSrc);
let rewrites = 0;
let provedAll = true;
let earleyTrees7 = 0;
let earleyTrees8 = 0;
let exprTrees = 0;
let totalNodes = 0;

for (let r = 0; r < 4; r++) {
  const b = runBoyerOnce(db, 0);
  const e = runEarleyOnce();
  rewrites += b.rewrites;
  provedAll = provedAll && b.proved;
  earleyTrees7 = e.trees7;
  earleyTrees8 = e.trees8;
  exprTrees = e.exprTrees;
  totalNodes += e.nodes;
}

console.log(`${provedAll ? "true" : "false"} ${rewrites} ${earleyTrees7} ${earleyTrees8} ${exprTrees} ${totalNodes}`);
