// OfflineAssembler: LLInt .asm tokenizer, recursive-descent parser, AST builder,
// canonical AST dumper, and target lowering pass (RexBench / JetStream 3.0).
// Standalone JS twin matching offline_assembler.ts byte-for-byte.
"use strict";

const gprSet = new Set([
  "t0", "t1", "t2", "t3", "t4", "t5", "cfr", "a0", "a1", "a2", "a3",
  "r0", "r1", "sp", "lr", "pc",
  "csr0", "csr1", "csr2", "csr3", "csr4", "csr5", "csr6", "csr7", "csr8", "csr9",
]);

const fprSet = new Set([
  "ft0", "ft1", "ft2", "ft3", "ft4", "ft5", "fa0", "fa1", "fa2", "fa3",
  "csfr0", "csfr1", "csfr2", "csfr3", "csfr4", "csfr5", "csfr6", "csfr7", "fr",
]);

const instructionSet = new Set([
  "emit", "addi", "andi", "lshifti", "lshiftp", "lshiftq", "muli", "negi", "negp", "negq",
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
  "cloopCallSlowPathVoid", "cloopDo",
]);

const keywordSet = new Set([
  "true", "false", "if", "then", "else", "elsif", "end", "and", "or", "not",
  "global", "macro", "const", "constexpr", "sizeof", "error", "include",
]);

const isGpr = (s) => gprSet.has(s);
const isFpr = (s) => fprSet.has(s);
const isRegisterName = (s) => isGpr(s) || isFpr(s);
const isInstructionName = (s) => instructionSet.has(s);
const isKeywordName = (s) => keywordSet.has(s) || isRegisterName(s) || isInstructionName(s);
const isBranchOp = (op) => op.startsWith("b");
const hasFallThroughOp = (op) => op !== "ret" && op !== "jmp";

function isDigit(c) { return c >= 48 && c <= 57; }
function isOctDigit(c) { return c >= 48 && c <= 55; }
function isHexDigit(c) { return (c >= 48 && c <= 57) || (c >= 65 && c <= 70) || (c >= 97 && c <= 102); }
function hexVal(c) { return c >= 48 && c <= 57 ? c - 48 : c >= 65 && c <= 70 ? c - 55 : c - 87; }
function isAlpha(c) { return (c >= 65 && c <= 90) || (c >= 97 && c <= 122); }
function isWordCont(c) { return isAlpha(c) || isDigit(c) || c === 95 || c === 46; }
function isLabelCont(c) { return isAlpha(c) || isDigit(c) || c === 95; }

