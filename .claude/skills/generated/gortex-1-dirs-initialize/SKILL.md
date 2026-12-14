---
name: gortex-1-dirs-initialize
description: "Work in the . +1 dirs · Initialize area — 9 symbols across 2 files (86% cohesion)"
---

# . +1 dirs · Initialize

9 symbols | 2 files | 86% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `src/initiator.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | log, Getenv, Fatal, os |
| `src/initiator.go` | api, port, Initialize, port, e |

## Entry Points

- `src/initiator.go::Initialize`

## Connected Communities

- **echo/v5 +1 dirs** (1 cross-edges)
- **routes** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-8")
explore(operation:"context", task:"understand . +1 dirs · Initialize", format:"gcx")
relations(operation:"usages", target:{symbol:"src/initiator.go::Initialize"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
