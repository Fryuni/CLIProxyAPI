# Preserve the final callback error in the Claude web search router example

Status: needs-triage
Type: task

## Context

[PR #27 review](https://github.com/Fryuni/CLIProxyAPI/pull/27#discussion_r4986766883) identified this upstream example issue at `4bcc50d0`. The sync keeps the runtime unchanged under [ADR-0003](../../../docs/adr/0003-minimize-fork-divergence.md).

## Reproduction

In `examples/plugin/claude-web-search-router/go`, invoke both executor methods through `wire.Handle` with `route: fallback`. Have each host model callback return a `*pluginabi.Error` with code `quota`, message `quota exhausted`, HTTP status 429 and a 13-second retry delay. A temporary test observed two callbacks per path. The synchronous failure had status and delay zero, and the stream close had no structured detail. The host cannot recover either value from the message.

## Intended implementation and acceptance criteria

Pass structured callback errors through `execute` and keep the error typed through `launchStream` and `closePluginStream`. Send the message and `error_detail` on stream close. Check both ABI paths, including the legacy callback and response envelopes that currently retain only code and message. Verify the final 429 and 13-second delay on both paths after fallback, preserving plain errors and successful closes.
