package httpapi

// layoutDoc is a document carrying a region of every kind a component
// draws, so the layout route's answer exercises every facts schema.
const layoutDoc = `---
id: FW-0005
title: Laid out
status: Draft
author: Jane
created: 2026-03-04
---

# FW-0005: Laid out

<!--docz:overview:start-->
## Overview

A document with one region of every component.

<!--docz:overview:end-->

<!--docz:goals:start-->
### Goals

- One.
<!--docz:goals:end-->
<!--docz:non-goals:start-->
### Non-Goals

- Not this.
<!--docz:non-goals:end-->

<!--docz:scope:start-->
## Scope

<!--docz:in-scope:start-->
### In Scope

- This.
<!--docz:in-scope:end-->
<!--docz:out-of-scope:start-->
### Out of Scope

- Not that.
<!--docz:out-of-scope:end-->
<!--docz:scope:end-->

<!--docz:decision:start-->
## Decision

We use the one layout.
<!--docz:decision:end-->

<!--docz:consequences:start-->
## Consequences

<!--docz:positive:start-->
### Positive

- Good.
<!--docz:positive:end-->
<!--docz:consequences:end-->

<!--docz:alternatives:start-->
## Alternatives Considered

### Alternative A: Do nothing

Cheap.

### Alternative B: The model (chosen)

One model.
<!--docz:alternatives:end-->

<!--docz:risks:start-->
## Risks and Mitigations

| Risk | Likelihood | Impact | Mitigation |
| --- | --- | --- | --- |
| It breaks | Low | High | Tests |
<!--docz:risks:end-->

<!--docz:criteria:start-->
## Success Criteria

- ` + "`just test`" + ` passes.
<!--docz:criteria:end-->

<!--docz:prerequisites:start-->
## Prerequisites

- Access to the cluster.
<!--docz:prerequisites:end-->

## Implementation Phases

<!--docz:phase:start-->
### Phase 1: Build

<!--docz:tasks:start-->
#### Tasks

- [x] Done.
- [ ] Open.
- [ ] Later. **Deferred** — waits on the CLI.
- [ ] ~~Never~~ — skipped: nothing uses it.
<!--docz:tasks:end-->
<!--docz:criteria:start-->
#### Success Criteria

- It builds.
<!--docz:criteria:end-->
<!--docz:phase:end-->

<!--docz:findings:start-->
## Findings

### It is fast

Measured.
<!--docz:findings:end-->

<!--docz:conclusion:start-->
## Conclusion

**Answer:** Yes, it does.
<!--docz:conclusion:end-->

## Procedures

<!--docz:procedure:start-->
### Procedure 1: Deploy

<!--docz:steps:start-->
1. Build it.
   1. Compile.
<!--docz:steps:end-->
<!--docz:verification:start-->
- It answers.
<!--docz:verification:end-->
<!--docz:rollback:start-->
1. Revert.
<!--docz:rollback:end-->
<!--docz:procedure:end-->

## Troubleshooting

<!--docz:scenario:start-->
### Scenario: It will not start

**Symptom:** Nothing listens.

<!--docz:steps:start-->
1. Read the log.
<!--docz:steps:end-->
<!--docz:scenario:end-->

<!--docz:last-verified:start-->
## Last Verified

| Date | PR | Commit | Verified by | Notes |
| --- | --- | --- | --- | --- |
| 2026-03-04 | #1 | abc1234 | Jane | Fine |
<!--docz:last-verified:end-->

<!--docz:open-questions:start-->
## Open Questions

### 1. Which one?

- a. This one (recommended).
- b. That one.

> **Resolved 2026-03-04: (a).** This one.

### 2. And then?

- a. Nothing.
<!--docz:open-questions:end-->
`
