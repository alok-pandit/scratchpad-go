---
name: gortex-1-dirs-testhelloroute
description: "Work in the . +1 dirs · TestHelloRoute area — 14 symbols across 2 files (88% cohesion)"
---

# . +1 dirs · TestHelloRoute

14 symbols | 2 files | 88% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `src/routes/hello_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | NewRecorder, NewRequest, httptest |
| `src/routes/hello_test.go` | want, req, t, t, TestHelloRoute, ... |

## Entry Points

- `src/routes/hello_test.go::TestHelloRoute`
- `src/routes/hello_test.go::TestHelloRouteMissingName`

## Connected Communities

- **routes** (2 cross-edges)
- **handlers +1 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-7")
explore(operation:"context", task:"understand . +1 dirs · TestHelloRoute", format:"gcx")
relations(operation:"usages", target:{symbol:"src/routes/hello_test.go::TestHelloRoute"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
