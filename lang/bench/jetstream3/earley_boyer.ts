// Earley CFG chart parser + Boyer term-rewriting tautology checker
// (JetStream 3.0 / Octane earley-boyer).

// ============================================================
// Part 1: Boyer Term-Rewriting Tautology Checker (nboyer)
// ============================================================

type Term =
  | { readonly tag: "var"; readonly name: string }
  | { readonly tag: "num"; readonly value: Int }
  | { readonly tag: "app"; readonly fn: string; readonly args: List<Term> };

type Lemma = { readonly lhs: Term; readonly rhs: Term };
type Binding = { readonly name: string; readonly term: Term };
type RewriteResult = { readonly term: Term; readonly count: Int };
type ParseTermRes = { readonly term: Term; readonly next: Int };
type ParseArgsRes = { readonly args: List<Term>; readonly next: Int };

const trueTerm: Term = { tag: "app", fn: "t", args: list<Term>() };
const falseTerm: Term = { tag: "app", fn: "f", args: list<Term>() };

const isSpace = (c: Int): boolean => c === 32 || c === 10 || c === 13 || c === 9;
const isParen = (c: Int): boolean => c === 40 || c === 41;

const scanAtomEnd = (b: Bytes, i: Int, len: Int): Int => {
  const c = b.at(i).orElse(0);
  return i >= len || isSpace(c) || isParen(c) ? i : scanAtomEnd(b, i + 1, len);
};

const tokenizeLoop = (b: Bytes, i: Int, len: Int, acc: List<string>): List<string> => {
  const c = b.at(i).orElse(0);
  return i >= len
    ? acc
    : isSpace(c)
      ? tokenizeLoop(b, i + 1, len, acc)
      : c === 40
        ? tokenizeLoop(b, i + 1, len, acc.append("("))
        : c === 41
          ? tokenizeLoop(b, i + 1, len, acc.append(")"))
          : tokenizeAtom(b, i, len, acc);
};

const tokenizeAtom = (b: Bytes, i: Int, len: Int, acc: List<string>): List<string> => {
  const end = scanAtomEnd(b, i, len);
  const tok = b.slice(i, end).text().orElse("");
  return tokenizeLoop(b, end, len, acc.append(tok));
};

const parseTermList = (toks: List<string>, i: Int, acc: List<Term>): ParseArgsRes =>
  i >= toks.len() || toks.at(i) === ")"
    ? { args: acc, next: i + 1 }
    : parseTermListStep(toks, parseTermAt(toks, i), acc);

const parseTermListStep = (toks: List<string>, res: ParseTermRes, acc: List<Term>): ParseArgsRes =>
  parseTermList(toks, res.next, acc.append(res.term));

const parseTermAt = (toks: List<string>, i: Int): ParseTermRes => {
  const tok = toks.at(i);
  return tok === "("
    ? parseAppAt(toks, i + 1)
    : match(tok.parseInt(), {
        some: (n) => ({ term: { tag: "num", value: n.value }, next: i + 1 }),
        none: () => ({ term: { tag: "var", name: tok }, next: i + 1 }),
      });
};

const parseAppAt = (toks: List<string>, i: Int): ParseTermRes => {
  const fnName = toks.at(i);
  const rest = parseTermList(toks, i + 1, list<Term>());
  return { term: { tag: "app", fn: fnName, args: rest.args }, next: rest.next };
};

const parseSexpr = (src: string): Term => {
  const b = utf8(src);
  const toks = tokenizeLoop(b, 0, b.length(), list<string>());
  return parseTermAt(toks, 0).term;
};

const parseAllTerms = (toks: List<string>, i: Int, acc: List<Term>): List<Term> =>
  i >= toks.len()
    ? acc
    : parseAllTermsStep(toks, parseTermAt(toks, i), acc);

const parseAllTermsStep = (toks: List<string>, res: ParseTermRes, acc: List<Term>): List<Term> =>
  parseAllTerms(toks, res.next, acc.append(res.term));

