---
status: superseded by ADR-0040
---

# Omit audio from the embedded gpt-5.5 Codex client catalog

Upstream `5fec95cf` removed the stale `audio` input modality from `gpt-5.5` in the embedded Codex client catalog (`internal/registry/models/codex_client_models.json`) and guards it with `TestEmbeddedCodexClientModelsCatalogOmitsAudioForGPT62SolAndGPT55`. Upstream `ffe3be24` regenerated the catalog and put `audio` back, so the test fails on every run at upstream `60c4f9a7`, and Codex clients that use the embedded catalog are offered audio input for `gpt-5.5` again.

The fork removes that one `audio` entry. This is a deliberate fork change under [ADR-0004](0004-minimal-fork-ci.md)'s exception for deterministic upstream test failures. The rest of the regenerated catalog, including the new `gpt-6.3-astra` entry, stays upstream's. The [local ticket](../../.scratch/codex-catalog-gpt55-audio/issues/01-keep-audio-out-of-gpt-5-5-catalog.md) records the report for upstream, which has not been filed yet. When upstream fixes the catalog, take its version and supersede this ADR.

## Upstream implementation notes

Upstream `762ad7c3` removes the stale audio entry. [ADR-0040](0040-sync-upstream-4bcc50d0.md) takes the upstream catalog unchanged. Upstream `4c9f73cd` also limits inherited template modalities to text and image while honoring explicit model declarations.

## Evidence

The test fails on clean upstream `60c4f9a7` and on the merged tree (`embedded gpt-5.5 input_modalities = [text image audio], want [text image]`). With the patch, `go test ./internal/registry/ ./internal/client/codex/...` passes.