function lexAsm(source) {
  const out = [];
  const n = source.length;
  let pos = 0;
  let line = 1;
  let wsFound = false;
  let pendingAnn = null;

  while (pos < n) {
    const c = source.charCodeAt(pos);
    const c1 = pos + 1 < n ? source.charCodeAt(pos + 1) : -1;
    if (c === 35) {
      pos++;
      while (pos < n && source.charCodeAt(pos) !== 10) pos++;
      wsFound = false;
    } else if (c === 47 && c1 === 47) {
      const start = pos;
      pos += 2;
      while (pos < n && source.charCodeAt(pos) !== 10) pos++;
      pendingAnn = { isGlobal: !wsFound, text: source.slice(start, pos) };
      wsFound = false;
    } else if (c === 10) {
      if (pendingAnn) {
        out.push({ kind: "ann", isGlobal: pendingAnn.isGlobal, text: pendingAnn.text, line });
        pendingAnn = null;
      }
      out.push({ kind: "nl", text: "\n", line });
      line++;
      pos++;
      wsFound = false;
    } else if (c === 32 || c === 9 || c === 13) {
      pos++;
      while (pos < n) {
        const sc = source.charCodeAt(pos);
        if (sc === 32 || sc === 9 || sc === 13) pos++;
        else break;
      }
      wsFound = true;
    } else if (isAlpha(c)) {
      const start = pos++;
      while (pos < n && isWordCont(source.charCodeAt(pos))) pos++;
      out.push({ kind: "word", text: source.slice(start, pos), line });
      wsFound = false;
    } else if (c === 46) {
      const start = pos++;
      while (pos < n && isLabelCont(source.charCodeAt(pos))) pos++;
      out.push({ kind: "localLabel", text: source.slice(start, pos), line });
      wsFound = false;
    } else if (c === 95) {
      const start = pos++;
      while (pos < n && isLabelCont(source.charCodeAt(pos))) pos++;
      out.push({ kind: "label", text: source.slice(start, pos), line });
      wsFound = false;
    } else if (c === 48 && c1 === 120 && pos + 2 < n && isHexDigit(source.charCodeAt(pos + 2))) {
      pos += 2;
      let acc = 0n;
      while (pos < n && isHexDigit(source.charCodeAt(pos))) {
        acc = BigInt.asIntN(64, acc * 16n + BigInt(hexVal(source.charCodeAt(pos++))));
      }
      out.push({ kind: "int", value: acc, text: acc.toString(), line });
      wsFound = false;
    } else if (c === 48 && isOctDigit(c1)) {
      pos++;
      let acc = 0n;
      while (pos < n && isOctDigit(source.charCodeAt(pos))) {
        acc = BigInt.asIntN(64, acc * 8n + BigInt(source.charCodeAt(pos++) - 48));
      }
      out.push({ kind: "int", value: acc, text: acc.toString(), line });
      wsFound = false;
    } else if (isDigit(c)) {
      let acc = 0n;
      while (pos < n && isDigit(source.charCodeAt(pos))) {
        acc = BigInt.asIntN(64, acc * 10n + BigInt(source.charCodeAt(pos++) - 48));
      }
      out.push({ kind: "int", value: acc, text: acc.toString(), line });
      wsFound = false;
    } else if (c === 58 && c1 === 58) {
      out.push({ kind: "punct", text: "::", line });
      pos += 2;
      wsFound = false;
    } else if (c === 34) {
      const start = pos++;
      while (pos < n && source.charCodeAt(pos) !== 10) {
        if (source.charCodeAt(pos) === 34) { pos++; break; }
        pos++;
      }
      out.push({ kind: "str", text: source.slice(start, pos), line });
      wsFound = false;
    } else {
      out.push({ kind: "punct", text: source[pos], line });
      pos++;
      wsFound = false;
    }
  }
  out.push({ kind: "eof", text: "", line });
  return out;
}

const isIdentTok = (t) => t.kind === "word" && !isKeywordName(t.text);
const isRegTok = (t) => t.kind === "word" && isRegisterName(t.text);
const isVarTok = (t) => isIdentTok(t) || isRegTok(t);
const isInstrTok = (t) => t.kind === "word" && isInstructionName(t.text);