const addLemma = (db: Dict<string, List<Lemma>>, t: Term): Dict<string, List<Lemma>> =>
  match(t, {
    app: (eq) =>
      eq.fn === "equal" && eq.args.len() === 2
        ? match(eq.args.at(0), {
            app: (lhs) => {
              const prev = db.get(lhs.fn).orElse(list<Lemma>());
              const next = list<Lemma>({ lhs: eq.args.at(0), rhs: eq.args.at(1) }).concat(prev);
              return db.set(lhs.fn, next);
            },
            _: () => db,
          })
        : db,
    _: () => db,
  });

const buildLemmaDb = (src: string): Dict<string, List<Lemma>> => {
  const b = utf8(src);
  const toks = tokenizeLoop(b, 0, b.length(), list<string>());
  const forms = parseAllTerms(toks, 0, list<Term>());
  return forms.fold(dict<string, List<Lemma>>(), addLemma);
};

const lookupSubst = (subst: List<Binding>, name: string, i: Int): Option<Term> =>
  i >= subst.len()
    ? none<Term>()
    : subst.at(i).name === name
      ? some(subst.at(i).term)
      : lookupSubst(subst, name, i + 1);

const applySubst = (subst: List<Binding>, term: Term): Term =>
  match(term, {
    var: (v) => lookupSubst(subst, v.name, 0).orElse(term),
    num: () => term,
    app: (a) => ({ tag: "app", fn: a.fn, args: a.args.map((arg) => applySubst(subst, arg)) }),
  });

const termListEqual = (xs: List<Term>, ys: List<Term>, i: Int): boolean =>
  i >= xs.len()
    ? true
    : termEqual(xs.at(i), ys.at(i))
      ? termListEqual(xs, ys, i + 1)
      : false;

const termEqual = (x: Term, y: Term): boolean =>
  match(x, {
    var: (vx) => match(y, { var: (vy) => vx.name === vy.name, _: () => false }),
    num: (nx) => match(y, { num: (ny) => nx.value === ny.value, _: () => false }),
    app: (ax) =>
      match(y, {
        app: (ay) =>
          ax.fn === ay.fn && ax.args.len() === ay.args.len()
            ? termListEqual(ax.args, ay.args, 0)
            : false,
        _: () => false,
      }),
  });

const termMember = (x: Term, lst: List<Term>, i: Int): boolean =>
  i >= lst.len()
    ? false
    : termEqual(x, lst.at(i))
      ? true
      : termMember(x, lst, i + 1);

const unifyArgs = (
  xs: List<Term>,
  ys: List<Term>,
  i: Int,
  subst: List<Binding>,
): Option<List<Binding>> =>
  i >= xs.len()
    ? some(subst)
    : match(unify(xs.at(i), ys.at(i), subst), {
        some: (next) => unifyArgs(xs, ys, i + 1, next.value),
        none: () => none<List<Binding>>(),
      });

const unify = (term: Term, pat: Term, subst: List<Binding>): Option<List<Binding>> =>
  match(pat, {
    var: (v) =>
      match(lookupSubst(subst, v.name, 0), {
        some: (bound) => (termEqual(term, bound.value) ? some(subst) : none<List<Binding>>()),
        none: () => some(subst.append({ name: v.name, term: term })),
      }),
    num: (n) =>
      match(term, {
        num: (m) => (m.value === n.value ? some(subst) : none<List<Binding>>()),
        _: () => none<List<Binding>>(),
      }),
    app: (pa) =>
      match(term, {
        app: (ta) =>
          ta.fn === pa.fn && ta.args.len() === pa.args.len()
            ? unifyArgs(ta.args, pa.args, 0, subst)
            : none<List<Binding>>(),
        _: () => none<List<Binding>>(),
      }),
  });

type RewriteArgsRes = { readonly args: List<Term>; readonly count: Int };

const rewriteArgs = (
  db: Dict<string, List<Lemma>>,
  args: List<Term>,
  i: Int,
  acc: List<Term>,
  count: Int,
): RewriteArgsRes =>
  i >= args.len()
    ? { args: acc, count: count }
    : rewriteArgsStep(db, args, i, acc, rewrite(db, args.at(i), count));

const rewriteArgsStep = (
  db: Dict<string, List<Lemma>>,
  args: List<Term>,
  i: Int,
  acc: List<Term>,
  res: RewriteResult,
): RewriteArgsRes =>
  rewriteArgs(db, args, i + 1, acc.append(res.term), res.count);

