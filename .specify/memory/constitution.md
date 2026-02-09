<!--
Sync Impact Report
- Version change: N/A -> 1.0.0 (initial creation)
- Added principles: I through VII (all new)
- Added sections: Core Principles, Development Workflow,
  Git Branch Naming, Enforcement
- Templates requiring updates:
  - .specify/templates/plan-template.md: ✅ no changes needed
    (Constitution Check section already generic)
  - .specify/templates/spec-template.md: ✅ no changes needed
  - .specify/templates/tasks-template.md: ✅ no changes needed
  - .specify/templates/checklist-template.md: ✅ no changes needed
- Follow-up TODOs: None
-->

# Speechmatics Go Client Constitution

## MANDATORY READING

**This document is LAW. Every principle is REQUIRED, not optional.**

Before ANY work begins, you MUST:
1. Read this entire document
2. Understand each principle applies to YOUR current task
3. Plan how you will satisfy EACH requirement
4. If you cannot satisfy a requirement, STOP and inform the user

**Skipping requirements is NEVER acceptable.**

---

## Core Principles

### I. API Fidelity

The client library MUST faithfully mirror the Speechmatics API.
All structs, field names, and JSON serialization MUST match the
API's expected request/response formats exactly.

**Requirements:**
- JSON tags on all model structs MUST match the API's field names
- Nested config structures MUST mirror the API's JSON nesting
  (e.g., `transcription_config` nested inside job config)
- Enum-like values MUST use the API's exact strings
  (e.g., diarization uses `"speaker"`, not a boolean)
- Enabling features via empty config objects (e.g.,
  `sentiment_analysis_config: {}`) MUST be supported

**Checkpoint:**
- [ ] JSON output matches Speechmatics API docs
- [ ] No field name mismatches between Go structs and API
- [ ] Feature-enabling patterns match API conventions

---

### II. Test-First Development

**THIS IS NOT OPTIONAL. THIS IS MANDATORY.**

Test-Driven Development is the REQUIRED development approach:

1. **Write failing tests FIRST** - before ANY implementation code
2. **Implement minimum code** to make tests pass
3. **Refactor** while keeping tests green
4. **Achieve >= 80% coverage** before considering task complete

Tests MUST use `httptest.NewServer` for HTTP client testing and
mock WebSocket servers (via `gorilla/websocket` upgrader) for
real-time client testing. No real API calls in tests.

**Violations:**
- Writing implementation before tests = VIOLATION
- Skipping tests for "simple" code = VIOLATION
- Coverage below 80% = VIOLATION
- Tests that call the real Speechmatics API = VIOLATION

**Checkpoint before implementation:**
- [ ] Test file exists at `*_test.go`
- [ ] Tests run and FAIL (proving they test something)
- [ ] Only THEN may implementation begin

**Checkpoint after implementation:**
- [ ] All tests pass (`go test ./...`)
- [ ] Coverage >= 80% (`go test -cover ./...`)
- [ ] No skipped tests
- [ ] No placeholder assertions

---

### III. Integration Testing

Integration testing is REQUIRED for validating interactions
between client components and the Speechmatics API contract.

**Requirements:**
- All HTTP clients MUST have request/response contract tests
  validating headers, paths, and body serialization
- All WebSocket clients MUST have connection lifecycle tests
- All config structs MUST have JSON marshaling round-trip tests

**Checkpoint:**
- [ ] Contract tests validate HTTP method, path, headers, body
- [ ] WebSocket tests cover connect, send, receive, disconnect
- [ ] JSON serialization tests verify API-compatible output

---

### IV. Documentation First

**Documentation MUST exist before implementation begins.**

All features REQUIRE:
- Godoc comments on all exported types, functions, and methods
- Usage examples in package-level doc comments
- CLAUDE.md updated when architecture changes

**Violations:**
- "I'll document later" = VIOLATION
- "Code is self-documenting" = VIOLATION
- Missing Godoc on exported symbols = VIOLATION

**Checkpoint:**
- [ ] All exported symbols have Godoc comments
- [ ] Package doc includes usage examples
- [ ] CLAUDE.md reflects current architecture

