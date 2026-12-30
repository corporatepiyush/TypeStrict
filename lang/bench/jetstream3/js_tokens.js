// js-tokens: stateful JavaScript & JSX lexer/tokenizer (JetStream 3.0 / generators/js-tokens.js).
// Standalone JS twin running the official JetStream 3.0 jsTokens generator over the exact same corpora.
"use strict";

function jsTokensWrapperFunction() {
  var Identifier, JSXIdentifier, JSXPunctuator, JSXString, JSXText,
      KeywordsWithExpressionAfter, KeywordsWithNoLineTerminatorAfter,
      LineTerminatorSequence, MultiLineComment, Newline, NumericLiteral,
      Punctuator, RegularExpressionLiteral, SingleLineComment, StringLiteral,
      Template, TokensNotPrecedingObjectLiteral, TokensPrecedingExpression, WhiteSpace;
  RegularExpressionLiteral = /\/(?![*\/])(?:\[(?:(?![\]\\]).|\\.)*\]|(?![\/\\]).|\\.)*(\/[$_\u200C\u200D\p{ID_Continue}]*|\\)?/yu;
  Punctuator = /--|\+\+|=>|\.{3}|\??\.(?!\d)|(?:&&|\|\||\?\?|[+\-%&|^]|\*{1,2}|<{1,2}|>{1,3}|!=?|={1,2}|\/(?![\/*]))=?|[?~,:;[\](){}]/y;
  Identifier = /(\x23?)(?=[$_\p{ID_Start}\\])(?:[$_\u200C\u200D\p{ID_Continue}]|\\u[\da-fA-F]{4}|\\u\{[\da-fA-F]+\})+/yu;
  StringLiteral = /(['"])(?:(?!\1)[^\\\n\r]|\\(?:\r\n|[^]))*(\1)?/y;
  NumericLiteral = /(?:0[xX][\da-fA-F](?:_?[\da-fA-F])*|0[oO][0-7](?:_?[0-7])*|0[bB][01](?:_?[01])*)n?|0n|[1-9](?:_?\d)*n|(?:(?:0(?!\d)|0\d*[89]\d*|[1-9](?:_?\d)*)(?:\.(?:\d(?:_?\d)*)?)?|\.\d(?:_?\d)*)(?:[eE][+-]?\d(?:_?\d)*)?|0[0-7]+/y;
  Template = /[`}](?:[^`\\$]|\\[^]|\$(?!\{))*(`|\$\{)?/y;
  WhiteSpace = /[\t\v\f\ufeff\p{Zs}]+/yu;
  LineTerminatorSequence = /\r?\n|[\r\u2028\u2029]/y;
  MultiLineComment = /\/\*(?:[^*]|\*(?!\/))*(\*\/)?/y;
  SingleLineComment = /\/\/.*/y;
  JSXPunctuator = /[<>.:={}]|\/(?![\/*])/y;
  JSXIdentifier = /[$_\p{ID_Start}][$_\u200C\u200D\p{ID_Continue}-]*/yu;
  JSXString = /(['"])(?:(?!\1)[^])*(\1)?/y;
  JSXText = /[^<>{}]+/y;
  TokensPrecedingExpression = /^(?:[\/+-]|\.{3}|\?(?:InterpolationIn(?:JSX|Template)|NoLineTerminatorHere|NonExpressionParenEnd|UnaryIncDec))?$|[{}([,;<>=*%&|^!~?:]$/;
  TokensNotPrecedingObjectLiteral = /^(?:=>|[;\]){}]|else|\?(?:NoLineTerminatorHere|NonExpressionParenEnd))?$/;
  KeywordsWithExpressionAfter = /^(?:await|case|default|delete|do|else|instanceof|new|return|throw|typeof|void|yield)$/;
  KeywordsWithNoLineTerminatorAfter = /^(?:return|throw|yield)$/;
  Newline = RegExp(LineTerminatorSequence.source);
  return function* (input, { jsx = false } = {}) {
    var braces, firstCodePoint, isExpression, lastIndex, lastSignificantToken, length, match, mode, nextLastIndex, nextLastSignificantToken, parenNesting, postfixIncDec, punctuator, stack;
    ({ length } = input);
    lastIndex = 0;
    lastSignificantToken = "";
    stack = [{ tag: "JS" }];
    braces = [];
    parenNesting = 0;
    postfixIncDec = false;
    while (lastIndex < length) {
      mode = stack[stack.length - 1];
      switch (mode.tag) {
        case "JS":
        case "JSNonExpressionParen":
        case "InterpolationInTemplate":
        case "InterpolationInJSX":
          if (input[lastIndex] === "/" && (TokensPrecedingExpression.test(lastSignificantToken) || KeywordsWithExpressionAfter.test(lastSignificantToken))) {
            RegularExpressionLiteral.lastIndex = lastIndex;
            if ((match = RegularExpressionLiteral.exec(input))) {
              lastIndex = RegularExpressionLiteral.lastIndex;
              lastSignificantToken = match[0];
              postfixIncDec = true;
              yield {
                type: "RegularExpressionLiteral",
                value: match[0],
                closed: match[1] !== void 0 && match[1] !== "\\",
              };
              continue;
            }
          }
          Punctuator.lastIndex = lastIndex;
          if ((match = Punctuator.exec(input))) {
            punctuator = match[0];
            nextLastIndex = Punctuator.lastIndex;
            nextLastSignificantToken = punctuator;
            switch (punctuator) {
              case "(":
                if (lastSignificantToken === "?NonExpressionParenKeyword") {
                  stack.push({ tag: "JSNonExpressionParen", nesting: parenNesting });
                }
                parenNesting++;
                postfixIncDec = false;
                break;
              case ")":
                parenNesting--;
                postfixIncDec = true;
                if (mode.tag === "JSNonExpressionParen" && parenNesting === mode.nesting) {
                  stack.pop();
                  nextLastSignificantToken = "?NonExpressionParenEnd";
                  postfixIncDec = false;
                }
                break;
              case "{":
                Punctuator.lastIndex = 0;
                isExpression = !TokensNotPrecedingObjectLiteral.test(lastSignificantToken) &&
                  (TokensPrecedingExpression.test(lastSignificantToken) || KeywordsWithExpressionAfter.test(lastSignificantToken));
                braces.push(isExpression);
                postfixIncDec = false;
                break;
              case "}":
                switch (mode.tag) {
                  case "InterpolationInTemplate":
                    if (braces.length === mode.nesting) {
                      Template.lastIndex = lastIndex;
                      match = Template.exec(input);
                      lastIndex = Template.lastIndex;
                      lastSignificantToken = match[0];
                      if (match[1] === "${") {
                        lastSignificantToken = "?InterpolationInTemplate";
                        postfixIncDec = false;
                        yield { type: "TemplateMiddle", value: match[0] };
                      } else {
                        stack.pop();
                        postfixIncDec = true;
                        yield { type: "TemplateTail", value: match[0], closed: match[1] === "`" };
                      }
                      continue;
                    }
                    break;
                  case "InterpolationInJSX":
                    if (braces.length === mode.nesting) {
                      stack.pop();
                      lastIndex += 1;
                      lastSignificantToken = "}";
                      yield { type: "JSXPunctuator", value: "}" };
                      continue;
                    }
                }
                postfixIncDec = braces.pop();
                nextLastSignificantToken = postfixIncDec ? "?ExpressionBraceEnd" : "}";
                break;
              case "]":
                postfixIncDec = true;
                break;
              case "++":
              case "--":
                nextLastSignificantToken = postfixIncDec ? "?PostfixIncDec" : "?UnaryIncDec";
                break;
              case "<":
                if (jsx && (TokensPrecedingExpression.test(lastSignificantToken) || KeywordsWithExpressionAfter.test(lastSignificantToken))) {
                  stack.push({ tag: "JSXTag" });
                  lastIndex += 1;
                  lastSignificantToken = "<";
                  yield { type: "JSXPunctuator", value: punctuator };
                  continue;
                }
                postfixIncDec = false;
                break;
              default:
                postfixIncDec = false;
            }
            lastIndex = nextLastIndex;
            lastSignificantToken = nextLastSignificantToken;
            yield { type: "Punctuator", value: punctuator };
            continue;
          }
          Identifier.lastIndex = lastIndex;
          if ((match = Identifier.exec(input))) {
            lastIndex = Identifier.lastIndex;
            nextLastSignificantToken = match[0];
            switch (match[0]) {
              case "for":
              case "if":
              case "while":
              case "with":
                if (lastSignificantToken !== "." && lastSignificantToken !== "?.") {
                  nextLastSignificantToken = "?NonExpressionParenKeyword";
                }
            }
            lastSignificantToken = nextLastSignificantToken;
            postfixIncDec = !KeywordsWithExpressionAfter.test(match[0]);
            yield {
              type: match[1] === "#" ? "PrivateIdentifier" : "IdentifierName",
              value: match[0],
            };
            continue;
          }
          StringLiteral.lastIndex = lastIndex;
          if ((match = StringLiteral.exec(input))) {
            lastIndex = StringLiteral.lastIndex;
            lastSignificantToken = match[0];
            postfixIncDec = true;
            yield { type: "StringLiteral", value: match[0], closed: match[2] !== void 0 };
            continue;
          }
          NumericLiteral.lastIndex = lastIndex;
          if ((match = NumericLiteral.exec(input))) {
            lastIndex = NumericLiteral.lastIndex;
            lastSignificantToken = match[0];
            postfixIncDec = true;
            yield { type: "NumericLiteral", value: match[0] };
            continue;
          }
          Template.lastIndex = lastIndex;
          if ((match = Template.exec(input))) {
            lastIndex = Template.lastIndex;
            lastSignificantToken = match[0];
            if (match[1] === "${") {
              lastSignificantToken = "?InterpolationInTemplate";
              stack.push({ tag: "InterpolationInTemplate", nesting: braces.length });
              postfixIncDec = false;
              yield { type: "TemplateHead", value: match[0] };
            } else {
              postfixIncDec = true;
              yield { type: "NoSubstitutionTemplate", value: match[0], closed: match[1] === "`" };
            }
            continue;
          }
          break;
        case "JSXTag":
        case "JSXTagEnd":
          JSXPunctuator.lastIndex = lastIndex;
          if ((match = JSXPunctuator.exec(input))) {
            lastIndex = JSXPunctuator.lastIndex;
            nextLastSignificantToken = match[0];
            switch (match[0]) {
              case "<":
                stack.push({ tag: "JSXTag" });
                break;
              case ">":
                stack.pop();
                if (lastSignificantToken === "/" || mode.tag === "JSXTagEnd") {
                  nextLastSignificantToken = "?JSX";
                  postfixIncDec = true;
                } else {
                  stack.push({ tag: "JSXChildren" });
                }
                break;
              case "{":
                stack.push({ tag: "InterpolationInJSX", nesting: braces.length });
                nextLastSignificantToken = "?InterpolationInJSX";
                postfixIncDec = false;
                break;
              case "/":
                if (lastSignificantToken === "<") {
                  stack.pop();
                  if (stack[stack.length - 1].tag === "JSXChildren") stack.pop();
                  stack.push({ tag: "JSXTagEnd" });
                }
            }
            lastSignificantToken = nextLastSignificantToken;
            yield { type: "JSXPunctuator", value: match[0] };
            continue;
          }
          JSXIdentifier.lastIndex = lastIndex;
          if ((match = JSXIdentifier.exec(input))) {
            lastIndex = JSXIdentifier.lastIndex;
            lastSignificantToken = match[0];
            yield { type: "JSXIdentifier", value: match[0] };
            continue;
          }
          JSXString.lastIndex = lastIndex;
          if ((match = JSXString.exec(input))) {
            lastIndex = JSXString.lastIndex;
            lastSignificantToken = match[0];
            yield { type: "JSXString", value: match[0], closed: match[2] !== void 0 };
            continue;
          }
          break;
        case "JSXChildren":
          JSXText.lastIndex = lastIndex;
          if ((match = JSXText.exec(input))) {
            lastIndex = JSXText.lastIndex;
            lastSignificantToken = match[0];
            yield { type: "JSXText", value: match[0] };
            continue;
          }
          switch (input[lastIndex]) {
            case "<":
              stack.push({ tag: "JSXTag" });
              lastIndex++;
              lastSignificantToken = "<";
              yield { type: "JSXPunctuator", value: "<" };
              continue;
            case "{":
              stack.push({ tag: "InterpolationInJSX", nesting: braces.length });
              lastIndex++;
              lastSignificantToken = "?InterpolationInJSX";
              postfixIncDec = false;
              yield { type: "JSXPunctuator", value: "{" };
              continue;
          }
      }
      WhiteSpace.lastIndex = lastIndex;
      if ((match = WhiteSpace.exec(input))) {
        lastIndex = WhiteSpace.lastIndex;
        yield { type: "WhiteSpace", value: match[0] };
        continue;
      }
      LineTerminatorSequence.lastIndex = lastIndex;
      if ((match = LineTerminatorSequence.exec(input))) {
        lastIndex = LineTerminatorSequence.lastIndex;
        postfixIncDec = false;
        if (KeywordsWithNoLineTerminatorAfter.test(lastSignificantToken)) {
          lastSignificantToken = "?NoLineTerminatorHere";
        }
        yield { type: "LineTerminatorSequence", value: match[0] };
        continue;
      }
      MultiLineComment.lastIndex = lastIndex;
      if ((match = MultiLineComment.exec(input))) {
        lastIndex = MultiLineComment.lastIndex;
        if (Newline.test(match[0])) {
          postfixIncDec = false;
          if (KeywordsWithNoLineTerminatorAfter.test(lastSignificantToken)) {
            lastSignificantToken = "?NoLineTerminatorHere";
          }
        }
        yield { type: "MultiLineComment", value: match[0], closed: match[1] !== void 0 };
        continue;
      }
      SingleLineComment.lastIndex = lastIndex;
      if ((match = SingleLineComment.exec(input))) {
        lastIndex = SingleLineComment.lastIndex;
        postfixIncDec = false;
        yield { type: "SingleLineComment", value: match[0] };
        continue;
      }
      firstCodePoint = String.fromCodePoint(input.codePointAt(lastIndex));
      lastIndex += firstCodePoint.length;
      lastSignificantToken = firstCodePoint;
      postfixIncDec = false;
      yield {
        type: mode.tag.startsWith("JSX") ? "JSXInvalid" : "Invalid",
        value: firstCodePoint,
      };
    }
  };
}

const TOK_IDS = {
  RegularExpressionLiteral: 1,
  Punctuator: 2,
  PrivateIdentifier: 3,
  IdentifierName: 4,
  StringLiteral: 5,
  NumericLiteral: 6,
  NoSubstitutionTemplate: 7,
  TemplateHead: 8,
  TemplateMiddle: 9,
  TemplateTail: 10,
  JSXPunctuator: 11,
  JSXIdentifier: 12,
  JSXString: 13,
  JSXText: 14,
  WhiteSpace: 15,
  LineTerminatorSequence: 16,
  MultiLineComment: 17,
  SingleLineComment: 18,
  Invalid: 19,
  JSXInvalid: 20,
};

const jsParserCorpus = [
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
].join("\n");

const jsxSourceCode = [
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
].join("\n");

const jsTokens = jsTokensWrapperFunction();

function runOne(source, jsx) {
  let count = 0;
  let regexCount = 0;
  let templateCount = 0;
  let jsxCount = 0;
  let commentCount = 0;
  let checksum = 0;
  for (const tok of jsTokens(source, { jsx })) {
    const tokType = TOK_IDS[tok.type];
    const len = tok.value.length;
    const first = tok.value.charCodeAt(0);
    const last = tok.value.charCodeAt(len - 1);
    const closed = tok.closed === undefined ? true : tok.closed;
    const cFlag = closed ? 1 : 0;
    checksum = (Math.imul(checksum, 31) + (tokType * 131 + len * 17 + first * 7 + last * 3 + cFlag)) & 0x7fffffff;
    count++;
    if (tokType === 1) regexCount++;
    if (tokType >= 7 && tokType <= 10) templateCount++;
    if ((tokType >= 11 && tokType <= 14) || tokType === 20) jsxCount++;
    if (tokType === 17 || tokType === 18) commentCount++;
  }
  return { count, regexCount, templateCount, jsxCount, commentCount, checksum };
}

let tokens = 0;
let regexes = 0;
let templates = 0;
let jsx = 0;
let comments = 0;
let checksum = 0;

for (let i = 0; i < 800; i++) {
  const r = runOne(jsParserCorpus, false);
  tokens += r.count;
  regexes += r.regexCount;
  templates += r.templateCount;
  jsx += r.jsxCount;
  comments += r.commentCount;
  checksum = (Math.imul(checksum, 131) + r.checksum) & 0x7fffffff;
}
for (let i = 0; i < 2000; i++) {
  const r = runOne(jsxSourceCode, true);
  tokens += r.count;
  regexes += r.regexCount;
  templates += r.templateCount;
  jsx += r.jsxCount;
  comments += r.commentCount;
  checksum = (Math.imul(checksum, 131) + r.checksum) & 0x7fffffff;
}
console.log(`${tokens} ${regexes} ${templates} ${jsx} ${comments} ${checksum}`);