function parseFile(source, files) {
  const toks = lexAsm(source);
  let pos = 0;

  const peek = () => toks[pos] || { kind: "eof", text: "", line: 0 };
  const skipNl = () => { while (peek().kind === "nl") pos++; };

  function parsePredAtom() {
    const t = peek();
    if (t.text === "not") { pos++; return { tag: "pNot", child: parsePredAtom() }; }
    if (t.text === "(") { pos++; skipNl(); const r = parsePred(); pos++; return r; }
    if (t.text === "true") { pos++; return { tag: "pTrue" }; }
    if (t.text === "false") { pos++; return { tag: "pFalse" }; }
    pos++;
    return { tag: "pSetting", name: t.text };
  }

  function parsePredAnd() {
    let r = parsePredAtom();
    while (peek().text === "and") { pos++; skipNl(); r = { tag: "pAnd", left: r, right: parsePredAtom() }; }
    return r;
  }

  function parsePred() {
    let r = parsePredAnd();
    while (peek().text === "or") { pos++; skipNl(); r = { tag: "pOr", left: r, right: parsePredAnd() }; }
    return r;
  }

  function parseVariable() {
    const t = peek();
    pos++;
    if (isFpr(t.text)) return { tag: "fpReg", name: t.text };
    if (isGpr(t.text)) return { tag: "reg", name: t.text };
    return { tag: "varRef", name: t.text };
  }

  function parseColonColon() {
    skipNl();
    const names = [peek().text];
    pos++;
    while (peek().text === "::") {
      pos++;
      names.push(peek().text);
      pos++;
    }
    return names;
  }

  function parseTextInParens() {
    pos++; // skip '('
    let depth = 0;
    const parts = [];
    while (peek().kind !== "eof" && (peek().text !== ")" || depth > 0)) {
      const s = peek().text;
      if (s === "(") depth++;
      else if (s === ")") depth--;
      parts.push(s);
      pos++;
    }
    pos++; // skip ')'
    return parts.join("");
  }

  function parseAddress(offset) {
    pos++; // '['
    if (peek().text === "]") { pos++; return { tag: "absAddr", address: offset }; }
    const a = parseVariable();
    if (peek().text === "]") { pos++; return { tag: "addr", base: a, offset }; }
    pos++; // ','
    const b = parseVariable();
    if (peek().text === "]") { pos++; return { tag: "baseIndex", base: a, index: b, scale: 1, offset }; }
    pos++; // ','
    const sc = Number(peek().value);
    pos += 2; // scale + ']'
    return { tag: "baseIndex", base: a, index: b, scale: sc, offset };
  }

  function parseExprAtom() {
    skipNl();
    const t = peek();
    if (t.text === "-") { pos++; return { tag: "negImm", child: parseExprAtom() }; }
    if (t.text === "~") { pos++; return { tag: "bitnotImm", child: parseExprAtom() }; }
    if (t.text === "(") { pos++; const e = parseExpr(); pos++; return e; }
    if (t.kind === "int") { pos++; return { tag: "imm", value: t.value }; }
    if (t.kind === "str") { pos++; return { tag: "strLit", value: t.text.slice(1, -1) }; }
    if (isIdentTok(t)) {
      const names = parseColonColon();
      if (names.length > 1) {
        return { tag: "structOffset", structName: names.slice(0, -1).join("::"), fieldName: names[names.length - 1] };
      }
      return { tag: "varRef", name: names[0] };
    }
    if (isRegTok(t)) return parseVariable();
    if (t.text === "sizeof") { pos++; return { tag: "sizeOf", structName: parseColonColon().join("::") }; }
    if (t.text === "constexpr") {
      pos++;
      skipNl();
      const val = peek().text === "(" ? parseTextInParens() : parseColonColon().join("::");
      return { tag: "constExpr", value: val };
    }
    if (t.kind === "label") { pos++; return { tag: "labelRef", name: t.text }; }
    if (t.kind === "localLabel") { pos++; return { tag: "localLabelRef", name: t.text }; }
    pos++;
    return { tag: "imm", value: 0n };
  }

  function parseExprMul() {
    skipNl();
    let r = parseExprAtom();
    while (peek().text === "*") { pos++; r = { tag: "mulImm", left: r, right: parseExprAtom() }; }
    return r;
  }

  function parseExprAdd() {
    skipNl();
    let r = parseExprMul();
    while (peek().text === "+" || peek().text === "-") {
      const isAdd = peek().text === "+";
      pos++;
      r = { tag: isAdd ? "addImm" : "subImm", left: r, right: parseExprMul() };
    }
    return r;
  }

  function parseExprAnd() {
    skipNl();
    let r = parseExprAdd();
    while (peek().text === "&") { pos++; r = { tag: "andImm", left: r, right: parseExprAdd() }; }
    return r;
  }

  function parseExpr() {
    skipNl();
    let r = parseExprAnd();
    while (peek().text === "|" || peek().text === "^") {
      const isOr = peek().text === "|";
      pos++;
      r = { tag: isOr ? "orImm" : "xorImm", left: r, right: parseExprAnd() };
    }
    return r;
  }

  function couldBeExpr(t) {
    return t.text === "-" || t.text === "~" || t.text === "constexpr" || t.text === "sizeof"
      || t.text === "(" || t.kind === "int" || t.kind === "str" || isVarTok(t);
  }

  function parseOperand() {
    skipNl();
    const t = peek();
    if (couldBeExpr(t)) {
      const e = parseExpr();
      if (peek().text === "[") return parseAddress(e);
      return e;
    }
    if (t.text === "[") return parseAddress({ tag: "imm", value: 0n });
    if (t.kind === "label") { pos++; return { tag: "labelRef", name: t.text }; }
    if (t.kind === "localLabel") { pos++; return { tag: "localLabelRef", name: t.text }; }
    pos++;
    return { tag: "imm", value: 0n };
  }

  function parseMacroVars() {
    skipNl();
    pos++; // '('
    const vars = [];
    while (true) {
      skipNl();
      if (peek().text === ")" || peek().kind === "eof") { pos++; break; }
      vars.push(peek().text);
      pos++;
      skipNl();
      if (peek().text === ")") { pos++; break; }
      pos++; // ','
    }
    return vars;
  }

  function isSeqStop(t, stopMode) {
    return t.kind === "eof"
      || (stopMode === 1 && (t.text === "else" || t.text === "end" || t.text === "elsif"))
      || (stopMode === 2 && t.text === "end");
  }

  function parseSequence(stopMode) {
    const items = [];
    while (!isSeqStop(peek(), stopMode)) {
      const t = peek();
      if (t.kind === "nl") {
        pos++;
      } else if (t.kind === "ann") {
        items.push({
          tag: "instr",
          opcode: t.isGlobal ? "globalAnnotation" : "localAnnotation",
          operands: [],
          annotation: t.text,
        });
        pos += 2;
      } else if (t.kind === "label") {
        items.push({ tag: "labelDef", name: t.text });
        pos += 2; // label + ':'
      } else if (t.kind === "localLabel") {
        items.push({ tag: "localLabelDef", name: t.text });
        pos += 2;
      } else if (t.text === "const") {
        pos++;
        const name = peek().text;
        pos += 2; // name + '='
        items.push({ tag: "constDecl", name, value: parseOperand() });
      } else if (t.text === "error") {
        items.push({ tag: "errorNode" });
        pos++;
      } else if (t.text === "if") {
        pos++;
        skipNl();
        let pred = parsePred();
        if (peek().text === "then" || peek().kind === "nl") pos++;
        skipNl();
        const root = { tag: "ifThenElse", pred, thenBody: parseSequence(1), elseBody: [{ tag: "skip" }] };
        let cur = root;
        while (peek().text === "elsif") {
          pos++;
          skipNl();
          pred = parsePred();
          if (peek().text === "then" || peek().kind === "nl") pos++;
          skipNl();
          const nextIf = { tag: "ifThenElse", pred, thenBody: parseSequence(1), elseBody: [{ tag: "skip" }] };
          cur.elseBody = [nextIf];
          cur = nextIf;
        }
        if (peek().text === "else") {
          pos++;
          cur.elseBody = parseSequence(2);
          pos++; // 'end'
        } else {
          pos++; // 'end'
        }
        items.push(root);
      } else if (t.text === "macro") {
        pos++;
        skipNl();
        const name = peek().text;
        pos++;
        const params = parseMacroVars();
        const body = parseSequence(2);
        pos++; // 'end'
        items.push({ tag: "macroDef", name, params, body });
      } else if (t.text === "global") {
        pos++;
        skipNl();
        items.push({ tag: "globalDecl", name: peek().text });
        pos++;
      } else if (t.text === "include") {
        pos++;
        const modName = peek().text;
        pos++;
        const src = files.get(modName + ".asm");
        items.push({ tag: "seq", items: src ? parseFile(src, files) : [] });
      } else if (isInstrTok(t)) {
        const opcode = t.text;
        pos++;
        if (isSeqStop(peek(), stopMode)) {
          items.push({ tag: "instr", opcode, operands: [], annotation: null });
          break;
        } else if (peek().kind === "ann") {
          items.push({ tag: "instr", opcode, operands: [], annotation: peek().text });
          pos += 2;
        } else if (peek().kind === "nl") {
          items.push({ tag: "instr", opcode, operands: [], annotation: null });
          pos++;
        } else {
          const ops = [];
          let ann = null;
          while (true) {
            ops.push(parseOperand());
            if (isSeqStop(peek(), stopMode)) break;
            if (peek().text === ",") { pos++; continue; }
            if (peek().kind === "ann") { ann = peek().text; pos += 2; break; }
            if (peek().kind === "nl") { pos++; break; }
            break;
          }
          items.push({ tag: "instr", opcode, operands: ops, annotation: ann });
        }
      } else if (isIdentTok(t) && toks[pos + 1] && toks[pos + 1].text === "(") {
        const name = t.text;
        pos += 2; // name + '('
        const ops = [];
        skipNl();
        if (peek().text === ")") {
          pos++;
        } else {
          while (true) {
            skipNl();
            if (peek().text === "macro") {
              pos++;
              const params = parseMacroVars();
              const body = parseSequence(2);
              pos++; // 'end'
              ops.push({ tag: "macroLambda", params, body });
            } else {
              ops.push(parseOperand());
            }
            skipNl();
            if (peek().text === ")") { pos++; break; }
            pos++; // ','
          }
        }
        let ann = null;
        if (peek().kind === "ann") { ann = peek().text; pos += 2; }
        items.push({ tag: "macroCall", name, operands: ops, annotation: ann });
      } else {
        pos++;
      }
    }
    return items;
  }

  return parseSequence(0);
}