---

### V. Quality Standards

All code MUST be production-ready. No exceptions.

**Required for ALL code:**
- Complete error handling with wrapped errors (`fmt.Errorf`
  with `%w` verb)
- Input validation at public API boundaries
- Proper resource cleanup (`defer resp.Body.Close()`,
  `defer conn.Close()`)
- Thread safety for concurrent access (mutex protection
  on shared state)

**Forbidden patterns:**
- `// TODO: implement` = VIOLATION
- `// FIXME` = VIOLATION
- Empty error handling (`if err != nil { }`) = VIOLATION
- Placeholder/mock implementations in non-test code = VIOLATION
- Exported functions without error returns where
  failure is possible = VIOLATION

**Checkpoint:**
- [ ] All error paths handled and wrapped
- [ ] All inputs validated
- [ ] No placeholder code
- [ ] Resources properly cleaned up
- [ ] `go vet ./...` passes clean

---

### VI. Concurrency Safety

The client library MUST be safe for concurrent use.

**Requirements:**
- All shared mutable state MUST be protected by sync primitives
- WebSocket write operations MUST use a write mutex
- Token caching MUST use RWMutex (read-heavy pattern)
- Goroutine lifecycles MUST be managed via context cancellation
  and sync.WaitGroup

**Checkpoint:**
- [ ] No data races (`go test -race ./...`)
- [ ] Mutex used for all shared mutable state
- [ ] Goroutines have clean shutdown paths
- [ ] Context cancellation propagated correctly

---

### VII. Idiomatic Go

All code MUST follow Go conventions and idioms.

**Requirements:**
- Follow effective Go naming (`NewClient`, not `CreateClient`)
- Use `error` return values, not panics
- Accept interfaces, return structs
- Use `context.Context` as first parameter for
  cancellable operations
- Keep packages focused: `client/` for clients, `models/`
  for data types

**Checkpoint:**
- [ ] `go vet ./...` passes
- [ ] Naming follows Go conventions
- [ ] No panics in library code
- [ ] Context threaded through cancellable operations

---

## Development Workflow

All development follows this specification-driven workflow:

```
1. User requirements      -> Spec created
2. Feature specification  -> Reviewed and approved
3. Implementation plan    -> Reviewed and approved
4. Task breakdown         -> Tasks created
5. TDD implementation     -> Tests FIRST, then code
6. Quality validation     -> Coverage, docs, vet
7. Commit                 -> Descriptive message
```

**Each phase has defined deliverables and approval gates.**

---

### Git Branch Naming

All branches MUST follow this naming convention:

| Branch Type | Pattern | Example |
|------------|---------|---------|
| Feature | `[###]-feature-name` | `002-unified-auth` |
| Bugfix | `fix/short-description` | `fix/batch-json-nesting` |
| Spec | `[###]-spec-name` | `001-speechmatics-go-client` |

**Requirements:**
- Feature branches use numeric prefix matching their spec
- Use lowercase with hyphens (kebab-case)
- Keep descriptions short but meaningful (3-5 words max)

**Checkpoint:**
- [ ] Branch follows naming convention
- [ ] Description is kebab-case and concise

---

## Enforcement

### Before Starting ANY Task

1. Read this constitution
2. Identify which principles apply (hint: most of them)
3. Plan how to satisfy each requirement
4. If unsure, ask the user - don't skip

### During Implementation

1. Follow TDD strictly (tests first)
2. Document as you go
3. Handle all error cases
4. No shortcuts, no deferrals

### Before Marking Task Complete

1. Tests pass with >= 80% coverage
2. Documentation complete
3. No TODOs or FIXMEs
4. `go vet ./...` passes
5. `go test -race ./...` passes

### If You're Tempted to Skip Something

**DON'T.**

The requirement exists for a reason. If you skip it:
- You create technical debt
- You fail the user
- You make future work harder
- You prove yourself unreliable

Do the work properly or tell the user you cannot.

---

**Version**: 1.0.0 | **Ratified**: 2025-02-09 | **Last Amended**: 2025-02-09
