---
name: go-general
description: General Go standards for every package.
version: "1"
metadata:
  group: go
---

# Go general

## Context

Pass `context.Context` as the first parameter of any function that does I/O. Never store a
context in a struct field: a stored context outlives the request it belongs to.

## Panics

Library packages never call `panic` on a runtime error. Return the error and let the caller
decide.
