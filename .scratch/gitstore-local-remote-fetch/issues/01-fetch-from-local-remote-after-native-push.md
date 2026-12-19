# Fetch from a local remote fails intermittently right after a native push

Status: resolved
Type: task

## Context

Upstream behavior, not a fork change. It was found while syncing upstream `dbe641f2` under [ADR-0035](../../../docs/adr/0035-sync-upstream-dbe641f2.md). Per [ADR-0003](../../../docs/adr/0003-minimize-fork-divergence.md) and [ADR-0004](../../../docs/adr/0004-minimal-fork-ci.md), it is recorded here instead of being patched in the fork. Prefer raising it upstream.

## Problem

`TestGitFastForwardPreflightsDirectoryConflictBeforeChangingConfig/directory_with_ignored_file` (`internal/store/git_workspace_test.go`, upstream `69607634` and `bc74887a`) fails intermittently. It failed 3 of 40 runs on clean upstream and 3 of 40 on the merged tree. The failing sync returns `encoding packfile: object not found` where the test expects a path-conflict error naming `remote.txt`.

The error text comes from go-git's in-process upload-pack server (`plumbing/transport/upload_pack.go`, `github.com/go-git/go-git/v6 v6.0.0-alpha.5`). The test's remote is a local directory, so `GitTokenStore.EnsureRepository` fetches through that server, immediately after the native `git push` wrote the new commit to the same remote. The server fails to find an object while it builds the pack. The cause inside go-git was not confirmed. The "empty directory" variant of the same test did not fail in these runs.

Production remotes are served by a real Git server, so this path is only known to affect local-path remotes.

## Intended implementation

Find why the in-process server misses an object that the native push just wrote. If the defect is in go-git, report it there and pick up the fix through a dependency update. If the store reuses stale repository state across the fetch, reopen it before fetching.

## Acceptance criteria

The test passes on every run under `-count=200`.

## Comments

Recorded from the fork CI failure on PR #24 (run `46159608168`). The fork's runtime is unchanged.

Upstream `51c650ab` disabled automatic maintenance on the bare test remote. The ignored-file case passed with `-count=200` during ADR-0040. This verifies the fixture repair without changing production fetch behavior.
