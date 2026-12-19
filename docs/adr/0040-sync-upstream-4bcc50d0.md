---
status: accepted
---

# Sync upstream 4bcc50d0 while keeping the fork delta

Merge 101 commits from upstream `60c4f9a7` through `4bcc50d0` into fork main `74fe8198`. Keep the fork's build-and-test workflow, request-scoped HTTP 500 retries, closed-network handling, prepared candidate selection and quota cache (ADRs 0004–0007 and 0023). Upstream's new issue-label workflow targets its own tracker.

Use the shared credential result implementation with the cooldown flag described in [ADR-0005](0005-request-scoped-http-500-retry-rounds.md), and initialize both the upstream session start time and the fork's delegated selection offsets. Use native Gemini family selection with the bare-only publication policy in [ADR-0036](0036-publish-antigravity-grouped-models-under-bare-names.md). Check variant-specific web search metadata on management candidates because those variants are hidden from the public catalog.

Upstream fixed the embedded GPT-5.5 audio entry, superseding [ADR-0039](0039-omit-audio-from-embedded-gpt-5-5-catalog.md).

Two upstream catalog assertions now distinguish a fallback alias from a synthesized family by its source. Only variants covered by a synthesized family are hidden. An independent bare model and its suffixed counterpart remain accessible together.

Two plugin cancellation tests checked the shutdown count before the host released the load token. Under ADR-0004 they now wait on the existing cleanup hook. A temporary slow-shutdown fixture reproduced both failures on upstream and passed with the change. The tests passed 1,000 runs each. The known AI Studio stream cancellation race from [ADR-0035](0035-sync-upstream-dbe641f2.md) reproduced twice in 50 runs on clean upstream and stays tracked there. Upstream's Git test fixture repair passed 200 runs.

The server build and `go test ./...` passed. Review found unchecked close errors in upstream test cleanups. These are test-only and remain upstream's under ADR-0003.

PR review exposed two plugin example validation defects. The inventory now explicitly lists all groups even when Make exports a selected group, and legacy executor envelope tests use the same build constraint as their definitions. The simple C example includes `stdint.h` for `uint8_t` so the v2-only build works independently. The grouped v2 check passed for Go, C and Rust.

The router example loses the terminal callback's HTTP status and retry delay after fallback. This is upstream example runtime behavior outside the fork's retry changes. Under ADRs 0003 and 0004, the [router ticket](../../.scratch/plugin-router-callback-status/issues/01-preserve-terminal-callback-errors.md) records the reproduction and intended fix. The first CI run failed on the already tracked AI Studio cancellation race.
