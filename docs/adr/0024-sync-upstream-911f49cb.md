---
status: accepted
---

# Sync upstream 911f49cb while keeping the fork delta

Merge commit `c5ce0173` brings 34 upstream commits, from `0d18d3b3` to `911f49cb`, into fork main at `6ba2140d`, its first parent. The fork keeps its CI ([ADR-0004](0004-minimal-fork-ci.md)), its HTTP 500 retry-round behavior ([ADR-0005](0005-request-scoped-http-500-retry-rounds.md), [ADR-0006](0006-closed-network-errors-are-transport-failures.md), [ADR-0007](0007-select-prepared-candidates-for-delegated-strategies.md)), and its plugin quota cache ([ADR-0023](0023-serve-plugin-quotas-from-a-background-refreshed-cache.md)). Everything else is upstream's, following [ADR-0003](0003-minimize-fork-divergence.md).

One region conflicted. In the auth-level failure branch of `MarkResult`, the fork records whether `applyAuthFailureState` installed a cooldown, and upstream now stamps its new cooldown watermark after the same call. The resolution keeps both.

Two upstream changes affect the retry bypass without conflicting textually:

- `35af74f9` stamps each upstream dispatch with an execution sequence. A success from a dispatch that predates a cooldown no longer clears that cooldown. A retry round dispatches after the HTTP 500 recorded its cooldown, so the retry's success still clears it. `TestExecutionPathsRetryHTTP500WithoutForwardingFailure` now also sends an ordinary, cooling HTTP 500 through execution, token counting, and stream establishment. It fails if the retry's success leaves the cooldown in place.
- `b946d54e` keeps a model's own failures in a separate layer beneath an active credential quota, and the model state still presents the quota. An HTTP 500 recorded under that quota therefore stays excluded from the bypass, as ADR-0005 requires. `TestHTTP500RetryRoundDoesNotBypassCredentialQuotaWrap` covers this.

Upstream also implements work the fork had recorded. `a19a8ecd` makes the same two catalog-model test repairs as [ADR-0022](0022-sync-upstream-0d18d3b3.md), so those test files now match upstream. `1631875b` implements the intended fix of the [config-reload ticket](../../.scratch/config-reload-hash-race/issues/01-record-applied-config-hash.md), which is now resolved. ADR-0005 and ADR-0022 carry upstream implementation notes. Every other superseded decision, deferred finding in [ADR-0021](0021-defer-review-findings-without-expanding-the-fork.md), and open ticket was checked against the upstream diff and is unchanged. That includes the two remaining HTTP 500 provenance gaps.

Under ADR-0004's test policy, two upstream tests that fork CI runs fail intermittently on clean upstream. Both have runtime causes, so each is recorded as a local ticket and neither the runtime nor the test is patched:

- `TestResponsesLateInterruptDoesNotPoisonNextCreate`: an interrupt sent right after a turn's terminal event can be misrouted to the local HTTP interrupt path ([ticket](../../.scratch/responses-late-interrupt-race/issues/01-reject-interrupts-after-terminal-event.md)).
- `TestPutOpenAICompatConcurrentWithAuthFieldsPatch_Issue6559`: a watcher auth reload can revert a newer management PATCH, and the test asserts before asynchronous model registration completes ([ticket](../../.scratch/auth-file-patch-lost-update/issues/01-fence-watcher-auth-updates-against-management-writes.md)). In one CI run, both management requests also returned 404, probably because a reload applied a partially written config without its secret key ([ticket](../../.scratch/config-write-atomicity/issues/01-write-config-atomically.md)).

The three `TestCodexWebsockets_KeepalivePingDuringUpload_*` tests had a defect inside the tests themselves, which fork CI exposed. Their fake server answered and closed the connection as soon as the pong arrived, without waiting for the client's request. If the client was descheduled after the test hook released its write, the client's reader saw the close first, and the write failed with `use of closed network connection`. In the session variant, the executor's resend then ran the hook again and panicked on a closed channel, which aborts the whole package. Each fake server now waits for the client's payload before responding, and the assertions are unchanged.

