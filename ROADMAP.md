# Roadmap

Learning plan for the TinyURL port. Finish Phase 1 completely before starting Phase 2.
Tag each stage in git (e.g. `v0.1-mvp`, `v0.2-tests`) so `git diff <old-tag> <new-tag>` shows what each topic changed.

After each Phase 2 step, ask: *did this make the code easier or harder to change?*

Two rules that make the plan worth anything:

- **Every unchecked item says what "done" means.** A topic without an outcome is a vibe, not a task.
- **One topic per commit, and the message names the topic.** Tags are only useful if the diff between them is one idea.

## State as of 2026-12-12

Phase 1 is effectively complete, but two Phase 2 topics (rate limiting, click events) landed before
`v0.1-mvp` was tagged, and there are no tags at all. So those topics cannot be measured — there is no
pre-topic diff to look at. Close this out before Phase 2:

- [x] Tag the current HEAD as `v0.1-mvp`, and accept in writing that rate limiting and click events
      arrived early and are therefore not measurable. Every Phase 2 item below gets a tag and a diff.
- [ ] Rename/clean history only if the attribution matters to you; otherwise do not rewrite, just tag forward.

## Phase 1: MVP (follow the tutorial)

- [x] Config struct loaded from env vars (with defaults) — `loadConfigs` / `getEnv`
- [x] go-redis client + startup ping (retry, then fail fast) — deviation from "fail fast" is deliberate:
      compose startup races make a bare fatal flaky. Record it (see *Decisions to record*).
- [x] Layers: repository → service → handler, wired in `main` — `container()` in `routes.go`
- [x] `POST` shorten endpoint: long URL in, short code out
- [x] `GET /{code}` redirect endpoint (404 when missing)
- [x] Short-code generation + collision handling — random base62 + DB unique constraint + retry loop
- [x] Graceful shutdown (`signal.NotifyContext` + `http.Server.Shutdown`)
- [x] Tag `v0.1-mvp`

## Phase 1.5: Hardening (after the tutorial, before Phase 2)

Not part of the tutorial. Tightens what the MVP already does.

- [x] **Cache-aside caching policy.** Redis is a read-through cache over PG, not the source of truth.
      Not covered by the original plan, but it is what the code does.
      Done when: the read path checks expiry/`is_active` on a cache hit or the key is invalidated on
      deactivate; a DB hit warms the cache; the 24h TTL cap has a stated reason.
      Result: DB hit warms Redis (`getURlValue`); TTL = min(expiry, 24h), so a cached key never outlives
      its link and no hit-path check is needed. Explicit invalidation deferred: only expiry deactivates
      links today. Add `DEL url:<code>` if a manual "deactivate now" path is ever added.
      TTL reason recorded under *Decisions to record*.
- [x] **Migrations + codegen as a topic.** goose + sqlc is the least obvious part of this port and the
      closest analogue to Flyway + JPA auto-DDL.
      Done when: you can explain why `SELECT *` is a liability here, and why the generated struct churns.
      Result: `GetUrlDataByShortCode` uses explicit columns, so sqlc generates a per-query row type.
      Changing it rippled through interface, service and test fake: the churn, seen first-hand. Fixed by
      an own type (`URLMetaData`, plain `time.Time`) mapped in the repository; `generated`, `pgtype` and
      `pgconn` are now imported only in `respository.go`. `CreateUrlData` still uses `RETURNING *`
      (contained: the repo maps it).
- [x] **Unit tests for the service using a fake store.**
      Done when: every service method has a happy path plus each error path, the collision-retry loop is
      covered (N failures then success, and always-fail → max iterations), and assertions include the
      returned value, not just the error.
      Result: `TestShorten`, `TestGetURL`, `TestShortenCachesUnderShortCode`, `TestShortenRetriesOnCollision`.
      `fakeStore` takes per-call errors (`insertErrs`) and records calls and aliases. The retry test checks
      attempt counts, a fresh 7-char code per attempt, no retry on non-duplicate errors, a 500 on give-up,
      and the returned value + cache key on success. Verified by breaking the loop on purpose (limit
      `>` → `>=`, retry on any error): both caught.
      Pinned as-is: `MAX_ITR = 3` gives 4 attempts (`count > MAX_ITR`), and the give-up error is an
      inline `errors.New("crossed max iteration")`, so tests can only assert "some error". Make it a
      sentinel if it ever needs matching.
      Not covered: `handleClickEvent`, a one-line pass-through to the repo; it is exercised for real in
      the Phase 2 integration tests.
