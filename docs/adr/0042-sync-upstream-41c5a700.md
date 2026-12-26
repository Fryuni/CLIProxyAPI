---
status: accepted
---

# Sync upstream 41c5a700 while keeping the fork delta

Merge 89 upstream commits from `4bcc50d0` through `41c5a700` into fork main `bf3221b8`, retaining minimal CI, retry rounds, closed-network handling, prepared candidate selection, quota caching and bare Antigravity names (ADRs 0004–0007, 0023 and 0036), and keep upstream's stale feedback check alongside the HTTP 500 cooldown flag described in [ADR-0005](0005-request-scoped-http-500-retry-rounds.md).

Use upstream's deterministic ordering for the enabled offerings selected by [ADR-0041](0041-discover-enabled-model-offerings.md), and keep upstream's availability calculation for the new plugin catalog because it hides transiently suspended models that public discovery must still list. The sorting test uses a bounded forbidden response to exercise removal and reinsertion without hiding a transiently cooled offering.
