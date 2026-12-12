---
status: accepted
---

# Sync upstream 720de54a while keeping the fork delta

This merge brings 161 upstream commits (154 excluding merges), from `dbe641f2` to `720de54a`, into fork main at `e47dda0f`, its first parent. The fork keeps:

- its CI ([ADR-0004](0004-minimal-fork-ci.md))
- its HTTP 500 retry-round behavior ([ADR-0005](0005-request-scoped-http-500-retry-rounds.md), [ADR-0006](0006-closed-network-errors-are-transport-failures.md), [ADR-0007](0007-select-prepared-candidates-for-delegated-strategies.md))
- its quota cache ([ADR-0023](0023-serve-plugin-quotas-from-a-background-refreshed-cache.md))
- bare names for Antigravity grouped models ([ADR-0036](0036-publish-antigravity-grouped-models-under-bare-names.md))

Everything else is upstream's, following [ADR-0003](0003-minimize-fork-divergence.md). Upstream implements none of these fork features.

Conflicts and their resolutions:

- **`conductor_execution.go`, round loops:** upstream records every attempted auth across rounds in `attemptedAuths`, and `ExecuteStream` now passes `streamCtx`, which carries the route providers. The fork keeps its `requestRetryAttempt` round tracker and builds its retry-round context on top of `streamCtx`.
- **`conductor_execution.go`, `*MixedOnce`:** upstream picks through `pickNextMixedWithLazyDiscovery`, which pins the committed Antigravity credential and retries after lazy catalog discovery. The fork calls it with its retry-round `selectionCtx` in all three paths.
- **`conductor_selection.go`, `pickNextMixed`:** upstream sends Decisions requests to the legacy picker. The fork keeps its condition that retry rounds also use the legacy picker, so both conditions apply.
- **`service_executionregistry_test.go`:** upstream `59b8369b` waits `homeLifecycleTestTimeout` (five seconds) for the resubscription, which covers the fork's repair from [ADR-0030](0030-sync-upstream-c5251b57.md). The fork takes upstream's test.

Upstream fixes three open tickets and part of a fourth, each checked against the code at `720de54a`:

- `e740a337` makes terminal WebSocket closes wait for an in-flight data write, which fixes the [post-commit 429 ticket](../../.scratch/responses-websocket-post-commit-429-close/issues/01-write-post-commit-429-before-closing.md).
- `bdf40d52` makes each Antigravity stream chunk use its own root-level usage, which fixes the [root-usage ticket](../../.scratch/antigravity-root-usage-metadata/issues/01-refresh-root-usage-per-chunk.md).
- `e673c3e9` adds a nanosecond timestamp to generated Gemini-to-Claude tool-use IDs, which fixes the [tool-ID ticket](../../.scratch/gemini-claude-tool-id-restart/issues/01-make-generated-tool-ids-unique-across-processes.md).
- `b90c5a58` lets a newer Antigravity credits refresh cancel an older one and removes the deadline from the v1alpha probe. The plain v1internal `loadCodeAssist` query still runs under `antigravityCreditsHintRefreshTimeout`, so the [credits deadline ticket](../../.scratch/antigravity-credits-refresh-deadline/issues/01-drop-response-deadline-on-post-refresh-credits.md) stays open with a note.

The first three tickets are resolved. Every other open ticket was checked against the upstream diff and is unchanged.

Under ADR-0004's test policy, `TestInPlaceByteWritesAreReviewed` fails on every run on clean upstream. Upstream `901b3aa6` adds a second `copy` to `claude_credential_identity.go`, writing a SHA-256 digest into a local UUID array, without updating the test's list of reviewed writes. The write touches no JSON payload, so the fork records it in that list. The runtime is unchanged.

Automated review of the merged upstream diff found three issues in upstream code. Each is recorded as a local ticket without patching the runtime:

- `ExplicitRequestSessionID` accepts Gemini cache IDs as conversation identities, so conversations that share a cache can share routing state (`daecdc90`, [ticket](../../.scratch/explicit-session-cache-id/issues/01-exclude-gemini-cache-ids-from-explicit-sessions.md)).
- A pinned request that fails mid-stream with a 502/503 can lose its credential's Retry-After while other credentials are available (`df35c451`, [ticket](../../.scratch/pinned-midstream-retry-after/issues/01-keep-retry-after-for-pinned-midstream-overload.md)).
- Antigravity login hides the cause of project and eligibility failures without logging it (`bdf40d52`, [ticket](../../.scratch/antigravity-login-eligibility-logging/issues/01-log-login-project-failure-cause.md)).

Review also flagged the 200 ms sleep that orders an upstream test in `antigravity_models_registration_test.go`. It has not failed in fork CI, so it is declined, not recorded, as in [ADR-0033](0033-sync-upstream-f5c5681a.md).

## Upstream implementation notes

Upstream lists the second `copy` in `claude_credential_identity.go` in the no-copy invariant test itself as of `60c4f9a7`. [ADR-0038](0038-sync-upstream-60c4f9a7.md) takes upstream's entry and drops the fork's.

## Evidence

On the merged tree, `go build ./...` and `go vet ./sdk/cliproxy/...` pass. `go test ./...` passes except `TestInPlaceByteWritesAreReviewed`, which fails identically on clean upstream and passes after the repair.
