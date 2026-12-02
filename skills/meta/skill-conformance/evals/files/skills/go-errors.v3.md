---
name: go-errors
description: How Go code creates, compares and returns errors.
version: "2"
metadata:
  group: go
---

# Go errors

## Sentinel errors

Define sentinel errors at package level with `errors.New`, and compare against them with
`errors.Is`, never `==`, so wrapped errors still match.

## Panics

Never `panic(err)` to handle an error from a call. Return it to the caller.

## Wrapping

When adding context to an error, wrap it with `%w` in `fmt.Errorf`, never `%v` or `%s`, so
callers can still match it with `errors.Is` and `errors.As`.
