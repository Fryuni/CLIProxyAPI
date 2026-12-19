---
status: accepted
---

# Publish Antigravity grouped models under bare names

[ADR-0035](0035-sync-upstream-dbe641f2.md) replaced the fork's grouped-model code ([ADR-0034](0034-unify-antigravity-grouped-models-by-reasoning-effort.md)) with upstream's, which routes a grouped model to the member matching the requested thinking level. Upstream still publishes each family under one level-suffixed ID, such as `gemini-4-neon-xhigh`. The fork requires a grouped model to be listed only under its bare name, with the reasoning effort as a request option.

The fork adds a built-in `oauth-model-alias` per grouped Antigravity model, from the published member to the bare group name, for example `gemini-4-neon-xhigh` to `gemini-4-neon`. Everything else is upstream's alias and routing machinery:

- The catalog applies the built-in aliases together with the configured ones. A non-fork alias replaces the member, so only the bare name is listed. It keeps the member's reasoning levels, and its display name drops a trailing level label.
- The conductor's alias table includes them, so a request for `gemini-4-neon(low)` resolves to `gemini-4-neon-xhigh(low)`. Cooldowns, credits, and model states stay keyed by the member, as for any alias.
- Upstream's executor then switches the member to the variant for the requested level, from a model suffix or the request body.

A grouped member is a static Antigravity model whose ID ends in one of its own thinking levels. `gemini-3.8-flash-tiered` and `gpt-oss-120b-medium` therefore stay as they are, as do models without a suffix. The list is derived from the static registry, not from each account's `groupedModels`, because upstream publishes a single member per family and the account data is not available when the catalog is built from persisted hints. The alias table is rebuilt when a registry refresh changes the Antigravity catalog.

A configured alias that reuses a bare name keeps its own target. `oauth-excluded-models` still names members: excluding `gemini-4-neon-xhigh` removes `gemini-4-neon` from the catalog.

Two behaviors differ from ADR-0034. A request without a reasoning effort runs the published member, so `gemini-4-neon` and `gemini-4-hydrogen` default to `xhigh` and the others to `high`. ADR-0034 preferred `high`. The bare name's levels are the registry's, not the account's.

## Upstream implementation notes

Upstream `99df9c6d`, merged by [ADR-0040](0040-sync-upstream-4bcc50d0.md), publishes bare Gemini families alongside variants and resolves them against the credential's catalog. Use its eligible levels, exclusions and default order (high first) whenever a catalog is available. The fork hides covered level variants from the public list and keeps native candidates for management. Claude groups and static catalogs without an account snapshot still need the built-in aliases. Resolve those from the credential's published route so a global alias cannot override native selection.

## Evidence

`sdk/cliproxy/auth/antigravity_group_alias_test.go` and `sdk/cliproxy/antigravity_group_alias_test.go` cover the derived aliases, resolution through the conductor, the published catalog, and exclusion. On the merged tree, `go build ./...` and `go test ./...` pass.
