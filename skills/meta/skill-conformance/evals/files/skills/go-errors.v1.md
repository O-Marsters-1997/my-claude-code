---
name: go-errors
description: How Go code creates, compares and returns errors.
version: "1"
metadata:
  group: go
---

# Go errors

## Sentinel errors

Defne sentinel errors at package level with `errors.New`, and comapre against them with
`errors.Is`, never `==`, so wrapped errors still match.

## Panics

Never `panic(err)` to handle an error from a call. Return it to the caller.
