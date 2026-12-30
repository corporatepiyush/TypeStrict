// A regular expression, checked while compiling; `parse` reads a whole text and `find` the
// first part of one that matches, giving the named groups as fields.
//   const date = regex("(?<year>\\d{4})-(?<month>\\d\\d)");   date.parse("2026-12-27")
// The syntax is Go's (RE2): no back references, so every match takes time linear in the text.
// A group of digits is an `Int` (the match fails if it does not fit), a group that may take
// no part is an `Option`. The compiler reads the literal and writes the type of the fields.
interface Regex<T> extends Inert {
  readonly parse: (text: string) => Option<T>;
  readonly find: (text: string) => Option<T>;
}
declare function __regex<T>(pattern: string): Regex<T>;

// ---- lexers ----
// `lexer({ number: "\\d+", name: "[a-z]+", space: skip(" +") })`. The longest match wins, and
// of two rules matching as much, the one written first: keywords go before names. What `skip`
// rules match is left out. The compiler builds one automaton from the rules, and refuses a
// rule that could match nothing or can never win.
declare const skipBrand: unique symbol;
interface SkipRule { readonly [skipBrand]: true }
type LexRules = { readonly [kind: string]: string | SkipRule };
type KindsOf<R> = { [K in keyof R]: R[K] extends SkipRule ? never : K }[keyof R] & string;
type Lexeme<K extends string = string> = { kind: K; text: string; at: Int; line: Int; column: Int };
type ParseError = { line: Int; column: Int; expected: List<string>; found: string };
interface Lexer<K extends string> extends Inert {
  readonly tokens: (text: string) => Result<List<Lexeme<K>>, ParseError>;
}

// ---- grammars over a lexer's tokens ----
// Each has one reading of every input, which one token of lookahead decides: the compiler
// refuses choices that start alike, sequences whose split is unclear, repetitions of what can
// be empty and left recursion (docs/parsing.md). So a parser never goes back.
//   const value: Grammar<Int> = recursive((value) => choice(
//     L.token("number").map((t) => t.text.parseInt().orElse(0)),
//     enclosed(L.token("open"), value, L.token("close"))));
declare const grammarBrand: unique symbol;
interface Grammar<out A> extends Inert {
  readonly [grammarBrand]: () => A;
  map<B>(f: (value: A) => B): Grammar<B>;
  then<B, C>(next: Grammar<B>, join: (first: A, second: B) => C): Grammar<C>;
  parse(text: string): Result<A, ParseError>;
}
interface Lexer<K extends string> {
  token(kind: K): Grammar<Lexeme<K>>;
}
declare function always<A>(value: A): Grammar<A>; // reads nothing
declare function choice<A>(first: Grammar<A>, second: Grammar<NoInfer<A>>, ...more: Grammar<NoInfer<A>>[]): Grammar<A>;
declare function optional<A>(item: Grammar<A>): Grammar<Option<A>>;
declare function many<A>(item: Grammar<A>): Grammar<List<A>>;
declare function many1<A>(item: Grammar<A>): Grammar<List<A>>; // at least one
declare function sepBy<A, B>(item: Grammar<A>, separator: Grammar<B>): Grammar<List<A>>;
declare function sepBy1<A, B>(item: Grammar<A>, separator: Grammar<B>): Grammar<List<A>>;
declare function enclosed<O, A, C>(open: Grammar<O>, inner: Grammar<A>, close: Grammar<C>): Grammar<A>;
declare function chainLeft<A>(item: Grammar<A>, operator: Grammar<(left: A, right: A) => A>): Grammar<A>;
declare function recursive<A>(body: (self: Grammar<A>) => Grammar<A>): Grammar<A>;
