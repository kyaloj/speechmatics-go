# Plan: Local Appliance Support

## Architecture

### Client Layer Changes

**client/auth.go** - Add `NoAuth` provider:
- New `NoAuth` struct implementing `AuthProvider`
- `GetToken()` returns empty string, nil error

**client/batch.go** - Add appliance mode:
- Add `ApplianceMode bool` field to `BatchClient`
- Add `NewBatchClientWithOptions` or modify `NewBatchClient` to accept options
- In `doRequest`: skip Authorization header when token is empty
- In `SubmitJob`: when `ApplianceMode` is true, generate alphanumeric job ID, add `job_info` form field, return generated ID instead of parsing response
- Add `generateJobID()` helper (alphanumeric, 24 chars using crypto/rand)

### CLI Layer Changes

**cmd/speechmatics/batch.go** - Add `--appliance` flag:
- When set, use `NoAuth` and set `ApplianceMode` on BatchClient

**cmd/speechmatics/config.go** - Update `resolveAuth()`:
- When appliance mode, return `NoAuth` provider

## File Changes

| File | Change |
|------|--------|
| `client/auth.go` | Add `NoAuth` struct |
| `client/batch.go` | Add `ApplianceMode`, `job_info` field, skip auth header when empty |
| `client/batch_test.go` | Tests for appliance mode submit |
| `client/auth_test.go` | Test for `NoAuth` provider |
| `cmd/speechmatics/batch.go` | Add `--appliance` flag |
| `cmd/speechmatics/config.go` | Handle appliance mode in `resolveAuth()` |
| `cmd/speechmatics/batch_test.go` | Test appliance flag wiring |
