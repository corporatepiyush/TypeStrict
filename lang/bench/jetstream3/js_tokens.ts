// js-tokens: stateful JavaScript & JSX lexer/tokenizer (JetStream 3.0 / generators/js-tokens.js).
// Faithful port of Simon Lydell's js-tokens state machine:
// - mode stack (JS, JSNonExpressionParen, InterpolationInTemplate, InterpolationInJSX, JSXTag, JSXTagEnd, JSXChildren)
// - brace expression/statement tracking stack & parenNesting counter
// - regex vs division disambiguation via lastSignificantToken & postfixIncDec
// - template literals with nested ${...} interpolations
// - identifiers, private identifiers, keywords, numeric literals (hex/oct/bin/BigInt/float/exp/separators)
// - single/double strings, multi-line & single-line comments (with ASI newline tracking), punctuators, JSX.

type Mode =
  | { tag: "JS" }
  | { tag: "JSNonExpressionParen"; nesting: Int }
  | { tag: "InterpolationInTemplate"; nesting: Int }
  | { tag: "InterpolationInJSX"; nesting: Int }
  | { tag: "JSXTag" }
  | { tag: "JSXTagEnd" }
  | { tag: "JSXChildren" };

// Token type IDs matching js-tokens.js token types:
const TOK_REGEX: Int = 1;
const TOK_PUNCTUATOR: Int = 2;
const TOK_PRIVATE_IDENT: Int = 3;
const TOK_IDENT: Int = 4;
const TOK_STRING: Int = 5;
const TOK_NUMBER: Int = 6;
const TOK_NO_SUB_TEMPLATE: Int = 7;
const TOK_TEMPLATE_HEAD: Int = 8;
const TOK_TEMPLATE_MIDDLE: Int = 9;
const TOK_TEMPLATE_TAIL: Int = 10;
const TOK_JSX_PUNCTUATOR: Int = 11;
const TOK_JSX_IDENT: Int = 12;
const TOK_JSX_STRING: Int = 13;
const TOK_JSX_TEXT: Int = 14;
const TOK_WHITESPACE: Int = 15;
const TOK_LINE_TERM: Int = 16;
const TOK_MULTI_COMMENT: Int = 17;
const TOK_SINGLE_COMMENT: Int = 18;
const TOK_INVALID: Int = 19;
const TOK_JSX_INVALID: Int = 20;

type LexState = {
  pos: Int;
  lastSig: string;
  stack: List<Mode>;
  braces: List<boolean>;
  parenNesting: Int;
  postfixIncDec: boolean;
  count: Int;
  regexCount: Int;
  templateCount: Int;
  jsxCount: Int;
  commentCount: Int;
  checksum: Int;
};

// ---- ASCII byte classification helpers ----

const byteAt = (src: Bytes, i: Int): Int => src.at(i).orElse(-1);

const isDigit = (c: Int): boolean => c >= 48 && c <= 57;
const isHexDigit = (c: Int): boolean =>
  (c >= 48 && c <= 57) || (c >= 65 && c <= 70) || (c >= 97 && c <= 102);
const isOctDigit = (c: Int): boolean => c >= 48 && c <= 55;
const isBinDigit = (c: Int): boolean => c === 48 || c === 49;
const isAsciiAlpha = (c: Int): boolean => (c >= 65 && c <= 90) || (c >= 97 && c <= 122);
const isIdentStartChar = (c: Int): boolean => isAsciiAlpha(c) || c === 36 || c === 95; // $ _
const isIdentContinueChar = (c: Int): boolean => isIdentStartChar(c) || isDigit(c);
const isJsxIdentContinueChar = (c: Int): boolean => isIdentContinueChar(c) || c === 45; // -
const isLineTerm = (c: Int): boolean => c === 10 || c === 13;
const isSpaceChar = (c: Int): boolean => c === 32 || c === 9 || c === 11 || c === 12;

const sliceStr = (src: Bytes, from: Int, to: Int): string => src.slice(from, to).text().orElse("");

// ---- Grammar context predicates (exact match to js-tokens.js) ----

const isExprPreChar = (c: Int): boolean =>
  c === 123 || c === 125 || c === 40 || c === 91 || c === 44 || c === 59 ||
  c === 60 || c === 62 || c === 61 || c === 42 || c === 37 || c === 38 ||
  c === 124 || c === 94 || c === 33 || c === 126 || c === 63 || c === 58;

const isTokensPrecedingExpression = (tok: string): boolean => {
  const b = utf8(tok);
  const n = b.length();
  return n === 0
    || tok === "/" || tok === "+" || tok === "-" || tok === "..."
    || tok === "?InterpolationInJSX"
    || tok === "?InterpolationInTemplate"
    || tok === "?NoLineTerminatorHere"
    || tok === "?NonExpressionParenEnd"
    || tok === "?UnaryIncDec"
    || isExprPreChar(byteAt(b, n - 1));
};

const isTokensNotPrecedingObjectLiteral = (tok: string): boolean =>
  tok === "" || tok === "=>" || tok === ";" || tok === "]" || tok === ")"
  || tok === "{" || tok === "}" || tok === "else"
  || tok === "?NoLineTerminatorHere" || tok === "?NonExpressionParenEnd";