- [x] **Error/response contract.** The `ResponsePayload` envelope exists; make it a stated contract.
      Done when: one place decides status ← error mapping, and it is tested at the handler level
      (e.g. alias taken → 409, not found → 404).
      Also done when: the public message is chosen separately from `err.Error()`, so errors can be
      wrapped (cause in logs) without changing what the client sees.
      Gap found (2026-12-23): sentinels did two jobs, internal signal *and* public text (`errorJson`
      sent `err.Error()`). Wrapping with `%w` to keep the cause leaked internals to the client.
      Result: the contract table lives in `errors.go`. `statusFor` returns `(message, status)` with its
      own public strings, so `err.Error()` never reaches the client. The `errorStatus` override is gone
      (a call-site bypass of the single place). `*PublicError{Status, Msg, Err}` with `Unwrap` is checked
      first via `errors.As`, so a service can bring a custom message without touching `statusFor`
      (Open/Closed). `readJson` wraps decode errors with `%w` again: cause in logs, clean text out.
      `ErrNotFound` and `ErrExpired` share one 404 message on purpose. `handler_test.go` covers every
      table row via `httptest` (real service over `fakeStore`), including the 500 path not leaking.
- [x] **Server hardening.** `http.Server` currently has no timeouts and the body is unbounded.
      Done when: `ReadHeaderTimeout`/`ReadTimeout`/`WriteTimeout` are set and the request body is limited.
      Result: timeouts set in `main.go` (plus `IdleTimeout`); `middleware.RequestSize(1 MB)` on `/api`.
      Note: the middleware only wraps the body; the limit surfaces as `*http.MaxBytesError` when the
      handler reads it.
- [x] **Request validation.** Unknown fields, oversized bodies, bad `expireBy` formats.
      Result: `readJson` stays generic: `DisallowUnknownFields` → `ErrUnknownField`, a second `Decode`
      after success rejects `{...}{...}` → `ErrSingleJson`, `*http.MaxBytesError` → `ErrMaxSize` (413).
      Field rules live in the service: the request DTO `ClnPayload` takes `expireBy` as a raw string,
      the service parses it with `time.Parse(time.RFC3339, ...)` (only when present, else the 30-day
      default) and maps to the typed `RequestPayload`. A bad format or past date → `ErrInvalidExpiry`.
      Why a string field: with `time.Time` the decode fails before the service ever runs, so the format
      check could only live in `readJson`, making it field-aware.
      Deferred on purpose: a `Validator` interface with `Valid()` + a field-error map in the response.
      Revisit when a second endpoint or a second tricky field shows up.
      Bug caught while refactoring: random-code links were cached under an empty Redis key (alias set
      on the wrong struct). `TestShortenCachesUnderShortCode` now guards it.

## Phase 2: Topics after the MVP (one at a time, in order)

Ordered so that each item has a testable baseline and the cheaper safety nets come first.

1. [ ] **Integration tests against real PG and Redis.** Not Redis alone — the real invariants
       (`short_code UNIQUE`, the `click_events` FK, the `is_active` update) live in PG.
       Done when: repo layer is exercised against real stores, via `testcontainers-go` or a compose-backed
       `//go:build integration` tag.

2. [x] **Dockerfile:** multi-stage build, run the app inside Compose.
       Done when: `docker compose up` serves the API with no host-side Go toolchain.
       Result: `tinyUrl.dockerfile` builds a static binary in a Go image and ships it on Alpine (~41 MB).
       Compose order: `postgres` healthy → one-shot `migrate` (official goose image, `db/migration` mounted)
       → `api`, gated by `service_completed_successfully`, so a failed migration blocks the app.
       Verified from an empty database, plus shorten → 201 and redirect → 302.
       `go.mod`/`go.sum` are copied before the code so dependency downloads stay cached, and
       `.dockerignore` keeps `db-data` out of the build context.

3. [ ] **CI:** GitHub Actions running `go build`, `go vet`, `go test -race`.
       Done when: a red build on a PR is visible before merge. This is what makes the
       *easier or harder to change* question answerable over time.

4. [ ] **Observability:** `log/slog` + request IDs.
       Done when: logs are structured (`slog`), carry a request ID from middleware through the service,
       and are contextual rather than `log.Printf` strings. Replaces the leftover debug prints.
       *(Spring analogue: Micrometer/Sleuth.)*

