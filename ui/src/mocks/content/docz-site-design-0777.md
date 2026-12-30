---
id: DESIGN-0777
title: "Rendering pipeline e2e fixture"
status: Draft
author: Donald Gifford
created: 2026-07-12
---
<!-- markdownlint-disable-file MD025 MD041 -->

# DESIGN 0777: Rendering pipeline e2e fixture

## Overview

> [!WARNING]
> Alert callouts render as admonitions.

```go internal/ingest/parse.go
func main() {}
```

## Goals and Non-Goals

### Goals

- A diagram inside a component draws as one anywhere else does.

  ```mermaid fig 1 - order flow
  flowchart TD
    A["<img src=x onerror=alert(1)>"] --> B[Consumer]
  ```

### Non-Goals

- Running anything a document wrote.

## Detailed Design

The same payload, but the diagram first tries to lift the protection that
neutralizes it.

```mermaid fig 2 - hostile front matter
---
config:
  htmlLabels: true
  securityLevel: loose
  flowchart:
    htmlLabels: true
---
flowchart TD
  C["<img src=x onerror=alert(2)>"] --> D[Sink]
```