// ---- Canonical AST Dumper ----

function dumpPred(p) {
  switch (p.tag) {
    case "pTrue": return "true";
    case "pFalse": return "false";
    case "pSetting": return p.name;
    case "pAnd": return "(" + dumpPred(p.left) + " and " + dumpPred(p.right) + ")";
    case "pOr": return "(" + dumpPred(p.left) + " or " + dumpPred(p.right) + ")";
    case "pNot": return "(not" + dumpPred(p.child) + ")";
  }
}

function dumpOp(op) {
  switch (op.tag) {
    case "imm": return op.value.toString();
    case "strLit": return "\"" + op.value + "\"";
    case "reg":
    case "fpReg":
    case "varRef":
    case "labelRef":
    case "localLabelRef": return op.name;
    case "structOffset": return op.structName + "::" + op.fieldName;
    case "sizeOf": return "sizeof " + op.structName;
    case "constExpr": return "constexpr (" + op.value + ")";
    case "addImm": return "(" + dumpOp(op.left) + " + " + dumpOp(op.right) + ")";
    case "subImm": return "(" + dumpOp(op.left) + " - " + dumpOp(op.right) + ")";
    case "mulImm": return "(" + dumpOp(op.left) + " * " + dumpOp(op.right) + ")";
    case "andImm": return "(" + dumpOp(op.left) + " & " + dumpOp(op.right) + ")";
    case "orImm": return "(" + dumpOp(op.left) + " | " + dumpOp(op.right) + ")";
    case "xorImm": return "(" + dumpOp(op.left) + " ^ " + dumpOp(op.right) + ")";
    case "negImm": return "(-" + dumpOp(op.child) + ")";
    case "bitnotImm": return "(~" + dumpOp(op.child) + ")";
    case "addr": return dumpOp(op.offset) + "[" + dumpOp(op.base) + "]";
    case "baseIndex": return dumpOp(op.offset) + "[" + dumpOp(op.base) + ", " + dumpOp(op.index) + ", " + op.scale + "]";
    case "absAddr": return dumpOp(op.address) + "[]";
    case "macroLambda": return "macro (" + op.params.join(", ") + ")\n" + dumpSeq(op.body) + "\nend";
  }
}

