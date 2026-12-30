# Data layout and libraries: what was measured (2026-12-27)

Go 1.27.5, Apple silicon, 10 cores, on a loaded machine: compare the ratios, not the times.

## Layout of generated data

| Alternative | Measured against what is written now | Decision |
|---|---|---|
| A tagged union as one flat struct, not an interface over per-variant structs | same speed, 2.3× the memory, one allocation instead of 67,000 | keep interfaces |
| A list of records as one array per field | no gain summing one field of a million records; slower updating all fields | keep rows |

## Kernels

| Change | Before → after | Decision |
|---|---|---|
| `Min`/`Max`: built-in comparison, four at once, not a function per element | 8.8 → 0.18 ms per million | adopted |
| Integer `Dot` in one pass | 3.7 → 2.3 ms, no 8 MB temporary | adopted |
| Radix sort from 4,096 integers, unless nearly ordered either way | 69 → 22 ms per million; in the parallel sort of 5 million, 68 → 49 ms | adopted |
| Overflow checked by a flag at the end, not at each step | 2.2 → 2.5 ms | rejected |
| `simd` package (`GOEXPERIMENT=simd`), dot product | 2× over the four-accumulator loop `Dot` already uses | wait: the API is experimental and a width-dependent order would give different last digits on different processors |

Radix sorting loses about 8× to comparison sorting on sorted or reversed data, which is why
order is looked for first.

## Libraries

Nothing was added. No dependency was downloaded, so none was benchmarked directly.

- [zeebo/xxh3](https://github.com/zeebo/xxh3), [go-simd](https://go-simd.github.io/): fast hashing; no kernel here hashes much.
- [simd/archsimd and simd](https://go.dev/doc/go1.27) in Go itself: see the table.
- Worth measuring next, if a download is wanted: [tidwall/btree](https://github.com/tidwall/btree), a copy-on-write B-tree, against the dictionary's own tree.