const isKeywordsWithExpressionAfter = (tok: string): boolean =>
  tok === "await" || tok === "case" || tok === "default" || tok === "delete"
  || tok === "do" || tok === "else" || tok === "instanceof" || tok === "new"
  || tok === "return" || tok === "throw" || tok === "typeof" || tok === "void"
  || tok === "yield";

const isKeywordsWithNoLineTerminatorAfter = (tok: string): boolean =>
  tok === "return" || tok === "throw" || tok === "yield";

const isNonExpressionParenKeyword = (tok: string): boolean =>
  tok === "for" || tok === "if" || tok === "while" || tok === "with";

const isJsxMode = (m: Mode): boolean => match(m, {
  JSXTag: () => true,
  JSXTagEnd: () => true,
  JSXChildren: () => true,
  _: () => false,
});

// ---- Rolling checksum update ----

const recordToken = (
  st: LexState,
  tokType: Int,
  from: Int,
  to: Int,
  src: Bytes,
  closed: boolean,
  nextLastSig: string,
  nextStack: List<Mode>,
  nextBraces: List<boolean>,
  nextParen: Int,
  nextPostfix: boolean,
): LexState => {
  const len = to - from;
  const first = byteAt(src, from);
  const last = byteAt(src, to - 1);
  const cFlag = closed ? 1 : 0;
  const h = st.checksum
    .mulWrapping(31)
    .addWrapping(tokType * 131 + len * 17 + first * 7 + last * 3 + cFlag)
    .and(0x7fffffff);
  return {
    pos: to,
    lastSig: nextLastSig,
    stack: nextStack,
    braces: nextBraces,
    parenNesting: nextParen,
    postfixIncDec: nextPostfix,
    count: st.count + 1,
    regexCount: tokType === TOK_REGEX ? st.regexCount + 1 : st.regexCount,
    templateCount: (tokType >= TOK_NO_SUB_TEMPLATE && tokType <= TOK_TEMPLATE_TAIL) ? st.templateCount + 1 : st.templateCount,
    jsxCount: (tokType >= TOK_JSX_PUNCTUATOR && tokType <= TOK_JSX_TEXT) || tokType === TOK_JSX_INVALID ? st.jsxCount + 1 : st.jsxCount,
    commentCount: (tokType === TOK_MULTI_COMMENT || tokType === TOK_SINGLE_COMMENT) ? st.commentCount + 1 : st.commentCount,
    checksum: h,
  };
};

// ---- Token scanners ----

// RegularExpressionLiteral: /(?![*\/])(?:\[(?:(?![\]\\]).|\\.)*\]|(?![\/\\]).|\\.)*(\/flags|\\)?
const scanRegexFlags = (src: Bytes, i: Int, n: Int): Int =>
  i < n && isIdentContinueChar(byteAt(src, i)) ? scanRegexFlags(src, i + 1, n) : i;

// Try scanning [...] character class inside regex; returns -1 if unclosed before line term / EOF
const scanRegexClass = (src: Bytes, i: Int, n: Int): Int => {
  const c = byteAt(src, i);
  return i >= n || isLineTerm(c) ? -1
    : c === 93 ? i + 1 // ']'
    : c === 92 // '\\'
      ? (i + 1 < n && !isLineTerm(byteAt(src, i + 1)) ? scanRegexClass(src, i + 2, n) : -1)
    : scanRegexClass(src, i + 1, n);
};

const scanRegexBody = (src: Bytes, i: Int, n: Int): { end: Int; closed: boolean } => {
  const c = byteAt(src, i);
  return i >= n || isLineTerm(c)
    ? { end: i, closed: false }
    : c === 47 // '/'
      ? { end: scanRegexFlags(src, i + 1, n), closed: true }
    : c === 92 // '\\'
      ? (i + 1 < n && !isLineTerm(byteAt(src, i + 1))
          ? scanRegexBody(src, i + 2, n)
          : { end: i + 1, closed: false })
    : c === 91 // '['
      ? scanRegexClassStep(src, i, n, scanRegexClass(src, i + 1, n))
    : scanRegexBody(src, i + 1, n);
};

const scanRegexClassStep = (src: Bytes, i: Int, n: Int, clsEnd: Int): { end: Int; closed: boolean } =>
  clsEnd >= 0 ? scanRegexBody(src, clsEnd, n) : scanRegexBody(src, i + 1, n);

const matchRegex = (src: Bytes, pos: Int, n: Int): Option<{ end: Int; closed: boolean }> => {
  const c0 = byteAt(src, pos);
  const c1 = byteAt(src, pos + 1);
  return c0 === 47 && c1 !== 42 && c1 !== 47
    ? some(scanRegexBody(src, pos + 1, n))
    : none();
};

