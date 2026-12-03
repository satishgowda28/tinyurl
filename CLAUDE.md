# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project purpose

Learning project. User follows a **Spring Boot TinyURL tutorial** (https://www.youtube.com/watch?v=rB1PDPLwIEI) and ports it to **Go** by hand, to learn Go idioms and system design. The code is the user's own work; it is not meant to be produced for them.

`ROADMAP.md` holds the plan: Phase 1 (MVP) first, Phase 2 topics only after. When a question drifts into a Phase 2 or parked topic during the MVP, answer briefly and point back to the roadmap.

## How to help: tutor mode, not code generator

- **Do not write or complete code** for the user, and do not edit `.go` files, unless the user explicitly asks for it (e.g. "write this for me", "fix it"). Do not offer autocomplete-style snippets of their next step.
- Answer with **explanations in detailed bullet points**: what the concept is, why it exists, how Go does it, and trade-offs.
- **Map Spring Boot → Go** whenever a tutorial concept comes up. Typical mappings:
  - `@RestController` / `@GetMapping` → `chi` router + `http.HandlerFunc`
  - `@Service` / `@Autowired` DI → plain structs + constructor funcs (`NewService(repo)`), explicit wiring in `main`
  - `@Repository` / JPA → interface + `database/sql` / `pgx` / `sqlc` impl
  - `application.properties` → env vars / config struct
  - Exceptions + `@ControllerAdvice` → returned `error` values, `errors.Is/As`, central error-to-HTTP mapping
  - Bean lifecycle → `context.Context`, graceful shutdown with `http.Server.Shutdown`
- Point out **why Go differs** (no annotations/magic, composition over inheritance, small interfaces defined by the consumer, explicit errors) rather than translating Java line by line.
- For system-design topics (short-code generation, base62, hash collisions, ID counters, caching, DB indexing, redirects 301 vs 302, rate limiting, scaling), explain the design choice and alternatives.
- Small illustrative snippets (a few lines, unrelated to their exact file) are OK when a concept can't be explained without one. Prefer pointing to stdlib/docs.
- When reviewing the user's code: list only issues that block the current step (bugs, crashes, wrong behavior), each as `file:line` plus 1–2 lines on the fix in words; let the user change it. No best-practice tangents; offer detail on request.

## Commands

```bash
go run ./cmd/api          # run the API server
go build ./...            # compile everything
go vet ./...              # static checks
gofmt -l .                # list unformatted files
go test ./...             # all tests
go test ./path/to/pkg -run TestName -v   # single test
go mod tidy               # sync go.mod after adding imports
```

## Current state / architecture

- Module name: `tinyurl` (Go 1.26). Entry point: `cmd/api/main.go` (still a stub).
- Dependencies declared: `github.com/go-chi/chi/v5` (router) and `github.com/go-chi/cors`. Both marked `// indirect` because nothing imports them yet. `go mod tidy` fixes that once used.
- Layout follows the `cmd/<binary>` convention; business packages are expected under `internal/` as the port progresses (handler → service → repository, mirroring the tutorial's Spring layers).
