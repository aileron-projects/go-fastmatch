<!-- markdownlint-disable MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-fastmatch?sort=semver)](https://github.com/aileron-projects/go-fastmatch/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-fastmatch.svg)](https://pkg.go.dev/github.com/aileron-projects/go-fastmatch)
[![Test](https://github.com/aileron-projects/go-fastmatch/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-fastmatch/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-fastmatch)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-fastmatch)

</div>

# go-fastmatch

**Simple and fast wildcard pattern matching for Go.**

## Features

- **Fast**: about 3-4x faster than [path.Match](https://pkg.go.dev/path#Match), zero allocations
- **Simple**: supports only `*`, `?`, and `\` (escape)
- **General purpose**: not tied to paths; `*` also matches `/`
- **No runtime dependencies**: standard library only

Why another matcher?

- [path.Match](https://pkg.go.dev/path#Match) and [filepath.Match](https://pkg.go.dev/path/filepath#Match) are **specific** to (file) paths
- [regexp](https://pkg.go.dev/regexp) is fully featured but **slow** and verbose for simple wildcards

## Installation

```sh
go get github.com/aileron-projects/go-fastmatch
```

## Usage

```go
import "github.com/aileron-projects/go-fastmatch"

matched, err := fastmatch.Match(`Hello *!`, `Hello world !!`) // true, nil
```

### Syntax

```txt
pattern:
    { term }
term:
    '*'         matches any sequence of characters (including empty)
    '?'         matches any single character
    c           matches character c (c != '*', '?', '\\')
    '\\' c      matches character c
```

| Pattern     | Matches                        | Does not match   |
| ----------- | ------------------------------ | ---------------- |
| `Hello *!`  | `Hello world !!`, `Hello Go !` | `Hello world ??` |
| `f?o`       | `foo`, `f_o`                   | `fo`, `fooo`     |
| `*.txt`     | `a.txt`, `dir/a.txt`           | `a.txt.bak`      |
| `Hello \*!` | `Hello *!`                     | `Hello world !`  |

### Errors

The only error is [ErrBadPattern](https://pkg.go.dev/github.com/aileron-projects/go-fastmatch#ErrBadPattern),
returned when the pattern ends with an unescaped `\` (e.g. `foo\`).

### Differences from path.Match

|                                   | fastmatch       | path.Match      |
| --------------------------------- | --------------- | --------------- |
| `*` matches `/`                   | Yes             | No              |
| Character classes (`[a-z]`)       | No (literal)    | Yes             |
| `?` matches                       | a single byte   | a single rune   |

> [!NOTE]
> `?` matches a single **byte**, so a multi-byte UTF-8 character such as `あ` requires `???`.

## Benchmarks

Compared with `path.Match` and `filepath.Match` using the pattern in [match_benchmark_test.go](./match_benchmark_test.go).

```sh
go test -run=^$ -bench=. -benchmem
```

Example result (Apple M4, Go 1.26):

```txt
BenchmarkFastMatch-10        3545668     322.4 ns/op    0 B/op    0 allocs/op
BenchmarkPathMatch-10        1000000    1190   ns/op    0 B/op    0 allocs/op
BenchmarkFilepathMatch-10     984002    1169   ns/op    0 B/op    0 allocs/op
```

## Docs & Examples

- GoDoc: <https://pkg.go.dev/github.com/aileron-projects/go-fastmatch>
- Examples: [example_test.go](./example_test.go)
