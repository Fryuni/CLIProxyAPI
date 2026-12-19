---
status: accepted
---

# Sync upstream dbe641f2 while keeping the fork delta

This merge brings 319 upstream commits (310 excluding merges), from `f5c5681a` to `dbe641f2`, into fork main at `aa5bcc9d`, its first parent. The fork keeps:

- its CI ([ADR-0004](0004-minimal-fork-ci.md)). Upstream's modified `pr-test-build.yml` stays deleted.
- its HTTP 500 retry-round behavior ([ADR-0005](0005-request-scoped-http-500-retry-rounds.md), [ADR-0006](0006-closed-network-errors-are-transport-failures.md), [ADR-0007](0007-select-prepared-candidates-for-delegated-strategies.md))
- its quota cache ([ADR-0023](0023-serve-plugin-quotas-from-a-background-refreshed-cache.md))
- bare names for Antigravity grouped models ([ADR-0036](0036-publish-antigravity-grouped-models-under-bare-names.md)), rebuilt on upstream's routing

Everything else is upstream's, following [ADR-0003](0003-minimize-fork-divergence.md). Upstream now implements two fork features, so the fork drops its own implementations:

- **GitHub Copilot ([ADR-0032](0032-serve-github-copilot-subscriptions-natively.md)):** upstream `7ae771fc` and later commits add a native `copilot` provider. Its `internal/auth/copilot` package occupies the same directory as the fork's. The fork removes its `github-copilot` provider and returns every file the provider touched to upstream's version. Existing `github-copilot` credentials must log in again with `--copilot-login`.
- **Antigravity grouped models ([ADR-0034](0034-unify-antigravity-grouped-models-by-reasoning-effort.md)):** upstream `2f86992c` routes each grouped model by its requested thinking level. Every file touched by the fork's version returns to upstream's version, including the five conflicted Antigravity executor files, `payload_finalizer.go`, both `antigravity_models.go` files, and `service_models.go`. Upstream publishes suffixed catalog IDs instead of the fork's bare group IDs, so [ADR-0036](0036-publish-antigravity-grouped-models-under-bare-names.md) keeps the bare IDs as built-in aliases.

Both ADRs are superseded and carry upstream implementation notes. Before the two features, the files they touched carried no other fork delta: each one matches upstream at the fork's previous base.

Conflicts in the retained delta and their resolutions:

- **`conductor.go`:** upstream changes `modelPoolOffsets` to a per-auth map and wraps the hook in `hookChain`. The fork keeps both and also keeps its `pluginBuiltinMixedOffsets` field.
- **`conductor_cooldown.go`:** upstream `applyAuthFailureState` no longer skips cooldown for TOS-violation errors. The fork keeps that condition and still returns the third value, which reports whether the failure installed the credential cooldown.

Upstream `69607634` fixes the [config-write atomicity ticket](../../.scratch/config-write-atomicity/issues/01-write-config-atomically.md) with a lock instead of the proposed temporary file and rename. Every config read and write now runs under one process-wide lock and an OS file lock, so a reload never reads a partially written file. The ticket is resolved. Every other open ticket was checked against the upstream diff and is unchanged. The Claude prompt-cache ticket and the reasoning-effort ordering ticket remain partly addressed, as before.

Under ADR-0004's test policy, fork CI exposes two new upstream flakes. `TestAIStudioExecutorClaudeMalformedFunctionCallCancelAfterErrorRecordsConductorFailure/stream_end` fails when the client cancels after the executor emits the visible error frame but before its error chunk reaches the conductor. The conductor then drops the failure instead of recording it. This is a runtime race, recorded as a [local ticket](../../.scratch/stream-cancel-after-error-result/issues/01-record-stream-failure-after-client-cancel.md) without patching the runtime.

`TestGitFastForwardPreflightsDirectoryConflictBeforeChangingConfig/directory_with_ignored_file` sometimes gets `encoding packfile: object not found` from go-git's in-process server when the store fetches from a local-path remote right after a native push. The cause inside go-git was not confirmed. It is recorded as a [local ticket](../../.scratch/gitstore-local-remote-fetch/issues/01-fetch-from-local-remote-after-native-push.md) without patching the runtime.

## Upstream implementation notes

Upstream `51c650ab` disables automatic Git maintenance on the test remote so a detached repack cannot race go-git's fetch. The ignored-file case passed 200 consecutive runs during ADR-0040.

## Evidence

On the merged tree, `go build ./...`, `go vet` of the conflicted packages, and `go test ./...` pass. Fork CI hit the AI Studio flake on its first run, the WebSocket flake from ADR-0033 on its second, and the gitstore flake on a later one. The AI Studio flake failed 8 of 50 runs on clean upstream and 9 of 50 on the merged tree. The gitstore flake failed 3 of 40 runs on each.
