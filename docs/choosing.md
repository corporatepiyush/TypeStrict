# How a person, or a coding agent, chooses a feature

The compiler teaches only when a choice does not compile. Where two features both compile for one
purpose, nothing says which to take, so there must not be two.

## Three rules that connect the features

1. **The program says what is meant; the compiler chooses the representation.** It applies to
   mutation, to kernels over numbers and to lazy walks: no separate types that promise speed.
2. **A fact is checked once and then carried by the type.** `schema`, `regex`, `newtype`,
   `between`, `nonZero`, lexers and grammars are one shape: input to `Option` or `Result` of a
   value that proves something.
3. **One question, one construct.**

## The questions, and the one answer to each

| Question | Answer |
|---|---|
| What shape is the data? | records, tagged unions, `match` |
| Is this value known to be good? | a type only a check produces |
| May it be absent, fail, or act? | `Option`, `Result`, `IO`, `STM`, sequenced by one `Do` |
| How long does it live, how often is it used? | scoped resources, `Once` |
| Change a field deep inside? | `field(value, path).set` or `.update` |
| Collect every failure, not the first? | `validate({ ... })` |
| Several effects at once, by name? | `together({ ... })` |
| Does a property hold? | `counterexample(property)` |
| What goes here? | `hole<T>()` |
| Many values? | `List`, `Dict`; `Stream` only when endless; `Grid` and `Vec` for shapes |
| Compare, order, print, add? | operators, `===`, `.show()`, `Ord` |

Logic, Datalog, units, secrets, time and SQL are libraries, imported by name.

## What a feature must show to be in the core

1. It answers a question nothing else in the core answers.
2. Its guarantee holds.
3. The compiler learns something from it that it could not otherwise, or it cannot be written as
   a library in the language.

## What makes an agent choose well

- [A one-page guide](guide.md) ordered by the questions above, and
  [a reference](reference.md) made from the declarations.
- When the other choice is written, the compiler names the right one.
- No name that promises what it does not do.
