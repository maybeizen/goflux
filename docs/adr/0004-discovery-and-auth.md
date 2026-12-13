# ADR 0004: Instance Discovery, Credential Boundaries, and Security Controls

- **Status:** Accepted (Phase 0 baseline)
- **Date:** 2026-12-12
- **Sources:** `docs/research/fluxer-protocol.md`, `docs/research/ecosystem.md`, `.agents/rules/04-security-and-provenance.md`

## Context

Fluxer is a multi-instance platform supporting both the hosted service (`https://fluxer.com`, with `https://fluxer.app` redirecting to discovery) and self-hosted instances with optional URL path prefixes and varying feature flags.

## Decision

1. **Canonical discovery endpoint:** Resolve `GET <instance_origin>/.well-known/fluxer` (unversioned). Never send `Authorization` headers to the discovery request.
2. **Hosted default:** Default instance URL is `https://fluxer.com` when no override is configured. Resolve `endpoints.api_public` (appending `/v1` for REST calls, preserving any configured path prefix), `endpoints.gateway`, `endpoints.media`, `endpoints.static_cdn`, and `endpoints.invite`. Do not use `endpoints.api_client` or OpenAPI's `servers[0].url` (`web.fluxer.app`) for bots.
3. **Graceful self-hosted compatibility:** Treat optional discovery fields (`custom_badges_version`, `voice_origins`, `proxy_attachments_through_api`, `discovery_enabled`, etc.) as optional so older self-hosted builds decode cleanly.
4. **Strict credential boundary:**
   - Bot tokens are supplied explicitly via configuration/env, never committed or logged.
   - REST bot requests send `Authorization: Bot <token>` (case-sensitive) **only** to the validated discovered `api_public` origin (or explicit user-configured REST base URL). `GET /v1/gateway/bot` also sends `Authorization: Bot <token>`.
   - Gateway Identify/Resume sends the raw `<token>` (without `Bot ` prefix) **only** to the validated discovered Gateway origin.
   - Redirect policy: HTTP client refuses to forward `Authorization` or credential headers across host/scheme/port changes.
   - TLS policy: HTTPS (`https://`) and WSS (`wss://`) with system TLS verification are required by default. Plaintext `http://` / `ws://` is rejected unless explicitly enabled via a local-development opt-in option.
5. **Redaction:** Tokens, `Authorization` headers, webhook URLs/tokens, OAuth secrets, and LiveKit media grant tokens are redacted in all errors, logs, and diagnostic output.

## Consequences

- Prevents credential leakage on redirects, discovery calls, or misconfigured self-hosted discovery payloads.
- Supports self-hosted instances as first-class citizens without global mutable endpoints.
