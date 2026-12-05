# Log the cause of Antigravity login project and eligibility failures

Status: needs-triage
Type: task

## Context

Upstream behavior, not a fork change. Automated review raised it on PR #25, the upstream `720de54a` sync ([ADR-0037](../../../docs/adr/0037-sync-upstream-720de54a.md)). Upstream `bdf40d52` added the code. Per [ADR-0003](../../../docs/adr/0003-minimize-fork-divergence.md), it is recorded here instead of being patched in the fork. Prefer raising it upstream.

## Problem

In `sdk/auth/antigravity.go`, every non-context error from `FetchLoginProject` becomes the fixed message "project or account eligibility verification failed", and the cause is never logged. `completeAntigravityV8Login` in `internal/api/handlers/management/auth_files_provider_oauth.go` does the same for `errIdentity` and `errProject`. An operator can't tell an ineligible account from a temporary upstream failure, so they can't tell whether to retry or switch accounts.

## Intended implementation

Keep the generic user-facing message and log the error, which is already redacted, at warning level before returning it.

## Acceptance criteria

A failed login project or eligibility check logs its cause. The user-facing error is unchanged.

## Comments

Reported on PR #25 at `sdk/auth/antigravity.go:436`. Both files are identical to upstream `720de54a`. The fork's runtime is unchanged.
