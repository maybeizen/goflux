# Security Policy

## Reporting a Vulnerability

Please report security vulnerabilities responsibly directly to the project owner (Briar) rather than opening a public issue with exploit details, live tokens, or private server data.

Include:
- Affected package(s) and commit SHA or release version
- Clear reproduction steps (using offline fixtures or synthetic data)
- Impact assessment (e.g., credential leakage, redirect token forwarding, DoS/unbounded allocation, race condition)

## Security Guarantees & Design Boundaries

- **Credentials:** Bot tokens, webhook tokens, OAuth2 secrets, and LiveKit media grants are supplied explicitly by the caller and are never logged, committed, or included in error strings.
- **Transport:** TLS verification is enabled by default. Plaintext `http://` / `ws://` is rejected unless explicitly enabled for local development. Credentials are never sent to `/.well-known/fluxer` discovery or forwarded across cross-origin redirects.
- **Bounds:** HTTP response bodies, WebSocket frames (16,384-byte client cap), decompression streams, retry attempts, rate-limit bucket tables, and dispatch queues are bounded.
- **Bot-only scope:** GoFlux does not support user-account automation (self-bots), rate-limit evasion, or CAPTCHA bypass.
