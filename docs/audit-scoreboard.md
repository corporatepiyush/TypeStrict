# Checks scored against real fixes (2026-12-28)

562 small bug and performance fixes from golang/go, etcd, Prometheus, CockroachDB and
VictoriaMetrics (shallow clones, read only). A check catches a fix when it reports more in the
changed files before the commit than after. A count can also fall because code was deleted,
so **introduced** (more after than before) is the noise to subtract.

**29 checks report more caught than introduced; together they catch 112 of 562 fixes.** Nothing
here shows a finding is usually right; that is the next section.

| Check | Caught | Introduced | Fixes where it still fires after |
|---|---|---|---|
| `send-without-escape` | 11 | 1 | 140 |
| `lock-not-released` | 9 | 0 | 14 |
| `field-guarded-elsewhere` | 14 | 6 | 68 |
| `append-unreserved` | 14 | 8 | 237 |
| `receive-without-escape` | 7 | 1 | 135 |
| `assertion-unchecked` | 16 | 12 | 252 |
| `string-grow` | 4 | 0 | 10 |
| `length-then-append` | 4 | 0 | 4 |
| `slow-call-in-hot-function` | 7 | 4 | 158 |
| `body-not-closed` | 3 | 0 | 1 |
| `else-after-return` | 4 | 2 | 144 |
| `index-repeated` | 3 | 1 | 85 |
| `error-not-wrapped` | 2 | 0 | 29 |
| `waitgroup-add-inside` | 2 | 0 | 5 |
| `sleep-to-wait` | 2 | 0 | 37 |
| `file-not-closed` | 2 | 0 | 9 |
| `blocking-while-locked` | 2 | 0 | 26 |
| `string-sliced` | 4 | 3 | 66 |
| `pointer-literal-in-loop` | 3 | 2 | 182 |
| `error-compared-with-equals` | 2 | 1 | 50 |
| `time-compared-with-equals` | 1 | 0 | 5 |
| `goroutine-never-stops` | 1 | 0 | 4 |
| `format-not-constant` | 1 | 0 | 2 |
| `system-call-per-item` | 1 | 0 | 16 |
| `part-of-parameter-returned` | 1 | 0 | 15 |
| `type-switch-small` | 1 | 0 | 75 |
| `connection-not-closed` | 1 | 0 | 0 |
| `use-after-close` | 1 | 0 | 7 |
| `loop-never-ends` | 1 | 0 | 7 |

## Precision on code that was never mined (2026-12-28)

700 packages drawn at random from 237 modules in the Go module cache, none of them mined.
Up to five random findings of each check were read by hand; "real" means a reviewer should ask
for a change. Five is a small sample: treat these as screening, not as rates.

| Check | Findings | Real of sample | Passes (two fixes or more, half real) |
|---|---|---|---|
| `lock-not-released` | 3 | 2 of 3 | yes |
| `file-not-closed` | 2 | 2 of 2 | yes |
| `body-not-closed` | 6 | 3 of 5 | yes |
| `error-not-wrapped` | 188 | 5 of 5 | yes, by convention (`%w`) |
| `string-grow` | 56 | 3 of 5, minor | yes |
| `write-error-ignored` | 13 | 2 of 5 | no |
| `append-unreserved` | 609 | 2 of 5, minor | no |
| `else-after-return` | 283 | 0 of 5 (style only) | no |
| `waitgroup-add-inside` | 2 | 0 of 2 | no |
| `field-guarded-elsewhere` | 100 | 0 of 5 | no |
| `send-without-escape` | 134 | 0 of 5 | no |
| `receive-without-escape` | 62 | 0 of 5 | no |
| `blocking-while-locked` | 8 | 0 of 5 | no |
| `length-then-append` | 14 | 0 of 5 | no: misses slices filled by index |
| `assertion-unchecked` | 711 | 0 of 5 | no |
| `slow-call-in-hot-function` | 378 | 0 of 5 | no |
| `sleep-to-wait` | 14 | 0 of 5 | no |
| `index-repeated` | 279 | 0 of 5 | no |

`go run . -proven` runs only the six that pass. The other checks are still there.

Two rules had faults that these samples showed, and were fixed: `popped-slot-kept` did not see a
slot cleared with a zero variable, and `sender-left-blocked` did not see another arm receiving.
Both were then measured on the 971 packages of the cache that neither draw had looked at, every
finding read:

| Check | Findings | Real | Passes |
|---|---|---|---|
| `sender-left-blocked` | 3 (two in one function) | 3 of 3 | yes |
| `popped-slot-kept` | 9 | 1 of 9: the slot does keep the pointer, mostly in short-lived stacks | no |

Faults found in other people's code on the way, read but not run:

- `github.com/spf13/afero` v1.15.0, `MemMapFs.Rename`: when `unRegisterWithParent` fails it
  returns with the write lock held, and the deferred `RUnlock` then panics.
- `golang.org/x/exp` (2026-09-08), `trace/flightrecorder.go`: returns with `ringMu` locked when
  the frequency event is missing.
- `golang.org/x/net` v0.55.0, `publicsuffix/gen.go`: a response body is not closed on a bad status.
- `github.com/open-dingtalk/dingtalk-stream-sdk-go` v0.9.1, `client/client.go`: `processLoop`
  closes the channels its goroutines send on when it returns, so a late send panics.
- `github.com/yeongaori/discordgo-fork`, `voice.go`: `waitUntilStatus` can leave its goroutine
  blocked on an unbuffered send after the context ends.

## Checks written from the fixes

Fourteen were written from the design half (271 fixes) and scored on the other 291, which had
not been read. They added 6 fixes on the design half and 3 on the other. Ten matched no fix, or
only one, and were removed; `popped-slot-kept`, `sender-left-blocked` and `write-error-ignored`
remain; of those `sender-left-blocked` passes the precision bar. After its fix it catches 3 of
the real fixes where it caught 4.

## By kind of fix

| Kind | Fixes | Caught |
|---|---|---|
| nil-check | 114 | 2% |
| add-lock | 65 | 16% |
| len-check | 56 | 12% |
| add-unlock | 50 | 28% |
| select-on-done | 50 | 40% |
| add-close | 49 | 14% |
| preallocate | 45 | 35% |
| err-returned | 34 | 5% |
| copy-slice | 25 | 8% |
| atomic-added | 25 | 16% |
| defer-unlock | 23 | 21% |
| recover-added | 18 | 0% |
| assert-ok | 18 | 88% |
| add-cancel | 15 | 6% |
| add-stop | 15 | 6% |
| waitgroup-add | 13 | 23% |
| map-ok | 13 | 7% |
| strconv-for-fmt | 11 | 45% |
| buffer-channel | 11 | 18% |
| zero-removed-slot | 11 | 0% |
| once-added | 10 | 0% |
| concat-for-sprintf | 9 | 44% |
| append-format | 8 | 0% |
| sync-pool | 8 | 12% |
| loop-var-copy | 7 | 14% |
| string-builder | 4 | 100% |
| errors-is | 2 | 50% |
| wrap-error | 1 | 100% |
| timer-for-after | 1 | 0% |

Kinds caught poorly mostly turn on intent the source does not state: which value can be nil,
what a lock is for. `field-guarded-elsewhere` was written for missing locks: it raises that row
from 1% to 16%, but every sample read on the standard library was not a fault.

To repeat: shallow clone the five repositories into one folder, then, in `tools/goaudit`:
`go run ./mine tag <clones> <records>`, `go run ./mine extract <clones> <records> <cases> 50`,
`go run . -fixes <cases>`.