const tryLemmas = (
  db: Dict<string, List<Lemma>>,
  term: Term,
  lemmas: List<Lemma>,
  i: Int,
  count: Int,
): RewriteResult =>
  i >= lemmas.len()
    ? { term: term, count: count }
    : match(unify(term, lemmas.at(i).lhs, list<Binding>()), {
        some: (subst) => rewrite(db, applySubst(subst.value, lemmas.at(i).rhs), count),
        none: () => tryLemmas(db, term, lemmas, i + 1, count),
      });

const rewrite = (db: Dict<string, List<Lemma>>, term: Term, count: Int): RewriteResult => {
  const c1 = count + 1;
  return match(term, {
    var: () => ({ term: term, count: c1 }),
    num: () => ({ term: term, count: c1 }),
    app: (a) => {
      const rwArgs = rewriteArgs(db, a.args, 0, list<Term>(), c1);
      const rebuilt: Term = { tag: "app", fn: a.fn, args: rwArgs.args };
      const lemmas = db.get(a.fn).orElse(list<Lemma>());
      return tryLemmas(db, rebuilt, lemmas, 0, rwArgs.count);
    },
  });
};

const isTrue = (x: Term, trueLst: List<Term>): boolean =>
  termEqual(x, trueTerm) || termMember(x, trueLst, 0);

const isFalse = (x: Term, falseLst: List<Term>): boolean =>
  termEqual(x, falseTerm) || termMember(x, falseLst, 0);

const tautologyIf = (
  test: Term,
  thenBr: Term,
  elseBr: Term,
  trueLst: List<Term>,
  falseLst: List<Term>,
): boolean =>
  isTrue(test, trueLst)
    ? tautologyp(thenBr, trueLst, falseLst)
    : isFalse(test, falseLst)
      ? tautologyp(elseBr, trueLst, falseLst)
      : tautologyp(thenBr, trueLst.append(test), falseLst)
        ? tautologyp(elseBr, trueLst, falseLst.append(test))
        : false;

const tautologyp = (x: Term, trueLst: List<Term>, falseLst: List<Term>): boolean =>
  isTrue(x, trueLst)
    ? true
    : isFalse(x, falseLst)
      ? false
      : match(x, {
          app: (a) =>
            a.fn === "if" && a.args.len() === 3
              ? tautologyIf(a.args.at(0), a.args.at(1), a.args.at(2), trueLst, falseLst)
              : false,
          _: () => false,
        });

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

const boyerSubst: List<Binding> = list(
  { name: "x", term: parseSexpr("(f (plus (plus a b) (plus c (zero))))") },
  { name: "y", term: parseSexpr("(f (times (times a b) (plus c d)))") },
  { name: "z", term: parseSexpr("(f (reverse (append (append a b) (nil))))") },
  { name: "u", term: parseSexpr("(equal (plus a b) (difference x y))") },
  { name: "w", term: parseSexpr("(lessp (remainder a b) (member a (length b)))") },
);

const wrapOrFalse = (t: Term, n: Int): Term =>
  n <= 0 ? t : wrapOrFalse({ tag: "app", fn: "or", args: list(t, falseTerm) }, n - 1);

const runBoyerOnce = (db: Dict<string, List<Lemma>>, n: Int): { readonly proved: boolean; readonly rewrites: Int } => {
  const goal = applySubst(boyerSubst, wrapOrFalse(parseSexpr(boyerTermSrc), n));
  const rw = rewrite(db, goal, 0);
  const proved = tautologyp(rw.term, list<Term>(), list<Term>());
  return { proved: proved, rewrites: rw.count };
};

// ============================================================
// Part 2: Earley Context-Free Grammar Chart Parser
// ============================================================

type Sym =
  | { readonly tag: "nt"; readonly id: Int }
  | { readonly tag: "term"; readonly tok: string };

type Rule = { readonly id: Int; readonly lhs: Int; readonly rhs: List<Sym> };
type Item = { readonly ruleId: Int; readonly dot: Int; readonly origin: Int };
type Column = { readonly items: List<Item>; readonly seen: Dict<Int, boolean> };

type ParseTree =
  | { readonly tag: "leaf"; readonly tok: string }
  | { readonly tag: "node"; readonly ruleId: Int; readonly children: List<ParseTree> };

