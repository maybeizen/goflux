# ADR 0003: Data Models, Snowflake IDs, Optional/Nullable Fields, and Wire Errors

- **Status:** Accepted (Phase 0 baseline)
- **Date:** 2026-12-12
- **Sources:** `docs/research/fluxer-protocol.md`, `docs/research/discordgo.md`, `docs/research/disgo-fluxergo.md`

## Context

Fluxer's wire protocol uses decimal-string snowflakes (up to 64-bit unsigned integers), JSON PATCH payloads that distinguish omitted fields from explicit `null` and zero values, string-based REST error codes with flat validation errors, and evolving enum/event values across hosted and self-hosted server versions.

## Decision

1. **Snowflake (`model.Snowflake`):**
   - Underlying type `uint64` (exact 64-bit precision; never `float64`).
   - Wire representation: JSON decimal string (`"1234567890123456789"`). `MarshalJSON` emits a quoted decimal string (or `null`/error? `MarshalJSON` emits `"0"` for zero value; callers wanting omitted/null use `Optional[Snowflake]` or `Nullable[Snowflake]`). `UnmarshalJSON` accepts a JSON decimal string (rejecting empty strings, negative numbers, non-digits, whitespace, overflow > `math.MaxUint64`, and raw JSON numbers to enforce strict wire contract compliance; `null` sets zero value).
   - Provide `ParseSnowflake(string) (Snowflake, error)`, `String()`, `Uint64()`, `IsZero()`, and `Timestamp(epoch time.Time) time.Time` (parameterized by epoch rather than hardcoding Discord's epoch until Fluxer's snowflake epoch is officially documented and verified).
2. **Tri-state PATCH semantics (`model.Optional[T]` and `model.Nullable[T]`):**
   - `Optional[T]` represents a field that may be **omitted** or **present** with value `T` (distinguishing absent vs zero value like `false`, `0`, `""`).
   - `Nullable[T]` represents a field that may be **omitted**, **explicitly `null`**, or **present** with value `T` (required for PATCH endpoints that clear a field with `null`, e.g., clearing a channel topic or nickname).
   - Both provide `IsSet()`, `IsNull()` (for `Nullable`), `Value()`, constructors (`Some`, `Null`, `Unset`), and deterministic JSON marshaling/unmarshaling.
3. **REST API errors (`model.APIError` and `model.FieldError`):**
   - Fluxer uses stable string error codes (e.g., `MISSING_PERMISSIONS`, `INVALID_FORM_BODY`, `RESOURCE_LOCKED`), not Discord numeric codes.
   - `APIError` carries `StatusCode int`, `Code string`, `Message string`, `Errors []FieldError` (`Path`, `Code`, `Message`), `RetryAfter *float64`, `Global bool`, and `RawBody` (bounded, redacted). Implements `error` and supports `errors.As` / `errors.Is` matching by `Code` or sentinel errors.
4. **Forward compatibility:**
   - String/integer enums use typed Go definitions with documented constants; unknown values are preserved cleanly without failing unmarshaling.
   - Unknown Gateway dispatch event names are preserved as raw JSON envelopes rather than dropped or panicking.

## Consequences

- Guarantees lossless 64-bit IDs and prevents accidental field clearing on PATCH requests.
- Directly models Fluxer's actual error wire format (avoiding FluxerGo's broken numeric `JSONErrorCode int` bug).
