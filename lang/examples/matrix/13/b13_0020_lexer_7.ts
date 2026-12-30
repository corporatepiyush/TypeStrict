const L = lexer({ kw: "let|if", name: "[a-z_][a-z0-9_]*", num: "\\d+(\\.\\d+)?", eqeq: "==", eq: "=", op: "[+*/-]", str: "\"[^\"]*\"", semi: ";", space: skip("[ \\t\\r\\n]+|#[^\\n]*") });
const show_ = (r: Result<List<Lexeme>, ParseError>): string => match(r, { ok: (v) => show(v.value.map((t) => `${t.kind}:${t.text}@${t.at}/${t.line}.${t.column}`)), err: (e) => `err ${e.error.line}.${e.error.column} ${e.error.found}` });
export const main: Main = Do(function* () {
  yield* print(show_(L.tokens("# only a comment")));
  return yield* print(match(L.tokens("# only a comment"), { ok: (v) => v.value.len(), err: (_) => -1 }));
});