const itemKey = (ruleId: Int, dot: Int, origin: Int): Int =>
  ruleId * 100000 + dot * 1000 + origin;

const addItemToCol = (col: Column, item: Item): Column => {
  const k = itemKey(item.ruleId, item.dot, item.origin);
  return match(col.seen.get(k), {
    some: () => col,
    none: () => ({ items: col.items.append(item), seen: col.seen.set(k, true) }),
  });
};

const addItemAt = (chart: List<Column>, pos: Int, item: Item): List<Column> =>
  chart.update(pos, (col) => addItemToCol(col, item));

const predictRules = (
  rules: List<Rule>,
  targetNt: Int,
  pos: Int,
  rIdx: Int,
  chart: List<Column>,
): List<Column> =>
  rIdx >= rules.len()
    ? chart
    : rules.at(rIdx).lhs === targetNt
      ? predictRules(rules, targetNt, pos, rIdx + 1, addItemAt(chart, pos, { ruleId: rIdx, dot: 0, origin: pos }))
      : predictRules(rules, targetNt, pos, rIdx + 1, chart);

const completeAt = (
  rules: List<Rule>,
  originItems: List<Item>,
  lhsNt: Int,
  pos: Int,
  i: Int,
  chart: List<Column>,
): List<Column> => {
  const it = i < originItems.len() ? originItems.at(i) : { ruleId: 0, dot: 0, origin: 0 };
  const r = rules.at(it.ruleId);
  const matches =
    i < originItems.len() && it.dot < r.rhs.len()
      ? match(r.rhs.at(it.dot), { nt: (s) => s.id === lhsNt, term: () => false })
      : false;
  return i >= originItems.len()
    ? chart
    : completeAt(
        rules,
        originItems,
        lhsNt,
        pos,
        i + 1,
        matches ? addItemAt(chart, pos, { ruleId: it.ruleId, dot: it.dot + 1, origin: it.origin }) : chart,
      );
};

const processItem = (
  rules: List<Rule>,
  tokens: List<string>,
  pos: Int,
  item: Item,
  chart: List<Column>,
): List<Column> => {
  const rule = rules.at(item.ruleId);
  return item.dot >= rule.rhs.len()
    ? completeAt(rules, chart.at(item.origin).items, rule.lhs, pos, 0, chart)
    : match(rule.rhs.at(item.dot), {
        nt: (s) => predictRules(rules, s.id, pos, 0, chart),
        term: (t) =>
          pos < tokens.len() && tokens.at(pos) === t.tok
            ? addItemAt(chart, pos + 1, { ruleId: item.ruleId, dot: item.dot + 1, origin: item.origin })
            : chart,
      });
};

const processColumn = (
  rules: List<Rule>,
  tokens: List<string>,
  pos: Int,
  idx: Int,
  chart: List<Column>,
): List<Column> => {
  const col = chart.at(pos);
  return idx >= col.items.len()
    ? chart
    : processColumn(rules, tokens, pos, idx + 1, processItem(rules, tokens, pos, col.items.at(idx), chart));
};

const earleyLoop = (
  rules: List<Rule>,
  tokens: List<string>,
  pos: Int,
  chart: List<Column>,
): List<Column> =>
  pos > tokens.len()
    ? chart
    : earleyLoop(rules, tokens, pos + 1, processColumn(rules, tokens, pos, 0, chart));

const earleyParse = (rules: List<Rule>, startNt: Int, tokens: List<string>): List<Column> => {
  const nPlus1 = (tokens.len() + 1).natural().orElse(1);
  const emptyChart = filled(nPlus1, { items: list<Item>(), seen: dict<Int, boolean>() });
  const initChart = predictRules(rules, startNt, 0, 0, emptyChart);
  return earleyLoop(rules, tokens, 0, initChart);
};

// Reconstruct all derivation trees from the completed Earley chart
const hasCompleted = (chart: List<Column>, ruleId: Int, dot: Int, origin: Int, endPos: Int): boolean =>
  match(chart.at(endPos).seen.get(itemKey(ruleId, dot, origin)), {
    some: () => true,
    none: () => false,
  });

const combinePrefixes = (
  prefixes: List<List<ParseTree>>,
  child: ParseTree,
  i: Int,
  acc: List<List<ParseTree>>,
): List<List<ParseTree>> =>
  i >= prefixes.len()
    ? acc
    : combinePrefixes(prefixes, child, i + 1, acc.append(prefixes.at(i).append(child)));