Automated review of the merged upstream diff found three defects in upstream code. Each is recorded as a local ticket for the same reason, without patching the runtime or the translator:

- Gemini-to-Claude tool-use IDs come from a process-local counter, so they can repeat after a restart or across replicas ([ticket](../../.scratch/gemini-claude-tool-id-restart/issues/01-make-generated-tool-ids-unique-across-processes.md)).
- A re-created plugin auth file that parses to zero auths suppresses the queued delete, leaving the old credential active ([ticket](../../.scratch/auth-file-empty-snapshot-delete/issues/01-treat-empty-auth-snapshots-as-definitive.md)).
- Model-registration fences ignore credential state, so a stale plugin update can roll back refreshed tokens ([ticket](../../.scratch/registration-fence-credential-version/issues/01-fence-plugin-registration-on-credential-state.md)).

`TestCodexClientModelsApplyPatchRouting` also fails, but only when its package runs more than once in one process (`-count` above 1). An earlier iteration's WebSocket test leaves a `gpt-5.4` registration behind. Fork CI runs each test once, so this is not recorded.

## Upstream implementation notes

Upstream `c4c1d43e`, `d5816d5e`, and `d69962e4`, merged by [ADR-0026](0026-sync-upstream-8289ec4c.md), implement the intended fix of the [auth-file lost-update ticket](../../.scratch/auth-file-patch-lost-update/issues/01-fence-watcher-auth-updates-against-management-writes.md). Watcher updates now carry a digest of the file bytes they parsed and are dropped when the file has changed since, and management PATCHes edit the auth under the manager's lock. `TestPutOpenAICompatConcurrentWithAuthFieldsPatch_Issue6559` passed 1,000 of 1,000 runs on the merged tree, and that ticket is resolved. The late-interrupt ticket and the three review-finding tickets are unchanged upstream.

Upstream `9717e325`, merged with `dbb70621` and recorded by [ADR-0030](0030-sync-upstream-c5251b57.md), implements the intended fix of the [late-interrupt ticket](../../.scratch/responses-late-interrupt-race/issues/01-reject-interrupts-after-terminal-event.md). The forward loop deactivates the local interrupt before writing a terminal event, and the Codex WebSocket session rejects interrupts that do not target its running response. `TestResponsesLateInterruptDoesNotPoisonNextCreate` passes 300 of 300 runs, and that ticket is resolved.

Upstream `23e31fe2`, merged by [ADR-0031](0031-sync-upstream-1aaf56bc.md), repairs the three `TestCodexWebsockets_KeepalivePingDuringUpload_*` tests the same way: each fake server waits for the client's payload before it responds. The fork takes upstream's tests.

Upstream `e673c3e9`, merged by [ADR-0037](0037-sync-upstream-720de54a.md), implements the intended fix of the [tool-ID ticket](../../.scratch/gemini-claude-tool-id-restart/issues/01-make-generated-tool-ids-unique-across-processes.md). Generated Gemini-to-Claude tool-use IDs now take the Antigravity form `<tool>-<UnixNano>_<counter>`, and upstream `functionCall.id` values are kept. That ticket is resolved.

## Evidence

Upstream [`35af74f9`](https://github.com/router-for-me/CLIProxyAPI/commit/35af74f9), [`b946d54e`](https://github.com/router-for-me/CLIProxyAPI/commit/b946d54e), [`a19a8ecd`](https://github.com/router-for-me/CLIProxyAPI/commit/a19a8ecd), and [`1631875b`](https://github.com/router-for-me/CLIProxyAPI/commit/1631875b). Each new regression case fails under a temporary mutation: reusing a stale execution sequence for the retry dispatch, or removing the bypass's quota exclusion. The late-interrupt test failed 6 of 300 runs on clean `911f49cb` and 2 of 300 on clean `0d18d3b3`. The `Issue6559` test failed 2 of 100 runs on clean `911f49cb`; instrumented runs on the merged tree showed both causes in the ticket. The keepalive tests and the executor they exercise are identical to upstream. Holding the client for 50 ms after the pong reproduced the CI error every time, or the panic in the session variant. With the repair, the same delay passed 60 of 60 runs, and normal runs passed 300 of 300.
