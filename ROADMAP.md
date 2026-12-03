# Roadmap

Learning plan for the TinyURL port. Finish Phase 1 completely before starting Phase 2.
Tag each stage in git (e.g. `v0.1-mvp`, `v0.2-tests`) so `git diff <old-tag> <new-tag>` shows what each topic changed.

After each Phase 2 step, ask: *did this make the code easier or harder to change?*

## Phase 1: MVP (follow the tutorial)

- [ ] Config struct loaded from env vars (with defaults)
- [ ] go-redis client + startup ping (fail fast)
- [ ] Layers: repository (Redis) → service → handler, wired in `main`
- [ ] `POST` shorten endpoint: long URL in, short code out
- [ ] `GET /{code}` redirect endpoint (404 when missing)
- [ ] Short-code generation (counter + base62 vs hash; handle collisions)
- [ ] Graceful shutdown (`signal.NotifyContext` + `http.Server.Shutdown`)
- [ ] Unit tests for the service using a fake store
- [ ] Tag `v0.1-mvp`

## Phase 2: Topics after the MVP (one at a time, in order)

1. [ ] **Tests:** integration tests against real Redis
2. [ ] **Dockerfile:** multi-stage build, run the app inside Compose
3. [ ] **Rate limiting:** in-memory first (`x/time/rate`), then Redis-backed; run 2 instances behind nginx to see why shared state matters
4. [ ] **Caching / analytics:** click counts; 301 vs 302 trade-off; read-heavy vs write-heavy
5. [ ] **OpenAPI (spec-first):** write the spec, generate with `oapi-codegen`, serve docs (Swagger UI / Redoc); compare with the hand-written HTTP layer
6. [ ] **Clean Architecture / DDD-lite:** refactor layers; judge honestly whether it helped at this size
7. [ ] **Sessions + CSRF:** only if browser login is added (`scs` + RedisStore, `SameSite` cookies, `http.CrossOriginProtection`)

## Parked (separate projects later)

- Multi-module monorepo (`go.work`, `replace`): when building multiple services
- CQRS: larger projects with distinct read/write models
- gRPC / Protobuf: service-to-service communication

## References

- Mat Ryer, "How I write HTTP services in Go after 13 years": https://grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years/
- Alex Edwards, "Organising Database Access in Go": https://www.alexedwards.net/blog/organising-database-access
- Ben Johnson, "Standard Package Layout": https://www.gobeyond.dev/standard-package-layout/
- Go docs, "Organizing a Go module": https://go.dev/doc/modules/layout
- Three Dots Labs, "Repository pattern in Go": https://threedots.tech/post/repository-pattern-in-go/
- Three Dots Labs, "Introducing Clean Architecture": https://threedots.tech/post/introducing-clean-architecture/
- Wild Workouts example repo: https://github.com/ThreeDotsLabs/wild-workouts-go-ddd-example