const combineLists = (
  prefixes: List<List<ParseTree>>,
  children: List<ParseTree>,
  j: Int,
  acc: List<List<ParseTree>>,
): List<List<ParseTree>> =>
  j >= children.len()
    ? acc
    : combineLists(prefixes, children, j + 1, combinePrefixes(prefixes, children.at(j), 0, acc));

const buildPrefix = (
  chart: List<Column>,
  rules: List<Rule>,
  tokens: List<string>,
  ruleId: Int,
  dot: Int,
  origin: Int,
  endPos: Int,
): List<List<ParseTree>> => {
  const rule = rules.at(ruleId);
  return dot === 0
    ? origin === endPos
      ? list(list<ParseTree>())
      : list<List<ParseTree>>()
    : match(rule.rhs.at(dot - 1), {
        term: (t) =>
          endPos > origin && tokens.at(endPos - 1) === t.tok && hasCompleted(chart, ruleId, dot - 1, origin, endPos - 1)
            ? combinePrefixes(
                buildPrefix(chart, rules, tokens, ruleId, dot - 1, origin, endPos - 1),
                { tag: "leaf", tok: t.tok },
                0,
                list<List<ParseTree>>(),
              )
            : list<List<ParseTree>>(),
        nt: (s) =>
          splitNonTerminal(chart, rules, tokens, ruleId, dot, origin, endPos, s.id, origin, list<List<ParseTree>>()),
      });
};

const splitNonTerminal = (
  chart: List<Column>,
  rules: List<Rule>,
  tokens: List<string>,
  ruleId: Int,
  dot: Int,
  origin: Int,
  endPos: Int,
  ntId: Int,
  k: Int,
  acc: List<List<ParseTree>>,
): List<List<ParseTree>> =>
  k > endPos
    ? acc
    : hasCompleted(chart, ruleId, dot - 1, origin, k)
      ? splitNonTerminalStep(
          chart,
          rules,
          tokens,
          ruleId,
          dot,
          origin,
          endPos,
          ntId,
          k,
          buildNtTrees(chart, rules, tokens, ntId, k, endPos),
          acc,
        )
      : splitNonTerminal(chart, rules, tokens, ruleId, dot, origin, endPos, ntId, k + 1, acc);

const splitNonTerminalStep = (
  chart: List<Column>,
  rules: List<Rule>,
  tokens: List<string>,
  ruleId: Int,
  dot: Int,
  origin: Int,
  endPos: Int,
  ntId: Int,
  k: Int,
  rightTrees: List<ParseTree>,
  acc: List<List<ParseTree>>,
): List<List<ParseTree>> => {
  const nextAcc =
    rightTrees.len() === 0
      ? acc
      : combineLists(
          buildPrefix(chart, rules, tokens, ruleId, dot - 1, origin, k),
          rightTrees,
          0,
          acc,
        );
  return splitNonTerminal(chart, rules, tokens, ruleId, dot, origin, endPos, ntId, k + 1, nextAcc);
};

const buildNtTreesLoop = (
  chart: List<Column>,
  rules: List<Rule>,
  tokens: List<string>,
  ntId: Int,
  startPos: Int,
  endPos: Int,
  rIdx: Int,
  acc: List<ParseTree>,
): List<ParseTree> => {
  const r = rIdx < rules.len() ? rules.at(rIdx) : { id: 0, lhs: 0 - 1, rhs: list<Sym>() };
  const ready =
    rIdx < rules.len() && r.lhs === ntId && hasCompleted(chart, rIdx, r.rhs.len(), startPos, endPos);
  const nextAcc = ready
    ? buildPrefix(chart, rules, tokens, rIdx, r.rhs.len(), startPos, endPos).fold(acc, (a, children) =>
        a.append({ tag: "node", ruleId: rIdx, children: children }),
      )
    : acc;
  return rIdx >= rules.len()
    ? acc
    : buildNtTreesLoop(chart, rules, tokens, ntId, startPos, endPos, rIdx + 1, nextAcc);
};