// Punctuator scanner (exact longest match of js-tokens Punctuator regex)
const matchPunctuator = (src: Bytes, pos: Int, n: Int): Int => {
  const c0 = byteAt(src, pos);
  const c1 = pos + 1 < n ? byteAt(src, pos + 1) : -1;
  const c2 = pos + 2 < n ? byteAt(src, pos + 2) : -1;
  const c3 = pos + 3 < n ? byteAt(src, pos + 3) : -1;
  return c0 === 45 // '-'
    ? (c1 === 45 || c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 43 // '+'
    ? (c1 === 43 || c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 61 // '='
    ? (c1 === 62 ? pos + 2 : c1 === 61 ? (c2 === 61 ? pos + 3 : pos + 2) : pos + 1)
    : c0 === 46 // '.'
    ? (c1 === 46 && c2 === 46 ? pos + 3 : isDigit(c1) ? -1 : pos + 1)
    : c0 === 63 // '?'
    ? (c1 === 46 && !isDigit(c2) ? pos + 2
       : c1 === 63 ? (c2 === 61 ? pos + 3 : pos + 2)
       : pos + 1)
    : c0 === 38 // '&'
    ? (c1 === 38 ? (c2 === 61 ? pos + 3 : pos + 2) : c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 124 // '|'
    ? (c1 === 124 ? (c2 === 61 ? pos + 3 : pos + 2) : c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 42 // '*'
    ? (c1 === 42 ? (c2 === 61 ? pos + 3 : pos + 2) : c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 60 // '<'
    ? (c1 === 60 ? (c2 === 61 ? pos + 3 : pos + 2) : c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 62 // '>'
    ? (c1 === 62 ? (c2 === 62 ? (c3 === 61 ? pos + 4 : pos + 3) : c2 === 61 ? pos + 3 : pos + 2)
       : c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 33 // '!'
    ? (c1 === 61 ? (c2 === 61 ? pos + 3 : pos + 2) : pos + 1)
    : c0 === 37 || c0 === 94 // '%', '^'
    ? (c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 47 // '/' (not followed by '/' or '*')
    ? (c1 === 47 || c1 === 42 ? -1 : c1 === 61 ? pos + 2 : pos + 1)
    : c0 === 126 || c0 === 44 || c0 === 58 || c0 === 59 || c0 === 91 || c0 === 93 ||
      c0 === 40 || c0 === 41 || c0 === 123 || c0 === 125
    ? pos + 1
    : -1;
};

// Unicode escape inside identifier: \uXXXX or \u{H+}
const scanHexRun = (src: Bytes, i: Int, n: Int): Int =>
  i < n && isHexDigit(byteAt(src, i)) ? scanHexRun(src, i + 1, n) : i;

const matchUnicodeEscape = (src: Bytes, pos: Int, n: Int): Int => {
  return byteAt(src, pos) === 92 && byteAt(src, pos + 1) === 117 // '\u'
    ? (byteAt(src, pos + 2) === 123 // '{'
        ? matchBracedUnicodeEscape(src, pos + 3, n)
        : (pos + 5 < n && isHexDigit(byteAt(src, pos + 2)) && isHexDigit(byteAt(src, pos + 3))
           && isHexDigit(byteAt(src, pos + 4)) && isHexDigit(byteAt(src, pos + 5))
            ? pos + 6 : -1))
    : -1;
};

const matchBracedUnicodeEscape = (src: Bytes, start: Int, n: Int): Int => {
  const end = scanHexRun(src, start, n);
  return end > start && byteAt(src, end) === 125 ? end + 1 : -1;
};

const scanIdentTail = (src: Bytes, i: Int, n: Int): Int => {
  const c = byteAt(src, i);
  return i >= n ? i
    : isIdentContinueChar(c) ? scanIdentTail(src, i + 1, n)
    : c === 92 ? scanIdentEscapeStep(src, i, n, matchUnicodeEscape(src, i, n))
    : i;
};

const scanIdentEscapeStep = (src: Bytes, i: Int, n: Int, escEnd: Int): Int =>
  escEnd >= 0 ? scanIdentTail(src, escEnd, n) : i;

const matchIdentifier = (src: Bytes, pos: Int, n: Int): { end: Int; isPrivate: boolean } => {
  const isPriv = byteAt(src, pos) === 35; // '#'
  const start = isPriv ? pos + 1 : pos;
  const c = byteAt(src, start);
  return isIdentStartChar(c)
    ? { end: scanIdentTail(src, start + 1, n), isPrivate: isPriv }
    : c === 92
      ? matchIdentStartEscape(src, start, n, isPriv, matchUnicodeEscape(src, start, n))
    : { end: -1, isPrivate: false };
};

const matchIdentStartEscape = (src: Bytes, _start: Int, n: Int, isPriv: boolean, escEnd: Int): { end: Int; isPrivate: boolean } =>
  escEnd >= 0 ? { end: scanIdentTail(src, escEnd, n), isPrivate: isPriv } : { end: -1, isPrivate: false };

// StringLiteral: (['"])(?:(?!\1)[^\\\n\r]|\\(?:\r\n|[^]))*(\1)?
const scanStringBody = (src: Bytes, i: Int, n: Int, quote: Int): { end: Int; closed: boolean } => {
  const c = byteAt(src, i);
  return i >= n || isLineTerm(c)
    ? { end: i, closed: false }
    : c === quote
      ? { end: i + 1, closed: true }
    : c === 92 // '\\'
      ? (i + 1 >= n ? { end: i, closed: false }
         : byteAt(src, i + 1) === 13 && byteAt(src, i + 2) === 10
           ? scanStringBody(src, i + 3, n, quote)
           : scanStringBody(src, i + 2, n, quote))
    : scanStringBody(src, i + 1, n, quote);
};

// NumericLiteral
const scanSepDigits = (src: Bytes, i: Int, n: Int, pred: (c: Int) => boolean): Int =>
  i >= n ? i
  : pred(byteAt(src, i)) ? scanSepDigits(src, i + 1, n, pred)
  : byteAt(src, i) === 95 && i + 1 < n && pred(byteAt(src, i + 1)) ? scanSepDigits(src, i + 2, n, pred)
  : i;

const scanExponent = (src: Bytes, i: Int, n: Int): Int => {
  const c = byteAt(src, i);
  return c === 101 || c === 69 // 'e' | 'E'
    ? scanExponentSign(src, i, i + 1, n)
    : i;
};

const scanExponentSign = (src: Bytes, orig: Int, i: Int, n: Int): Int => {
  const c = byteAt(src, i);
  const start = (c === 43 || c === 45) ? i + 1 : i;
  return start < n && isDigit(byteAt(src, start))
    ? scanSepDigits(src, start + 1, n, isDigit)
    : orig;
};

const scanPlainDigits = (src: Bytes, i: Int, n: Int): Int =>
  i < n && isDigit(byteAt(src, i)) ? scanPlainDigits(src, i + 1, n) : i;

const has8or9 = (src: Bytes, i: Int, end: Int): boolean =>
  i >= end ? false
  : (byteAt(src, i) === 56 || byteAt(src, i) === 57) ? true
  : has8or9(src, i + 1, end);

const scanFracAndExp = (src: Bytes, i: Int, n: Int): Int => {
  const afterDot = byteAt(src, i) === 46
    ? (i + 1 < n && isDigit(byteAt(src, i + 1))
        ? scanSepDigits(src, i + 2, n, isDigit)
        : i + 1)
    : i;
  return scanExponent(src, afterDot, n);
};

const matchZeroPrefixNumber = (src: Bytes, pos: Int, n: Int): Int => {
  const c1 = byteAt(src, pos + 1);
  // 0x / 0X
  return (c1 === 120 || c1 === 88) && pos + 2 < n && isHexDigit(byteAt(src, pos + 2))
    ? maybeBigInt(src, scanSepDigits(src, pos + 3, n, isHexDigit), n)
    // 0o / 0O
    : (c1 === 111 || c1 === 79) && pos + 2 < n && isOctDigit(byteAt(src, pos + 2))
    ? maybeBigInt(src, scanSepDigits(src, pos + 3, n, isOctDigit), n)
    // 0b / 0B
    : (c1 === 98 || c1 === 66) && pos + 2 < n && isBinDigit(byteAt(src, pos + 2))
    ? maybeBigInt(src, scanSepDigits(src, pos + 3, n, isBinDigit), n)
    // 0n
    : c1 === 110 ? pos + 2
    // 0 followed by digits: legacy octal or non-octal decimal
    : isDigit(c1) ? matchZeroDigits(src, pos, n, scanPlainDigits(src, pos + 1, n))
    // 0 (not followed by digit), optional .frac and exp
    : scanFracAndExp(src, pos + 1, n);
};

const maybeBigInt = (src: Bytes, end: Int, n: Int): Int =>
  end < n && byteAt(src, end) === 110 ? end + 1 : end;

const matchZeroDigits = (src: Bytes, pos: Int, n: Int, endDigits: Int): Int =>
  has8or9(src, pos + 1, endDigits) ? scanFracAndExp(src, endDigits, n) : endDigits;

const matchNonZeroDecimal = (src: Bytes, pos: Int, n: Int): Int => {
  const intEnd = scanSepDigits(src, pos + 1, n, isDigit);
  return intEnd < n && byteAt(src, intEnd) === 110
    ? intEnd + 1
    : scanFracAndExp(src, intEnd, n);
};

const matchNumber = (src: Bytes, pos: Int, n: Int): Int => {
  const c0 = byteAt(src, pos);
  return c0 === 48 ? matchZeroPrefixNumber(src, pos, n)
    : (c0 >= 49 && c0 <= 57) ? matchNonZeroDecimal(src, pos, n)
    : c0 === 46 && pos + 1 < n && isDigit(byteAt(src, pos + 1))
      ? scanExponent(src, scanSepDigits(src, pos + 2, n, isDigit), n)
    : -1;
};

// Template: [`}](?:[^`\\$]|\\[^]|\$(?!\{))*(`|\$\{)?
const scanTemplateBody = (src: Bytes, i: Int, n: Int): { end: Int; kind: Int } => {
  // kind: 0 = unclosed, 1 = closed with `, 2 = interpolation ${
  const c = byteAt(src, i);
  return i >= n ? { end: i, kind: 0 }
    : c === 96 ? { end: i + 1, kind: 1 } // '`'
    : c === 36 && byteAt(src, i + 1) === 123 ? { end: i + 2, kind: 2 } // '${'
    : c === 92 ? (i + 1 < n ? scanTemplateBody(src, i + 2, n) : { end: i, kind: 0 })
    : scanTemplateBody(src, i + 1, n);
};

// JSX scanners
const matchJsxPunctuator = (src: Bytes, pos: Int, n: Int): Int => {
  const c = byteAt(src, pos);
  const c1 = pos + 1 < n ? byteAt(src, pos + 1) : -1;
  return c === 60 || c === 62 || c === 46 || c === 58 || c === 61 || c === 123 || c === 125
    ? pos + 1
    : c === 47 && c1 !== 47 && c1 !== 42 ? pos + 1
    : -1;
};

const scanJsxIdent = (src: Bytes, i: Int, n: Int): Int =>
  i < n && isJsxIdentContinueChar(byteAt(src, i)) ? scanJsxIdent(src, i + 1, n) : i;

const scanJsxString = (src: Bytes, i: Int, n: Int, quote: Int): { end: Int; closed: boolean } =>
  i >= n ? { end: i, closed: false }
  : byteAt(src, i) === quote ? { end: i + 1, closed: true }
  : scanJsxString(src, i + 1, n, quote);

const scanJsxText = (src: Bytes, i: Int, n: Int): Int => {
  const c = byteAt(src, i);
  return i < n && c !== 60 && c !== 62 && c !== 123 && c !== 125 ? scanJsxText(src, i + 1, n) : i;
};

// Whitespace & comments
const scanWhiteSpace = (src: Bytes, i: Int, n: Int): Int =>
  i < n && isSpaceChar(byteAt(src, i)) ? scanWhiteSpace(src, i + 1, n) : i;

const scanMultiComment = (src: Bytes, i: Int, n: Int, hasNl: boolean): { end: Int; closed: boolean; hasNl: boolean } => {
  const c = byteAt(src, i);
  return i >= n ? { end: i, closed: false, hasNl: hasNl }
    : c === 42 && byteAt(src, i + 1) === 47 ? { end: i + 2, closed: true, hasNl: hasNl }
    : scanMultiComment(src, i + 1, n, hasNl || isLineTerm(c));
};

const scanSingleComment = (src: Bytes, i: Int, n: Int): Int =>
  i < n && !isLineTerm(byteAt(src, i)) ? scanSingleComment(src, i + 1, n) : i;

// ---- Mode-specific token step ----

const handlePunctuator = (
  src: Bytes,
  n: Int,
  jsx: boolean,
  st: LexState,
  mode: Mode,
  pEnd: Int,
): LexState => {
  const punct = sliceStr(src, st.pos, pEnd);
  return punct === "("
    ? recordToken(
        st, TOK_PUNCTUATOR, st.pos, pEnd, src, true, "(",
        st.lastSig === "?NonExpressionParenKeyword"
          ? st.stack.append({ tag: "JSNonExpressionParen", nesting: st.parenNesting })
          : st.stack,
        st.braces, st.parenNesting + 1, false,
      )
    : punct === ")"
    ? handleCloseParen(src, st, mode, pEnd)
    : punct === "{"
    ? recordToken(
        st, TOK_PUNCTUATOR, st.pos, pEnd, src, true, "{", st.stack,
        st.braces.append(
          !isTokensNotPrecedingObjectLiteral(st.lastSig) &&
          (isTokensPrecedingExpression(st.lastSig) || isKeywordsWithExpressionAfter(st.lastSig)),
        ),
        st.parenNesting, false,
      )
    : punct === "}"
    ? handleCloseBrace(src, n, st, mode, pEnd)
    : punct === "]"
    ? recordToken(st, TOK_PUNCTUATOR, st.pos, pEnd, src, true, "]", st.stack, st.braces, st.parenNesting, true)
    : punct === "++" || punct === "--"
    ? recordToken(
        st, TOK_PUNCTUATOR, st.pos, pEnd, src, true,
        st.postfixIncDec ? "?PostfixIncDec" : "?UnaryIncDec",
        st.stack, st.braces, st.parenNesting, st.postfixIncDec,
      )
    : punct === "<" && jsx && (isTokensPrecedingExpression(st.lastSig) || isKeywordsWithExpressionAfter(st.lastSig))
    ? recordToken(
        st, TOK_JSX_PUNCTUATOR, st.pos, st.pos + 1, src, true, "<",
        st.stack.append({ tag: "JSXTag" }), st.braces, st.parenNesting, st.postfixIncDec,
      )
    : recordToken(st, TOK_PUNCTUATOR, st.pos, pEnd, src, true, punct, st.stack, st.braces, st.parenNesting, false);
};

const handleCloseParen = (src: Bytes, st: LexState, mode: Mode, pEnd: Int): LexState => {
  const nextParen = st.parenNesting - 1;
  const closesNonExpr = match(mode, {
    JSNonExpressionParen: (m) => nextParen === m.nesting,
    _: () => false,
  });
  return closesNonExpr
    ? recordToken(st, TOK_PUNCTUATOR, st.pos, pEnd, src, true, "?NonExpressionParenEnd", st.stack.dropLast(), st.braces, nextParen, false)
    : recordToken(st, TOK_PUNCTUATOR, st.pos, pEnd, src, true, ")", st.stack, st.braces, nextParen, true);
};

const handleCloseBrace = (src: Bytes, n: Int, st: LexState, mode: Mode, pEnd: Int): LexState =>
  match(mode, {
    InterpolationInTemplate: (m) =>
      st.braces.len() === m.nesting
        ? handleTemplateContinuation(src, st, scanTemplateBody(src, st.pos + 1, n))
        : handleNormalCloseBrace(src, st, pEnd),
    InterpolationInJSX: (m) =>
      st.braces.len() === m.nesting
        ? recordToken(st, TOK_JSX_PUNCTUATOR, st.pos, st.pos + 1, src, true, "}", st.stack.dropLast(), st.braces, st.parenNesting, st.postfixIncDec)
        : handleNormalCloseBrace(src, st, pEnd),
    _: () => handleNormalCloseBrace(src, st, pEnd),
  });

const handleTemplateContinuation = (src: Bytes, st: LexState, res: { end: Int; kind: Int }): LexState =>
  res.kind === 2
    ? recordToken(st, TOK_TEMPLATE_MIDDLE, st.pos, res.end, src, true, "?InterpolationInTemplate", st.stack, st.braces, st.parenNesting, false)
    : recordToken(
        st, TOK_TEMPLATE_TAIL, st.pos, res.end, src, res.kind === 1,
        sliceStr(src, st.pos, res.end), st.stack.dropLast(), st.braces, st.parenNesting, true,
      );

const handleNormalCloseBrace = (src: Bytes, st: LexState, pEnd: Int): LexState => {
  const bLen = st.braces.len();
  const isExpr = bLen > 0 ? st.braces.at(bLen - 1) : false;
  return recordToken(
    st, TOK_PUNCTUATOR, st.pos, pEnd, src, true,
    isExpr ? "?ExpressionBraceEnd" : "}",
    st.stack, st.braces.dropLast(), st.parenNesting, isExpr,
  );
};

const handleJsMode = (src: Bytes, n: Int, jsx: boolean, st: LexState, mode: Mode): Option<LexState> => {
  const c = byteAt(src, st.pos);
  // 1. RegularExpressionLiteral if '/' and preceding token allows expression
  return c === 47 && (isTokensPrecedingExpression(st.lastSig) || isKeywordsWithExpressionAfter(st.lastSig))
    ? match(matchRegex(src, st.pos, n), {
        some: (rx) => some(recordToken(
          st, TOK_REGEX, st.pos, rx.value.end, src, rx.value.closed,
          sliceStr(src, st.pos, rx.value.end), st.stack, st.braces, st.parenNesting, true,
        )),
        none: () => handleJsAfterRegex(src, n, jsx, st, mode),
      })
    : handleJsAfterRegex(src, n, jsx, st, mode);
};

const handleJsAfterRegex = (src: Bytes, n: Int, jsx: boolean, st: LexState, mode: Mode): Option<LexState> => {
  const pEnd = matchPunctuator(src, st.pos, n);
  return pEnd >= 0
    ? some(handlePunctuator(src, n, jsx, st, mode, pEnd))
    : handleJsAfterPunct(src, n, st);
};

const handleJsAfterPunct = (src: Bytes, n: Int, st: LexState): Option<LexState> => {
  const id = matchIdentifier(src, st.pos, n);
  return id.end >= 0
    ? some(handleIdentResult(src, st, id.end, id.isPrivate))
    : handleJsAfterIdent(src, n, st);
};

const handleIdentResult = (src: Bytes, st: LexState, end: Int, isPrivate: boolean): LexState => {
  const word = sliceStr(src, st.pos, end);
  const nextSig = isNonExpressionParenKeyword(word) && st.lastSig !== "." && st.lastSig !== "?."
    ? "?NonExpressionParenKeyword"
    : word;
  const nextPost = !isKeywordsWithExpressionAfter(word);
  return recordToken(
    st, isPrivate ? TOK_PRIVATE_IDENT : TOK_IDENT, st.pos, end, src, true,
    nextSig, st.stack, st.braces, st.parenNesting, nextPost,
  );
};

const handleJsAfterIdent = (src: Bytes, n: Int, st: LexState): Option<LexState> => {
  const c = byteAt(src, st.pos);
  return c === 34 || c === 39 // '"' | '\''
    ? some(handleStringResult(src, st, scanStringBody(src, st.pos + 1, n, c)))
    : handleJsAfterString(src, n, st);
};

const handleStringResult = (src: Bytes, st: LexState, res: { end: Int; closed: boolean }): LexState =>
  recordToken(st, TOK_STRING, st.pos, res.end, src, res.closed, sliceStr(src, st.pos, res.end), st.stack, st.braces, st.parenNesting, true);

const handleJsAfterString = (src: Bytes, n: Int, st: LexState): Option<LexState> => {
  const numEnd = matchNumber(src, st.pos, n);
  return numEnd >= 0
    ? some(recordToken(st, TOK_NUMBER, st.pos, numEnd, src, true, sliceStr(src, st.pos, numEnd), st.stack, st.braces, st.parenNesting, true))
    : byteAt(src, st.pos) === 96 // '`'
      ? some(handleTemplateStart(src, st, scanTemplateBody(src, st.pos + 1, n)))
      : none();
};

const handleTemplateStart = (src: Bytes, st: LexState, res: { end: Int; kind: Int }): LexState =>
  res.kind === 2
    ? recordToken(
        st, TOK_TEMPLATE_HEAD, st.pos, res.end, src, true, "?InterpolationInTemplate",
        st.stack.append({ tag: "InterpolationInTemplate", nesting: st.braces.len() }),
        st.braces, st.parenNesting, false,
      )
    : recordToken(
        st, TOK_NO_SUB_TEMPLATE, st.pos, res.end, src, res.kind === 1,
        sliceStr(src, st.pos, res.end), st.stack, st.braces, st.parenNesting, true,
      );

// ---- JSX Tag / TagEnd / Children modes ----

const handleJsxTagMode = (src: Bytes, n: Int, st: LexState, isEndTag: boolean): Option<LexState> => {
  const pEnd = matchJsxPunctuator(src, st.pos, n);
  return pEnd >= 0
    ? some(handleJsxTagPunct(src, st, pEnd, isEndTag))
    : handleJsxTagAfterPunct(src, n, st);
};

const handleJsxTagPunct = (src: Bytes, st: LexState, pEnd: Int, isEndTag: boolean): LexState => {
  const ch = sliceStr(src, st.pos, pEnd);
  return ch === "<"
    ? recordToken(st, TOK_JSX_PUNCTUATOR, st.pos, pEnd, src, true, "<", st.stack.append({ tag: "JSXTag" }), st.braces, st.parenNesting, st.postfixIncDec)
    : ch === ">"
    ? (st.lastSig === "/" || isEndTag
        ? recordToken(st, TOK_JSX_PUNCTUATOR, st.pos, pEnd, src, true, "?JSX", st.stack.dropLast(), st.braces, st.parenNesting, true)
        : recordToken(st, TOK_JSX_PUNCTUATOR, st.pos, pEnd, src, true, ">", st.stack.dropLast().append({ tag: "JSXChildren" }), st.braces, st.parenNesting, st.postfixIncDec))
    : ch === "{"
    ? recordToken(
        st, TOK_JSX_PUNCTUATOR, st.pos, pEnd, src, true, "?InterpolationInJSX",
        st.stack.append({ tag: "InterpolationInJSX", nesting: st.braces.len() }),
        st.braces, st.parenNesting, false,
      )
    : ch === "/" && st.lastSig === "<"
    ? handleJsxTagSlash(src, st, pEnd)
    : recordToken(st, TOK_JSX_PUNCTUATOR, st.pos, pEnd, src, true, ch, st.stack, st.braces, st.parenNesting, st.postfixIncDec);
};

const handleJsxTagSlash = (src: Bytes, st: LexState, pEnd: Int): LexState => {
  const popped1 = st.stack.dropLast();
  const popped2 = popped1.len() > 0 && match(popped1.at(popped1.len() - 1), { JSXChildren: () => true, _: () => false })
    ? popped1.dropLast()
    : popped1;
  return recordToken(
    st, TOK_JSX_PUNCTUATOR, st.pos, pEnd, src, true, "/",
    popped2.append({ tag: "JSXTagEnd" }), st.braces, st.parenNesting, st.postfixIncDec,
  );
};

const handleJsxTagAfterPunct = (src: Bytes, n: Int, st: LexState): Option<LexState> => {
  const c = byteAt(src, st.pos);
  return isIdentStartChar(c)
    ? some(handleJsxIdentResult(src, st, scanJsxIdent(src, st.pos + 1, n)))
    : c === 34 || c === 39
      ? some(handleJsxStringResult(src, st, scanJsxString(src, st.pos + 1, n, c)))
      : none();
};

const handleJsxIdentResult = (src: Bytes, st: LexState, end: Int): LexState =>
  recordToken(st, TOK_JSX_IDENT, st.pos, end, src, true, sliceStr(src, st.pos, end), st.stack, st.braces, st.parenNesting, st.postfixIncDec);

const handleJsxStringResult = (src: Bytes, st: LexState, res: { end: Int; closed: boolean }): LexState =>
  recordToken(st, TOK_JSX_STRING, st.pos, res.end, src, res.closed, sliceStr(src, st.pos, res.end), st.stack, st.braces, st.parenNesting, st.postfixIncDec);

const handleJsxChildrenMode = (src: Bytes, n: Int, st: LexState): Option<LexState> => {
  const c = byteAt(src, st.pos);
  return c === 60 // '<'
    ? some(recordToken(st, TOK_JSX_PUNCTUATOR, st.pos, st.pos + 1, src, true, "<", st.stack.append({ tag: "JSXTag" }), st.braces, st.parenNesting, st.postfixIncDec))
    : c === 123 // '{'
    ? some(recordToken(
        st, TOK_JSX_PUNCTUATOR, st.pos, st.pos + 1, src, true, "?InterpolationInJSX",
        st.stack.append({ tag: "InterpolationInJSX", nesting: st.braces.len() }),
        st.braces, st.parenNesting, false,
      ))
    : c !== 62 && c !== 125
    ? some(handleJsxTextResult(src, st, scanJsxText(src, st.pos + 1, n)))
    : none();
};

const handleJsxTextResult = (src: Bytes, st: LexState, end: Int): LexState =>
  recordToken(st, TOK_JSX_TEXT, st.pos, end, src, true, sliceStr(src, st.pos, end), st.stack, st.braces, st.parenNesting, st.postfixIncDec);

// ---- Fallback whitespace / newline / comments / invalid ----

const handleFallback = (src: Bytes, n: Int, st: LexState, mode: Mode): LexState => {
  const c = byteAt(src, st.pos);
  const c1 = st.pos + 1 < n ? byteAt(src, st.pos + 1) : -1;
  return isSpaceChar(c)
    ? recordToken(st, TOK_WHITESPACE, st.pos, scanWhiteSpace(src, st.pos + 1, n), src, true, st.lastSig, st.stack, st.braces, st.parenNesting, st.postfixIncDec)
    : isLineTerm(c)
    ? handleLineTerm(src, st, c === 13 && c1 === 10 ? st.pos + 2 : st.pos + 1)
    : c === 47 && c1 === 42
    ? handleMultiCommentResult(src, st, scanMultiComment(src, st.pos + 2, n, false))
    : c === 47 && c1 === 47
    ? recordToken(st, TOK_SINGLE_COMMENT, st.pos, scanSingleComment(src, st.pos + 2, n), src, true, st.lastSig, st.stack, st.braces, st.parenNesting, false)
    : recordToken(
        st, isJsxMode(mode) ? TOK_JSX_INVALID : TOK_INVALID, st.pos, st.pos + 1, src, true,
        sliceStr(src, st.pos, st.pos + 1), st.stack, st.braces, st.parenNesting, false,
      );
};

const handleLineTerm = (src: Bytes, st: LexState, end: Int): LexState => {
  const nextSig = isKeywordsWithNoLineTerminatorAfter(st.lastSig) ? "?NoLineTerminatorHere" : st.lastSig;
  return recordToken(st, TOK_LINE_TERM, st.pos, end, src, true, nextSig, st.stack, st.braces, st.parenNesting, false);
};

const handleMultiCommentResult = (src: Bytes, st: LexState, res: { end: Int; closed: boolean; hasNl: boolean }): LexState => {
  const nextSig = res.hasNl && isKeywordsWithNoLineTerminatorAfter(st.lastSig) ? "?NoLineTerminatorHere" : st.lastSig;
  const nextPost = res.hasNl ? false : st.postfixIncDec;
  return recordToken(st, TOK_MULTI_COMMENT, st.pos, res.end, src, res.closed, nextSig, st.stack, st.braces, st.parenNesting, nextPost);
};

// ---- Main tokenizer loop ----

const lexStep = (src: Bytes, n: Int, jsx: boolean, st: LexState): LexState => {
  const mode = st.stack.at(st.stack.len() - 1);
  const tried = match(mode, {
    JS: () => handleJsMode(src, n, jsx, st, mode),
    JSNonExpressionParen: () => handleJsMode(src, n, jsx, st, mode),
    InterpolationInTemplate: () => handleJsMode(src, n, jsx, st, mode),
    InterpolationInJSX: () => handleJsMode(src, n, jsx, st, mode),
    JSXTag: () => handleJsxTagMode(src, n, st, false),
    JSXTagEnd: () => handleJsxTagMode(src, n, st, true),
    JSXChildren: () => handleJsxChildrenMode(src, n, st),
  });
  return match(tried, {
    some: (next) => next.value,
    none: () => handleFallback(src, n, st, mode),
  });
};

const lexLoop = (src: Bytes, n: Int, jsx: boolean, st: LexState): LexState =>
  st.pos < n ? lexLoop(src, n, jsx, lexStep(src, n, jsx, st)) : st;

const tokenize = (source: string, jsx: boolean): LexState => {
  const src = utf8(source);
  const init: LexState = {
    pos: 0,
    lastSig: "",
    stack: list<Mode>({ tag: "JS" }),
    braces: list<boolean>(),
    parenNesting: 0,
    postfixIncDec: false,
    count: 0,
    regexCount: 0,
    templateCount: 0,
    jsxCount: 0,
    commentCount: 0,
    checksum: 0,
  };
  return lexLoop(src, src.length(), jsx, init);
};

// ---- Realistic JS / JSX / ES2023 Benchmark Corpora ----

const jsParserCorpus: string = join(list(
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
), "\n");

const jsxSourceCode: string = join(list(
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
), "\n");

type Totals = {
  tokens: Int;
  regexes: Int;
  templates: Int;
  jsx: Int;
  comments: Int;
  checksum: Int;
};

const addTotals = (a: Totals, b: LexState): Totals => ({
  tokens: a.tokens + b.count,
  regexes: a.regexes + b.regexCount,
  templates: a.templates + b.templateCount,
  jsx: a.jsx + b.jsxCount,
  comments: a.comments + b.commentCount,
  checksum: a.checksum.mulWrapping(131).addWrapping(b.checksum).and(0x7fffffff),
});

const runJsRounds = (n: Int, acc: Totals): Totals =>
  n <= 0 ? acc : runJsRounds(n - 1, addTotals(acc, tokenize(jsParserCorpus, false)));

const runJsxRounds = (n: Int, acc: Totals): Totals =>
  n <= 0 ? acc : runJsxRounds(n - 1, addTotals(acc, tokenize(jsxSourceCode, true)));

const runAll = (): string => {
  const zero: Totals = { tokens: 0, regexes: 0, templates: 0, jsx: 0, comments: 0, checksum: 0 };
  const afterJs = runJsRounds(800, zero);
  const done = runJsxRounds(2000, afterJs);
  return `${done.tokens.show()} ${done.regexes.show()} ${done.templates.show()} ${done.jsx.show()} ${done.comments.show()} ${done.checksum.show()}`;
};

export const main: Main = runAll();
