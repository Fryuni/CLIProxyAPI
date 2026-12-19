---
status: accepted
---

# Sync upstream 4bcc50d0 while keeping the fork delta

Merge 101 commits from upstream `60c4f9a7` through `4bcc50d0` into fork main `74fe8198`. Keep the fork's build-and-test workflow, request-scoped HTTP 500 retries, closed-network handling, prepared candidate selection and quota cache (ADRs 0004–0007 and 0023). Upstream's new issue-label workflow targets its own tracker.

Use the shared credential result implementation with the cooldown flag described in [ADR-0005](0005-request-scoped-http-500-retry-rounds.md), and initialize both the upstream session start time and the fork's delegated selection offsets. Use native Gemini family selection with the bare-only publication policy in [ADR-0036](0036-publish-antigravity-grouped-models-under-bare-names.md). Check variant-specific web search metadata on management candidates because those variants are hidden from the public catalog.

Upstream fixed the embedded GPT-5.5 audio entry, superseding [ADR-0039](0039-omit-audio-from-embedded-gpt-5-5-catalog.md).
