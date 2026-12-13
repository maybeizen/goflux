---
trigger: always_on
---
# Architecture and API contracts
- Keep root Session facade ergonomic; use small resource packages and acyclic dependencies. Models are leaves. Favor composition and explicit context.
- No global mutable config, token, endpoint, cache, rate limiter or transport. Per-instance sessions, safe defaults and replaceable interfaces at I/O boundaries.
- Fluxer docs, the instance schema and verified behavior take precedence over Discord/other SDKs. Document route/event/version/auth evidence before coding. No fictional compatibility features.
- Use typed request/response and event models; preserve omitted/null/zero distinctions, exact snowflakes and unknown values. Avoid unbounded goroutines, queues, retries or allocations. Never hold locks around callbacks or I/O waits.
- Keep public API changes deliberate; document behavior, errors, ownership, cancellation, concurrency and compatibility. ADR required for major architectural decisions.
