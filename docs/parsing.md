# Regular expressions, lexers, grammars (research and decisions, 2026-12-27)

Sources: Cox, [regexp1](https://swtch.com/~rsc/regexp/regexp1.html)–[3](https://swtch.com/~rsc/regexp/regexp3.html);
Go `regexp/syntax`; the [Alex](https://haskell-alex.readthedocs.io/) and
[Happy](https://haskell-happy.readthedocs.io/) guides; Owens, Reppy, Turon, *Regular-expression
derivatives re-examined*; Krishnaswami and Yallop, *A typed, algebraic approach to parsing*
(PLDI 2019); [flap](https://arxiv.org/abs/2304.05276); Idris 2's `Text.Parser.Core` and
`Text.Lexer`.

The rule for all three: the compiler reads a description, refuses what would be ambiguous,
never match, or take more than linear time, and writes the machine.

## Regex: `regex("(?<year>\\d{4})-(?<month>\\d\\d)")`

| Decision | Why |
|---|---|
| Go's RE2 syntax and engine | linear in the input; backtracking engines can take exponential time |
| A literal, checked while compiling | a bad expression is a compile error, not a run-time one |
| Named groups become typed fields; `\d+`, `-?\d+` are `Int` | parse, don't validate; an overflow makes the parse fail |
| A group that may not take part is an `Option` | |
| A named group inside a repetition is refused | only the last turn would be kept, silently |
| `parse` matches the whole text; `find` and `findAll` search | anchoring is said by which is called |
| Leftmost-first, as Perl and Go | |

## Lexer: `lexer({ number: "\\d+", name: "[a-z]+", space: skip(" +") })`

| Decision | Why |
|---|---|
| Longest match; the rule written first wins a tie | Alex; keywords go before names |
| A rule that can match nothing is refused | Alex's `$white*` mistake: the lexer would never fail |
| A rule that can never win is refused | it is a mistake that nothing else reports |
| Anchors and lazy repetition are refused | under longest match they would mean something else |
| One DFA for all rules, built from derivatives over character classes | Owens et al.; no backtracking over rules |
| Failed `(state, position)` pairs are remembered | maximal munch is otherwise quadratic on rules like `a` and `a*b` (Reps 1998) |
| Errors carry line and column, in characters | |

## Grammar: combinators over a lexer's tokens

`L.token("number")`, `map`, `then`, `choice`, `optional`, `many`, `some`, `sepBy`, `between`,
`chainLeft`, `always`, `recursive`.

The compiler gives every grammar Krishnaswami and Yallop's type: whether it can be empty
(`Null`), the tokens it can start with (`First`), and those that can follow a finished match
and still extend it (`FLast`). It refuses:

| Refused | Condition | What would go wrong |
|---|---|---|
| alternatives that start alike | `First` sets overlap, or two can be empty | which one? |
| a sequence whose split is unclear | `FLast(a)` meets `First(b)`; or `a` can be empty and `First(a)` meets `First(b)` | where does `a` end? |
| repeating something empty or self-overlapping | `Null`, or `FLast` meets `First` | endless loop, or two readings |
| left recursion | a `recursive` name used before any token is taken | endless recursion |

So an accepted grammar has one reading of every input, needs one token of lookahead, and parses
in linear time. Errors list what was expected, from the `First` sets.

One departure from the paper: it requires the left side of a sequence to be non-empty. We allow
an empty-able left side when its `First` and `FLast` miss the right side's `First` (the LL(1)
condition), so `optional(sign).then(number)` can be written. The recursion variable stays
guarded across such a left side. A brute-force test compares the parser with every derivation
of random grammars.

The compiler can only check a grammar it can see: written from these combinators at the top
level, or in top-level functions called there.

Not done: fusing the lexer into the parser (flap measures 2–7× from it), error recovery.
