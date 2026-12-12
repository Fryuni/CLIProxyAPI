# Keep the failed credential's Retry-After for pinned mid-stream overloads

Status: needs-triage
Type: task

## Context

Upstream behavior, not a fork change. Automated review raised it on PR #25, the upstream `720de54a` sync ([ADR-0037](../../../docs/adr/0037-sync-upstream-720de54a.md)). Upstream `df35c451` added the code. Per [ADR-0003](../../../docs/adr/0003-minimize-fork-divergence.md), it is recorded here instead of being patched in the fork. Prefer raising it upstream.

## Problem

`annotateMidStreamOverloadRetryAfterAt` in `sdk/cliproxy/auth/conductor_selection.go` inspects the pool with `ignorePinned=true`. If any other credential is unblocked, it returns `&poolRetryAfterError{cause: err}` with no deadline, which drops the upstream Retry-After. A pinned request can only retry on the same overloaded credential, so its client may be told to retry right away. The terminal 502/503 path in the same file passes `ignorePinned=false`. It is not confirmed whether pinned requests reach this helper in a way that matters. Its callers are `conductor_stream.go` and the Responses WebSocket handler, and upstream's WebSocket replay failover for pinned continuations may be the intended behavior.

## Intended implementation

When the request is pinned, return the error unchanged or inspect with `ignorePinned=false`, unless the replay failover requires the current behavior.

## Acceptance criteria

A pinned request that fails mid-stream with a 502/503 and a Retry-After, while another credential is available, keeps the failed credential's Retry-After. Upstream's overload tests still pass.

## Comments

Reported on PR #25 at `sdk/cliproxy/auth/conductor_selection.go:3964`. The function is identical to upstream `720de54a`. The fork's runtime is unchanged.

Checked again at upstream `60c4f9a7` ([ADR-0038](../../../docs/adr/0038-sync-upstream-60c4f9a7.md)). The helper is unchanged. Upstream `187dc5e6f` also strips nested `error.headers` Retry-After values in `openai_responses_websocket_forward.go` when the pool decision is trusted, so on the WebSocket path a pinned client loses those values too.
