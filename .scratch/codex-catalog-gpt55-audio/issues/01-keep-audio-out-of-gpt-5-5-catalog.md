# Keep audio out of the embedded gpt-5.5 Codex client catalog entry

Status: resolved
Type: task

## Context

Upstream behavior, patched in the fork under [ADR-0039](../../../docs/adr/0039-omit-audio-from-embedded-gpt-5-5-catalog.md). Upstream `5fec95cf` (closing router-for-me/CLIProxyAPI#8036) removed the stale `audio` input modality from `gpt-5.5` and `gpt-6.2-sol` in `internal/registry/models/codex_client_models.json`, and added `TestEmbeddedCodexClientModelsCatalogOmitsAudioForGPT62SolAndGPT55`. Upstream `ffe3be24` regenerated the file and put `audio` back on `gpt-5.5`, so the test fails on every run at upstream `60c4f9a7`.

## Intended implementation

Upstream removes `audio` from the `gpt-5.5` entry again, or makes the catalog generator (`cmd/fetch_codex_models`) filter it, so a refresh cannot reintroduce it. Report this upstream; it has not been reported yet.

## Acceptance criteria

At upstream main, `go test -run TestEmbeddedCodexClientModelsCatalogOmitsAudioForGPT62SolAndGPT55 ./internal/registry/` passes. The fork then drops its patch and supersedes ADR-0039.

## Comments

Upstream `762ad7c3` removed the stale modality. ADR-0040 takes the upstream catalog and supersedes ADR-0039. No upstream report is needed.