5. [ ] **Rate limiting:** in-memory first, then Redis-backed; two instances behind nginx to see why
       shared state matters.
       Note: `go-chi/httprate` was used early, which skipped the DIY lesson. Optionally redo it by hand
       for the concurrency practice: token bucket vs sliding window, per-key cleanup, unbounded map growth.
       Done when: you can explain why per-process limits degrade to N× the limit behind a proxy.

6. [ ] **Analytics, two parts.**
       (a) *Counter design:* `click_events` is an event log, and `urldata.click_count` exists but is never
       written. Decide: derive counts with `GROUP BY`, or maintain the counter column. Record why.
       (b) *Async writer:* move the click insert off the redirect path, using a bounded channel, a worker
       goroutine, `errgroup`, and a drain on shutdown. Highest learning-per-hour item on this list
       (channels, context cancellation, backpressure).

7. [ ] **301 vs 302 + cache semantics.** You redirect with 302, which is what makes click counting possible.
       Done when: the trade-off is written down, and cache TTL/invalidation from Phase 1 is revisited
       in light of it.

8. [ ] **Pool tuning + load test.** `pgxpool` `MaxConns`, why the DSN carries `connect_timeout=5`, and
       where the first saturation shows up. Pairs with rate limiting.

9. [ ] **Transactions.** No `pgx.Tx` usage anywhere yet, and `@Transactional` has no Go equivalent.
       Done when: a `Querier`-style interface is satisfied by both the pool and a tx, and a multi-write
       operation uses it.

10. [ ] **OpenAPI (spec-first):** write the spec, generate with `oapi-codegen`, serve docs
        (Swagger UI / Redoc); compare with the hand-written HTTP layer.

11. [ ] **Clean Architecture / DDD-lite:** move out of `package main`, fill `internal/`; judge honestly
        whether it helped at this size.
        Deliberately after item 10: refactoring has to absorb the generated transport layer too — that is
        the actual test of whether the architecture earns its cost.

## Parked (separate projects later)

- Sessions + CSRF: only if browser login is added (`scs` + RedisStore, `SameSite` cookies,
  `http.CrossOriginProtection`)
- Multi-module monorepo (`go.work`, `replace`): when building multiple services
- CQRS: larger projects with distinct read/write models
- gRPC / Protobuf: service-to-service communication

## Decisions to record (a paragraph each, `DECISIONS.md` or inline here)

- **Short codes:** random base62 + DB unique constraint + retry, rather than counter or hash. Say why, and
  what you give up (no guaranteed ordering, DB as the arbiter, birthday-bound at large row counts).
  Note `genBase64Str` is base62 — the name should not lie.
- **Retry-then-fatal on startup** instead of bare fail-fast.
- **302, not 301**, and what that means for caching and click accuracy.
- **24h TTL cap** on cached URLs. Chosen as a sensible default, not measured. Trade-off: longer TTL =
  more cache hits but more Redis memory and longer-lived stale entries; shorter = more PG reads.
  Short links get most clicks soon after creation, so 24h covers the hot window. Revisit with real
  hit rates during the Phase 2 load test (item 8).
- **`is_active` + `expires_at`:** two sources of truth for the same fact. Either justify the duplication or
  collapse it.

## What Spring gave me free, and what Go made me build

Fill this in as you go. It is the highest-value artifact of porting a tutorial instead of reading one.

- DI / bean wiring →
- Validation →
- Transaction management →
- Migration / schema management → Flyway ≈ goose (versioned SQL, Up/Down). No auto-DDL; schema is hand-written SQL.
- DTO ↔ entity mapping → sqlc generates structs from SQL (reverse of JPA). Own types + hand-written mapping in
  the repo stop generated-type churn at that layer. No MapStruct; a few lines per query.
- Exception → HTTP status (`@ControllerAdvice`) →
- Bean lifecycle / startup ordering →
- What I do *not* miss →

## References

- Mat Ryer, "How I write HTTP services in Go after 13 years": https://grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years/
- Alex Edwards, "Organising Database Access in Go": https://www.alexedwards.net/blog/organising-database-access
- Ben Johnson, "Standard Package Layout": https://www.gobeyond.dev/standard-package-layout/
- Go docs, "Organizing a Go module": https://go.dev/doc/modules/layout
- Three Dots Labs, "Repository pattern in Go": https://threedots.tech/post/repository-pattern-in-go/
- Three Dots Labs, "Introducing Clean Architecture": https://threedots.tech/post/introducing-clean-architecture/
- Wild Workouts example repo: https://github.com/ThreeDotsLabs/wild-workouts-go-ddd-example