function dumpNode(n) {
  switch (n.tag) {
    case "constDecl": return "const " + n.name + " = " + dumpOp(n.value);
    case "errorNode": return "    error";
    case "skip": return "    skip";
    case "ifThenElse": return "if " + dumpPred(n.pred) + "\n" + dumpSeq(n.thenBody) + "\nelse\n" + dumpSeq(n.elseBody) + "\nend";
    case "macroDef": return "macro " + n.name + "(" + n.params.join(", ") + ")\n" + dumpSeq(n.body) + "\nend";
    case "macroCall": return "    " + n.name + "(" + n.operands.map(dumpOp).join(", ") + ")";
    case "instr": return "    " + n.opcode + " " + n.operands.map(dumpOp).join(", ");
    case "labelDef":
    case "localLabelDef": return n.name + ":";
    case "globalDecl": return "global " + n.name;
    case "seq": return dumpSeq(n.items);
  }
}

function dumpSeq(nodes) {
  return nodes.map(dumpNode).join("\n");
}

// ---- AST Lowering & Platform Resolution Pass ----

function hashStr(s, h) {
  for (let i = 0; i < s.length; i++) {
    h = (Math.imul(h, 31) + s.charCodeAt(i)) & 0x7fffffff;
  }
  return h;
}

function evalPred(settings, p) {
  switch (p.tag) {
    case "pTrue": return true;
    case "pFalse": return false;
    case "pSetting": return settings.has(p.name);
    case "pAnd": return evalPred(settings, p.left) && evalPred(settings, p.right);
    case "pOr": return evalPred(settings, p.left) || evalPred(settings, p.right);
    case "pNot": return !evalPred(settings, p.child);
  }
}

