---
name: gortex-handlers-1-dirs
description: "Work in the handlers +1 dirs area — 11 symbols across 3 files (90% cohesion)"
---

# handlers +1 dirs

11 symbols | 3 files | 90% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `src/handlers/hello.go`
- `src/handlers/hello_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | json, string, Unmarshal |
| `src/handlers/hello.go` | c, GetHello, name |
| `src/handlers/hello_test.go` | closure@25, TestGetHello, t, tests, tt |

## Entry Points

- `src/handlers/hello_test.go::TestGetHello`
- `src/handlers/hello.go::GetHello`

## How to Explore

```
analyze(operation:"communities", id:"community-6")
explore(operation:"context", task:"understand handlers +1 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"src/handlers/hello_test.go::TestGetHello"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
