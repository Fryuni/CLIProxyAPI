---
status: accepted
---

# Sync upstream 60c4f9a7 while keeping the fork delta

This merge brings 101 upstream commits (95 excluding merges), from `720de54a` to `60c4f9a7`, into fork main at `4d43023d`, its first parent. The fork keeps:

- its CI ([ADR-0004](0004-minimal-fork-ci.md))
- its HTTP 500 retry-round behavior ([ADR-0005](0005-request-scoped-http-500-retry-rounds.md), [ADR-0006](0006-closed-network-errors-are-transport-failures.md), [ADR-0007](0007-select-prepared-candidates-for-delegated-strategies.md))
- its quota cache ([ADR-0023](0023-serve-plugin-quotas-from-a-background-refreshed-cache.md))
- bare names for Antigravity grouped models ([ADR-0036](0036-publish-antigravity-grouped-models-under-bare-names.md))

Everything else is upstream's, following [ADR-0003](0003-minimize-fork-divergence.md). Upstream implements none of these fork features.

Conflicts and their resolutions:

- **`conductor_selection.go`, `pickNextMixedLegacy`:** upstream `a44702ef` adds `skippedImageGenDisabled` where the fork declares its retry-round variables. The fork keeps both. Upstream's two new eligibility fields, `requireImageGeneration` and `globalImageGenDisabledAll`, are checked in `eligibility.allows` before the fork builds its retry-round clones, so delegated selection only sees candidates that pass them.
- **`nocopy_invariant_test.go`:** upstream now lists the second write in `claude_credential_identity.go` itself, which replaces the fork's entry from [ADR-0037](0037-sync-upstream-720de54a.md). The fork takes upstream's line, and ADR-0037 gets an upstream implementation note.

Upstream `a5f818fb` adds `TestAntigravityCatalogThinkingVariantsInheritStaticWebSearch`, which looks up `gemini-4-neon-xhigh` in the published catalog. The fork publishes that member as `gemini-4-neon` (ADR-0036), so the test fails on the merged tree and passes on clean upstream. The fork adds a test helper that also indexes each bare group model under its member ID. Every assertion stays the same, and the bare name still inherits web search.

Every open ticket was checked against the upstream diff. None is fixed. The Claude prompt-cache, reasoning-effort ordering, and HTTP 500 provenance tickets remain partly addressed, as before. The [pinned mid-stream Retry-After ticket](../../.scratch/pinned-midstream-retry-after/issues/01-keep-retry-after-for-pinned-midstream-overload.md) gets a note: upstream `187dc5e6` now also reconciles nested `error.headers` Retry-After values on the Responses WebSocket path, dropping them when another credential is ready.

Review of the interaction with the fork's delegated selection raised one more point. When a plugin scheduler delegates to a built-in strategy and no candidate remains, `pickViaBuiltinCandidates` returns `auth_not_found` instead of upstream's `image_generation_disabled`. It is declined because it cannot happen: image-disabled credentials are filtered out before delegation, and when that removes every candidate, `pickNextMixedLegacy` returns upstream's error first.

Upstream `ffe3be24` re-fetches the embedded Codex client catalog and adds `audio` back to `gpt-5.5`, which upstream `5fec95cf` had removed. `TestEmbeddedCodexClientModelsCatalogOmitsAudioForGPT62SolAndGPT55` then fails on every run, on clean upstream as well. [ADR-0039](0039-omit-audio-from-embedded-gpt-5-5-catalog.md) patches the catalog under ADR-0004's exception.

Upstream `8aaf875c` adds a `google-ultra` channel that publishes the bare `gemini-4-*` names. Copilot and Vertex already did, so a bare name can still rotate across providers, as before this sync.

Automated review on the PR raised two findings in upstream code that the fork carries unchanged. Both are declined:

- Meta's provider-wide pool sets `IdleConnTimeout` to 60 seconds (`d8981c87`, `3816fc97`). It only closes pooled connections that sit idle between requests, so it never limits an established request. The `AGENTS.md` timeout rule does not apply, and upstream chose the value to stay below the edge's 70-second close.
- A new upstream compaction test fixture (`089e8a9d`) writes raw bytes with `ojson.SetBytes` instead of through an `*ojson.Doc`. It is test-only style with no runtime effect, so under ADR-0003 the test stays upstream's.

## Evidence

On the merged tree with ADR-0039's patch, `go build ./...` and `go test ./...` pass. Before the test helper, `TestAntigravityCatalogThinkingVariantsInheritStaticWebSearch` failed on the merged tree and passed on clean upstream `60c4f9a7`.
