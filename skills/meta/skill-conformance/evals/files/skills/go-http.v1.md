---
name: go-http
description: Standards for net/http handlers.
version: "1"
metadata:
  group: go
---

# Go HTTP

## Handler shape

Handlers are methods on a struct that holds their dependencies. No package-level state.

## Status codes

Map domain errors to status codes in one place in the handler, not in helpers.
