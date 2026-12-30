# Harsh reviews

A review by a subagent that has not seen the work being done, told to find what is wrong.

## Rules for every review

- Only when asked for, and one at a time.
- A new reviewer starts with fresh context and fresh instructions.
- It works on the current code. One found reading old code is stopped, and resumed or replaced
  only when the fixes are in.
- Before it starts: features finished, documents and examples updated, profiles taken.
- A reviewer that is stopped is not restarted without being asked.
- What it reports is checked before it is acted on. Every finding is then fixed or written in
  [`issues.md`](../issues.md) with its reason.
- It minds the disk: programs compile to binaries of several megabytes each.

## The black-box review: a new user

It knows the language only from [the guide](guide.md), [the reference](reference.md) and the
existing examples.

- It never reads compiler, runtime or library-declaration code, generated Go, or past
  conversations.
- Where it cannot tell how to write something, it does not look in the code: it reports the gap
  and asks for the documents to be updated, then carries on. A gap found this way is the most
  valuable result, as is a message that does not tell a newcomer what to do.
- It works feature by feature, then in many combinations and permutations, in thousands of
  programs that achieve something.
- Each program must give the same output at `OPT=none`, `OPT=stmt,fuse,loops` and fully
  optimised, and pass plain `tsc`. A compiler crash or Go that does not build is always a defect.
- It looks hardest for old values changing: lists and dictionaries kept, aliased, captured or
  stored, then read after a new one was made.

Its workspace is a folder outside the repository holding the two documents, the examples and two
commands that run the compiler and `tsc`. This keeps the source out by instruction only: a real
sandbox is still to do.

## The code walk: performance and breakage

A reviewer that does read the code.

- It reads [performance.md](performance.md) and [data-oriented.md](data-oriented.md) first.
- It goes through every function from the parser to the last stage and reports every place a
  practice from either is not applied, allocation patterns in particular.
- It then does the same for the Go generated for a range of examples.
- It picks code at random and tries to break it.