function resolveOp(env, op, depth) {
  if (depth > 8) return op;
  switch (op.tag) {
    case "varRef": {
      const bound = env.consts.get(op.name);
      return bound ? resolveOp(env, bound, depth + 1) : op;
    }
    case "addImm":
    case "subImm":
    case "mulImm":
    case "andImm":
    case "orImm":
    case "xorImm": {
      const l = resolveOp(env, op.left, depth);
      const r = resolveOp(env, op.right, depth);
      if (l.tag === "imm" && r.tag === "imm") {
        let v;
        if (op.tag === "addImm") v = BigInt.asIntN(64, l.value + r.value);
        else if (op.tag === "subImm") v = BigInt.asIntN(64, l.value - r.value);
        else if (op.tag === "mulImm") v = BigInt.asIntN(64, l.value * r.value);
        else if (op.tag === "andImm") v = BigInt.asIntN(64, l.value & r.value);
        else if (op.tag === "orImm") v = BigInt.asIntN(64, l.value | r.value);
        else v = BigInt.asIntN(64, l.value ^ r.value);
        return { tag: "imm", value: v };
      }
      return { tag: op.tag, left: l, right: r };
    }
    case "negImm": {
      const c = resolveOp(env, op.child, depth);
      return c.tag === "imm" ? { tag: "imm", value: BigInt.asIntN(64, -c.value) } : { tag: "negImm", child: c };
    }
    case "bitnotImm": {
      const c = resolveOp(env, op.child, depth);
      return c.tag === "imm" ? { tag: "imm", value: BigInt.asIntN(64, ~c.value) } : { tag: "bitnotImm", child: c };
    }
    case "addr":
      return { tag: "addr", base: resolveOp(env, op.base, depth), offset: resolveOp(env, op.offset, depth) };
    case "baseIndex":
      return { tag: "baseIndex", base: resolveOp(env, op.base, depth), index: resolveOp(env, op.index, depth), scale: op.scale, offset: resolveOp(env, op.offset, depth) };
    case "absAddr":
      return { tag: "absAddr", address: resolveOp(env, op.address, depth) };
    default:
      return op;
  }
}

function tallyOp(st, op) {
  switch (op.tag) {
    case "imm":
      st.constFolded++;
      st.hash = (Math.imul(st.hash, 31) + Number(op.value & 0xffffn)) & 0x7fffffff;
      break;
    case "structOffset":
      st.structCount++;
      st.hash = hashStr(op.fieldName, hashStr(op.structName, st.hash));
      break;
    case "addr":
      tallyOp(st, op.base);
      tallyOp(st, op.offset);
      st.addrCount++;
      break;
    case "baseIndex":
      tallyOp(st, op.base);
      tallyOp(st, op.index);
      tallyOp(st, op.offset);
      st.addrCount++;
      st.hash = (Math.imul(st.hash, 31) + op.scale) & 0x7fffffff;
      break;
    case "absAddr":
      tallyOp(st, op.address);
      st.addrCount++;
      break;
    case "addImm":
    case "subImm":
    case "mulImm":
    case "andImm":
    case "orImm":
    case "xorImm":
      tallyOp(st, op.left);
      tallyOp(st, op.right);
      break;
    case "negImm":
    case "bitnotImm":
      tallyOp(st, op.child);
      break;
    case "reg":
    case "fpReg":
    case "labelRef":
    case "localLabelRef":
      st.hash = hashStr(op.name, st.hash);
      break;
  }
}

