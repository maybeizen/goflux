package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// ErrInvalidSnowflake is returned when a string or JSON value cannot be parsed
// as a valid unsigned 64-bit decimal Snowflake identifier.
var ErrInvalidSnowflake = errors.New("model: invalid snowflake")

// Snowflake is an unsigned 64-bit Fluxer entity identifier serialized as a
// decimal string on the wire to avoid IEEE-754 floating-point precision loss.
type Snowflake uint64

// ParseSnowflake parses a strict base-10 unsigned 64-bit integer string into a
// Snowflake. Empty strings, signs, whitespace, non-ASCII digits, and values
// exceeding math.MaxUint64 are rejected.
func ParseSnowflake(s string) (Snowflake, error) {
	if len(s) == 0 || len(s) > 20 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidSnowflake, s)
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("%w: %q", ErrInvalidSnowflake, s)
		}
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q: %w", ErrInvalidSnowflake, s, err)
	}
	return Snowflake(v), nil
}

// String returns the canonical base-10 string representation of the Snowflake.
func (s Snowflake) String() string {
	return strconv.FormatUint(uint64(s), 10)
}

// Uint64 returns the underlying uint64 value of the Snowflake.
func (s Snowflake) Uint64() uint64 {
	return uint64(s)
}

// IsZero reports whether the Snowflake is the zero value.
func (s Snowflake) IsZero() bool {
	return s == 0
}

// Timestamp extracts the millisecond timestamp embedded in the upper 42 bits
// of the Snowflake relative to the provided epoch, returning a UTC time.
func (s Snowflake) Timestamp(epoch time.Time) time.Time {
	ms := int64(uint64(s) >> 22)
	return epoch.UTC().Add(time.Duration(ms) * time.Millisecond)
}

// MarshalJSON encodes the Snowflake as a JSON decimal string.
func (s Snowflake) MarshalJSON() ([]byte, error) {
	return strconv.AppendQuote(nil, s.String()), nil
}

// UnmarshalJSON decodes a JSON decimal string (or JSON null as zero) into a
// Snowflake. Non-string JSON tokens such as raw numbers are rejected to catch
// wire contract drift and precision loss.
func (s *Snowflake) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*s = 0
		return nil
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return fmt.Errorf("%w: expected JSON string: %w", ErrInvalidSnowflake, err)
	}
	parsed, err := ParseSnowflake(raw)
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}
