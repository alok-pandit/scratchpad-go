---
name: gortex-routes
description: "Work in the routes area — 4 symbols across 2 files (57% cohesion)"
---

# routes

4 symbols | 2 files | 57% cohesion

## When to Use

Use this skill when working on files in:
- `src/routes/hello.go`
- `src/routes/hello_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `src/routes/hello.go` | HelloRouter, g |
| `src/routes/hello_test.go` | e, newAPI |

## Entry Points

- `src/routes/hello_test.go::newAPI`
- `src/routes/hello.go::HelloRouter`

## How to Explore

```
analyze(operation:"communities", id:"community-5")
explore(operation:"context", task:"understand routes", format:"gcx")
relations(operation:"usages", target:{symbol:"src/routes/hello_test.go::newAPI"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
