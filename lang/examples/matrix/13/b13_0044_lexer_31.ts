const L = lexer({ kw: "let|if", name: "[a-z_][a-z0-9_]*", num: "\\d+(\\.\\d+)?", eqeq: "==", eq: "=", op: "[+*/-]", str: "\"[^\"]*\"", semi: ";", space: skip("[ \\t\\r\\n]+|#[^\\n]*") });
const show_ = (r: Result<List<Lexeme>, ParseError>): string => match(r, { ok: (v) => show(v.value.map((t) => `${t.kind}:${t.text}@${t.at}/${t.line}.${t.column}`)), err: (e) => `err ${e.error.line}.${e.error.column} ${e.error.found}` });
export const main: Main = Do(function* () {
  yield* print(show_(L.tokens("3.14\"\"=iff\n\"hi é\" _y1iff_y1*3.14let/")));
  yield* print(match(L.tokens("3.14\"\"=iff\n\"hi é\" _y1iff_y1*3.14let/"), { ok: (v) => v.value.len(), err: (_) => -1 }));
  return yield* print(match(L.tokens("3.14\"\"=iff\n\"hi é\" _y1iff_y1*3.14let/"), { ok: (v) => join(v.value.filter((t) => t.kind === "name").map((t) => t.text), " "), err: (_) => "" }));
});