function lowerNodes(nodes, env, st, depth) {
  for (const node of nodes) {
    switch (node.tag) {
      case "constDecl": {
        const resolved = resolveOp(env, node.value, 0);
        env.consts.set(node.name, resolved);
        tallyOp(st, resolved);
        break;
      }
      case "ifThenElse":
        lowerNodes(evalPred(env.settings, node.pred) ? node.thenBody : node.elseBody, env, st, depth);
        break;
      case "macroDef":
        env.macros.set(node.name, { params: node.params, body: node.body });
        break;
      case "macroCall": {
        if (depth >= 6) break;
        const def = env.macros.get(node.name);
        const resolvedArgs = node.operands.map((o) => resolveOp(env, o, 0));
        if (!def) {
          for (const o of resolvedArgs) tallyOp(st, o);
          st.instrCount++;
          st.hash = hashStr(node.name, st.hash);
        } else {
          const callEnv = {
            settings: env.settings,
            consts: new Map(env.consts),
            macros: new Map(env.macros),
          };
          for (let i = 0; i < def.params.length && i < resolvedArgs.length; i++) {
            const arg = resolvedArgs[i];
            if (arg.tag === "macroLambda") {
              callEnv.macros.set(def.params[i], { params: arg.params, body: arg.body });
            } else {
              callEnv.consts.set(def.params[i], arg);
            }
          }
          lowerNodes(def.body, callEnv, st, depth + 1);
        }
        break;
      }
      case "instr": {
        for (const o of node.operands) tallyOp(st, resolveOp(env, o, 0));
        st.instrCount++;
        if (isBranchOp(node.opcode)) st.branchCount++;
        if (!hasFallThroughOp(node.opcode)) st.termCount++;
        st.hash = hashStr(node.opcode, st.hash);
        break;
      }
      case "labelDef":
      case "localLabelDef":
      case "globalDecl":
        st.labelCount++;
        st.hash = hashStr(node.name, st.hash);
        break;
      case "seq":
        lowerNodes(node.items, env, st, depth);
        break;
    }
  }
}

const initBytecodesAsm = [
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
].join("\n");

const lowLevelInterpreterAsm = [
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
].join("\n");

const asmFiles = new Map([
  ["LowLevelInterpreter.asm", lowLevelInterpreterAsm],
  ["InitBytecodes.asm", initBytecodesAsm],
]);

const x64Settings = new Set(["JSVALUE64", "X86_64", "ASSERT_ENABLED"]);
const arm64Settings = new Set(["JSVALUE64", "ARM64", "ASSERT_ENABLED"]);

function freshStats() {
  return { instrCount: 0, branchCount: 0, termCount: 0, addrCount: 0, structCount: 0, labelCount: 0, constFolded: 0, hash: 0 };
}

let dumpLines = 0;
let dumpHash = 0;
let instrTotal = 0;
let branchTotal = 0;
let addrTotal = 0;
let structTotal = 0;
let foldTotal = 0;
let lowerHash = 0;

for (let i = 0; i < 120; i++) {
  const ast = parseFile(lowLevelInterpreterAsm, asmFiles);
  const dumped = dumpSeq(ast);
  dumpLines += dumped.split("\n").length;
  const dh = hashStr(dumped, 0);
  dumpHash = (Math.imul(dumpHash, 131) + dh) & 0x7fffffff;

  const sX64 = freshStats();
  lowerNodes(ast, { settings: x64Settings, consts: new Map(), macros: new Map() }, sX64, 0);

  const sArm64 = freshStats();
  lowerNodes(ast, { settings: arm64Settings, consts: new Map(), macros: new Map() }, sArm64, 0);

  instrTotal += sX64.instrCount + sArm64.instrCount;
  branchTotal += sX64.branchCount + sArm64.branchCount;
  addrTotal += sX64.addrCount + sArm64.addrCount;
  structTotal += sX64.structCount + sArm64.structCount;
  foldTotal += sX64.constFolded + sArm64.constFolded;
  lowerHash = (Math.imul((Math.imul(lowerHash, 131) + sX64.hash), 31) + sArm64.hash) & 0x7fffffff;
}

console.log(`${dumpLines} ${dumpHash} ${instrTotal} ${branchTotal} ${addrTotal} ${structTotal} ${foldTotal} ${lowerHash}`);
