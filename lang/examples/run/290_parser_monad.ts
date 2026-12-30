// Parsers as a monad of the program's own: a kind over a function type, a generic `Do`, a
// recursion through `Do`, and one function written for every monad.
type Step<A> = { readonly value: A; readonly rest: string };
type Parser<A> = (input: string) => Option<Step<A>>;
interface ParserKind extends OwnKind { readonly out: Parser<this["arg"]> }
const parsers: Monad<ParserKind> = {
  map: (p, f) => (input) => p(input).map((s) => ({ value: f(s.value), rest: s.rest })),
  pure: (value) => (input) => some({ value, rest: input }),
  andThen: (p, f) => (input) => p(input).andThen((s) => f(s.value)(s.rest)),
};
const literal = (word: string): Parser<string> => (input) =>
  input.startsWith(word) ? some({ value: word, rest: input.slice(word.length(), input.length()) }) : none();
const pairOf = <A, B>(first: Parser<A>, second: Parser<B>): Parser<[A, B]> => Do(parsers, function* (bind) {
  const a = yield* bind(first);
  ignore(yield* bind(literal(",")));
  const b = yield* bind(second);
  return [a, b];
});
const counted = (n: Int): Parser<Int> => Do(parsers, function* (bind) {
  ignore(yield* bind(literal("x")));
  return yield* bind(n === 3 ? parsers.pure(n) : counted(n + 1));
});
const doubled = <F extends Kind>(m: Monad<F>, v: Apply<F, Int>): Apply<F, Int> => Do(m, function* (bind) {
  const a = yield* bind(v);
  const b = yield* bind(v);
  return a + b;
});
const two = pairOf(literal("ab"), literal("cd"));

export const main: Main = print(
  match(two("ab,cd!"), { some: (s) => `${s.value.value[0]}+${s.value.value[1]} rest ${s.value.rest}`, none: () => "no" }),
  match(two("ab;cd"), { some: () => "yes", none: () => "no" }),
  match(counted(0)("xxxxy"), { some: (s) => s.value.value.show() + s.value.rest, none: () => "no" }),
  doubled(optionMonad, some(2)).orElse(0),
  doubled(listMonad, list(1, 10)).sum(),
  match(doubled(parsers, parsers.pure(21))(""), { some: (s) => s.value.value, none: () => 0 }),
);
