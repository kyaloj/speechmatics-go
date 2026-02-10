# Tasks: Local Appliance Support

## Phase 1: Auth Layer

- [X] T001: Add `NoAuth` struct to `client/auth.go` implementing `AuthProvider` (returns empty token)
- [X] T002: Add test for `NoAuth` in `client/auth_test.go`

## Phase 2: BatchClient Appliance Mode

- [X] T003: Add `ApplianceMode` field to `BatchClient` and option to set it
- [X] T004: Update `doRequest` to skip Authorization header when token is empty
- [X] T005: Add `generateJobID()` helper function (crypto/rand, alphanumeric, 24 chars)
- [X] T006: Update `SubmitJob` to add `job_info` form field and use generated job ID when in appliance mode
- [X] T007: Add tests for appliance mode SubmitJob in `client/batch_test.go`
- [X] T008: Add test for `generateJobID` in `client/batch_test.go`

## Phase 3: CLI Integration

- [X] T009: Add `--appliance` flag to `batch submit` command
- [X] T010: Update `runBatchSubmit` to create BatchClient with appliance mode when flag is set
- [X] T011: Update `resolveAuth` to return `NoAuth` when appliance mode
- [X] T012: Add CLI test for `--appliance` flag in `cmd/speechmatics/batch_test.go`

## Phase 4: Documentation & Validation

- [X] T013: Update README with local appliance usage section
- [X] T014: Update CLAUDE.md with appliance mode details
- [X] T015: Run `make ci` and ensure all tests pass with >= 80% coverage