const buildNtTrees = (
  chart: List<Column>,
  rules: List<Rule>,
  tokens: List<string>,
  ntId: Int,
  startPos: Int,
  endPos: Int,
): List<ParseTree> => buildNtTreesLoop(chart, rules, tokens, ntId, startPos, endPos, 0, list<ParseTree>());

const countTreeNodes = (t: ParseTree): Int =>
  match(t, {
    leaf: () => 1,
    node: (n) => n.children.fold(1, (acc, ch) => acc + countTreeNodes(ch)),
  });

const nt = (id: Int): Sym => ({ tag: "nt", id: id });
const tm = (tok: string): Sym => ({ tag: "term", tok: tok });

// Classic Octane Earley grammar: S -> a | S S
const catalanGrammar: List<Rule> = list(
  { id: 0, lhs: 0, rhs: list(tm("a")) },
  { id: 1, lhs: 0, rhs: list(nt(0), nt(0)) },
);

// Ambiguous arithmetic expression grammar: E -> E + E | E * E | ( E ) | x
const exprGrammar: List<Rule> = list(
  { id: 0, lhs: 0, rhs: list(nt(0), tm("+"), nt(0)) },
  { id: 1, lhs: 0, rhs: list(nt(0), tm("*"), nt(0)) },
  { id: 2, lhs: 0, rhs: list(tm("("), nt(0), tm(")")) },
  { id: 3, lhs: 0, rhs: list(tm("x")) },
);

type EarleySummary = { readonly trees7: Int; readonly trees8: Int; readonly exprTrees: Int; readonly nodes: Int };

const runEarleyOnce = (): EarleySummary => {
  const toks7 = filled(7, "a");
  const chart7 = earleyParse(catalanGrammar, 0, toks7);
  const trees7 = buildNtTrees(chart7, catalanGrammar, toks7, 0, 0, 7);

  const toks8 = filled(8, "a");
  const chart8 = earleyParse(catalanGrammar, 0, toks8);
  const trees8 = buildNtTrees(chart8, catalanGrammar, toks8, 0, 0, 8);

  const exprToks = list("x", "+", "x", "*", "x", "+", "x", "*", "x", "+", "x");
  const exprChart = earleyParse(exprGrammar, 0, exprToks);
  const eTrees = buildNtTrees(exprChart, exprGrammar, exprToks, 0, 0, exprToks.len());

  const n1 = trees7.fold(0, (a, t) => a + countTreeNodes(t));
  const n2 = trees8.fold(0, (a, t) => a + countTreeNodes(t));
  const n3 = eTrees.fold(0, (a, t) => a + countTreeNodes(t));
  return { trees7: trees7.len(), trees8: trees8.len(), exprTrees: eTrees.len(), nodes: n1 + n2 + n3 };
};

type BenchAcc = {
  readonly rewrites: Int;
  readonly provedAll: boolean;
  readonly earleyTrees7: Int;
  readonly earleyTrees8: Int;
  readonly exprTrees: Int;
  readonly totalNodes: Int;
};

const runRounds = (db: Dict<string, List<Lemma>>, r: Int, limit: Int, acc: BenchAcc): BenchAcc => {
  const b = r < limit ? runBoyerOnce(db, 0) : { proved: true, rewrites: 0 };
  const e = r < limit ? runEarleyOnce() : { trees7: 0, trees8: 0, exprTrees: 0, nodes: 0 };
  return r >= limit
    ? acc
    : runRounds(db, r + 1, limit, {
        rewrites: acc.rewrites + b.rewrites,
        provedAll: acc.provedAll && b.proved,
        earleyTrees7: e.trees7,
        earleyTrees8: e.trees8,
        exprTrees: e.exprTrees,
        totalNodes: acc.totalNodes + e.nodes,
      });
};

const run = (): string => {
  const db = buildLemmaDb(boyerLemmasSrc);
  const res = runRounds(db, 0, 4, {
    rewrites: 0,
    provedAll: true,
    earleyTrees7: 0,
    earleyTrees8: 0,
    exprTrees: 0,
    totalNodes: 0,
  });
  return `${res.provedAll ? "true" : "false"} ${res.rewrites.show()} ${res.earleyTrees7.show()} ${res.earleyTrees8.show()} ${res.exprTrees.show()} ${res.totalNodes.show()}`;
};

export const main: Main = run();
