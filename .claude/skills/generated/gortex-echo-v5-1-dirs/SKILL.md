---
name: gortex-echo-v5-1-dirs
description: "Work in the echo/v5 +1 dirs area — 3 symbols across 2 files (92% cohesion)"
---

# echo/v5 +1 dirs

3 symbols | 2 files | 92% cohesion

## When to Use

Use this skill when working on files in:
- `external-call::dep:github.com/labstack/echo/v5/middleware`
- `src/app/app.go`

## Key Files

| File | Symbols |
|------|---------|
| `external-call::dep:github.com/labstack/echo/v5/middleware` | github.com/labstack/echo/v5/middleware |
| `src/app/app.go` | e, GetApp |

## Entry Points

- `src/app/app.go::GetApp`

## How to Explore

```
analyze(operation:"communities", id:"community-3")
explore(operation:"context", task:"understand echo/v5 +1 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"src/app/app.go::GetApp"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
