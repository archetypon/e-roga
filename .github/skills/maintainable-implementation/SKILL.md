---
name: maintainable-implementation
description: Apply when implementing or changing code in this repository. Favor idiomatic, reusable, maintainable solutions, avoid unnecessary boilerplate or abstractions, and keep changes strictly scoped to the user's request.
---

# Maintainable, focused implementation

## Scope & Decision Boundaries
- Keep changes strictly limited to what was requested, including only directly necessary integration and verification.
- Do not silently add adjacent features, speculative configurability, or optional product decisions.
- If a useful improvement lies outside the requested scope, briefly explain its value and ask before implementing it.
- State assumptions explicitly whenever requirements are ambiguous and materially affect behavior.

## Design & Reuse
- Prefer existing project patterns and clear, cohesive units over duplicated logic or one-off workarounds.
- Optimize for long-term readability; introduce interfaces or abstractions only when there is a concrete need (e.g., testing boundaries or multiple implementations).
- Do not generate speculative boilerplate, scaffolding, or documentation unless requested.

## Go Conventions
- Respect package boundaries (`cmd/` for entrypoints, `internal/` for private domain/application logic) and avoid circular or leaky dependencies.
- Handle and surface errors explicitly using idiomatic wrapping (`fmt.Errorf("...: %w", err)`); never swallow errors or hide failures behind silent fallbacks.
- Keep dependencies minimal; prefer the Go standard library unless an external package provides clear, justified value.

## Testing & Verification
- Add or update focused unit tests (preferring table-driven tests in Go) whenever introducing or changing behavior; avoid redundant tests for trivial getters or generated code.
- For integration tests that need persisted records, use SQL fixture files in the package-local `testdata/` directory and embed them with `//go:embed`; apply fixtures after creating the schema. Prefer this by default over building shared fixture records in Go. Construct records inline in Go when the operation under test is itself responsible for creating them.
- Before finishing, ensure modified code builds cleanly and passes existing formatting, linting, and test checks (`gofmt`, `go vet`, `go test ./...`).
