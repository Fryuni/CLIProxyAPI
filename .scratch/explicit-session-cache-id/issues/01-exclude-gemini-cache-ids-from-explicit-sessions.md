# Exclude Gemini cache IDs from explicit conversation identities

Status: needs-triage
Type: task

## Context

Upstream behavior, not a fork change. Copilot review raised it on PR #25, the upstream `720de54a` sync ([ADR-0037](../../../docs/adr/0037-sync-upstream-720de54a.md)). Upstream `daecdc90` added the code. Per [ADR-0003](../../../docs/adr/0003-minimize-fork-divergence.md), it is recorded here instead of being patched in the fork. Prefer raising it upstream.

## Problem

`ExplicitRequestSessionID` in `sdk/cliproxy/auth/session_resolver.go` says that user and cache identifiers can be shared by unrelated conversations and must not grant access to provider state. It filters `user:`, `pck:`, and `clientreq:` session IDs. It does not filter `geminicache:`, which `ExtractSessionInfo` (`sdk/cliproxy/session/info.go`) builds from a Gemini `cachedContent`/`cached_content` ID. Two independent conversations from one caller that reuse the same cache then share routing state. For single-user requests, `CopilotAutoRouter.Plan` appends the earlier conversation's recent prompts.

## Intended implementation

Treat `geminicache:` like the other shared prefixes: fall through to the conversation alias or `X-Client-Session-Id` instead of returning it.

## Acceptance criteria

Two requests that share a Gemini cache ID but have no explicit conversation ID resolve to no explicit session. A request with an explicit conversation alias still resolves to it.

## Comments

Reported by Copilot review on PR #25 at `sdk/cliproxy/auth/session_resolver.go:20`. The file is identical to upstream `720de54a`. The fork's runtime is unchanged.
