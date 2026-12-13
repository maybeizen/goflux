package model_test

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/maybeizen/goflux/model"
)

func TestParseSnowflake(t *testing.T) {
	valid := []struct {
		in   string
		want uint64
	}{
		{"0", 0},
		{"1", 1},
		{"1234567890123456789", 1234567890123456789},
		{strconv.FormatUint(math.MaxUint64, 10), math.MaxUint64},
	}
	for _, tc := range valid {
		got, err := model.ParseSnowflake(tc.in)
		if err != nil {
			t.Fatalf("ParseSnowflake(%q) unexpected error: %v", tc.in, err)
		}
		if got.Uint64() != tc.want {
			t.Fatalf("ParseSnowflake(%q) = %d, want %d", tc.in, got.Uint64(), tc.want)
		}
		if got.String() != tc.in {
			t.Fatalf("Snowflake.String() = %q, want %q", got.String(), tc.in)
		}
		if got.IsZero() != (tc.want == 0) {
			t.Fatalf("Snowflake(%d).IsZero() = %v, want %v", tc.want, got.IsZero(), tc.want == 0)
		}
	}

	invalid := []string{
		"",
		" ",
		"-1",
		"+1",
		"123abc",
		"12.34",
		"18446744073709551616",  // MaxUint64 + 1
		"999999999999999999999", // > 20 digits
	}
	for _, in := range invalid {
		_, err := model.ParseSnowflake(in)
		if !errors.Is(err, model.ErrInvalidSnowflake) {
			t.Fatalf("ParseSnowflake(%q) err = %v, want ErrInvalidSnowflake", in, err)
		}
	}
}

func TestSnowflakeTimestamp(t *testing.T) {
	epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	const offsetMS uint64 = 123456789
	sf := model.Snowflake(offsetMS << 22)
	got := sf.Timestamp(epoch)
	want := epoch.Add(time.Duration(offsetMS) * time.Millisecond)
	if !got.Equal(want) {
		t.Fatalf("Timestamp() = %v, want %v", got, want)
	}
}

func TestSnowflakeJSON(t *testing.T) {
	sf := model.Snowflake(9876543210987654321)
	b, err := json.Marshal(sf)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	if string(b) != `"9876543210987654321"` {
		t.Fatalf("MarshalJSON = %s, want quoted decimal string", b)
	}

	var decoded model.Snowflake
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("UnmarshalJSON valid string error: %v", err)
	}
	if decoded != sf {
		t.Fatalf("decoded = %d, want %d", decoded, sf)
	}

	// JSON null resets to zero.
	if err := json.Unmarshal([]byte(" null "), &decoded); err != nil {
		t.Fatalf("UnmarshalJSON null error: %v", err)
	}
	if !decoded.IsZero() {
		t.Fatalf("decoded after null = %d, want 0", decoded)
	}

	// Raw JSON numbers and invalid strings must fail.
	badInputs := []string{
		`1234567890123456789`,
		`"not-a-snowflake"`,
		`""`,
		`{}`,
		`true`,
	}
	for _, raw := range badInputs {
		var dst model.Snowflake
		err := json.Unmarshal([]byte(raw), &dst)
		if !errors.Is(err, model.ErrInvalidSnowflake) {
			t.Fatalf("UnmarshalJSON(%s) err = %v, want ErrInvalidSnowflake", raw, err)
		}
	}
}

func TestOptionalAndNullableJSON(t *testing.T) {
	type patchPayload struct {
		Name  model.Optional[string] `json:"name,omitzero"`
		Topic model.Nullable[string] `json:"topic,omitzero"`
		NSFW  model.Optional[bool]   `json:"nsfw,omitzero"`
	}

	// 1. All unset -> empty JSON object.
	p1 := patchPayload{
		Name:  model.Unset[string](),
		Topic: model.UnsetNullable[string](),
		NSFW:  model.Unset[bool](),
	}
	if p1.Name.IsSet() || !p1.Name.IsZero() {
		t.Fatal("expected unset Optional")
	}
	if _, ok := p1.Name.Value(); ok {
		t.Fatal("expected unset Optional.Value ok=false")
	}
	if p1.Topic.IsSet() || p1.Topic.IsNull() || !p1.Topic.IsZero() {
		t.Fatal("expected unset Nullable")
	}
	if _, ok := p1.Topic.Value(); ok {
		t.Fatal("expected unset Nullable.Value ok=false")
	}
	b1, err := json.Marshal(p1)
	if err != nil {
		t.Fatalf("marshal unset patch: %v", err)
	}
	if string(b1) != `{}` {
		t.Fatalf("unset patch JSON = %s, want {}", b1)
	}

	// Direct MarshalJSON on unset Optional / Nullable emits null.
	rawOpt, err := p1.Name.MarshalJSON()
	if err != nil || string(rawOpt) != "null" {
		t.Fatalf("unset Optional.MarshalJSON = %s, %v; want null, nil", rawOpt, err)
	}
	rawNull, err := p1.Topic.MarshalJSON()
	if err != nil || string(rawNull) != "null" {
		t.Fatalf("unset Nullable.MarshalJSON = %s, %v; want null, nil", rawNull, err)
	}

	// 2. Explicit zero value (false, "") and explicit null.
	p2 := patchPayload{
		Name:  model.Some(""),
		Topic: model.Null[string](),
		NSFW:  model.Some(false),
	}
	if !p2.Name.IsSet() || p2.Name.IsZero() {
		t.Fatal("expected set Optional")
	}
	if v, ok := p2.Name.Value(); !ok || v != "" {
		t.Fatalf("Name.Value = %q, %v", v, ok)
	}
	if !p2.Topic.IsSet() || !p2.Topic.IsNull() || p2.Topic.IsZero() {
		t.Fatal("expected explicit Null Nullable")
	}
	if _, ok := p2.Topic.Value(); ok {
		t.Fatal("expected Null.Value ok=false")
	}
	b2, err := json.Marshal(p2)
	if err != nil {
		t.Fatalf("marshal zero/null patch: %v", err)
	}
	want2 := `{"name":"","topic":null,"nsfw":false}`
	if string(b2) != want2 {
		t.Fatalf("zero/null patch JSON = %s, want %s", b2, want2)
	}

	// 3. Round-trip non-null Nullable value and unmarshal errors.
	p3 := patchPayload{
		Name:  model.Some("general"),
		Topic: model.NullableValue("welcome"),
	}
	if v, ok := p3.Topic.Value(); !ok || v != "welcome" {
		t.Fatalf("NullableValue.Value = %q, %v", v, ok)
	}
	b3, err := json.Marshal(p3)
	if err != nil {
		t.Fatalf("marshal p3: %v", err)
	}
	var decoded patchPayload
	if err := json.Unmarshal(b3, &decoded); err != nil {
		t.Fatalf("unmarshal p3: %v", err)
	}
	if v, ok := decoded.Name.Value(); !ok || v != "general" {
		t.Fatalf("decoded.Name = %q, %v", v, ok)
	}
	if v, ok := decoded.Topic.Value(); !ok || v != "welcome" {
		t.Fatalf("decoded.Topic = %q, %v", v, ok)
	}
	if decoded.NSFW.IsSet() {
		t.Fatal("decoded.NSFW should remain unset")
	}

	// Unmarshal explicit null into Nullable.
	var decodedNull patchPayload
	if err := json.Unmarshal([]byte(`{"topic":null}`), &decodedNull); err != nil {
		t.Fatalf("unmarshal null topic: %v", err)
	}
	if !decodedNull.Topic.IsNull() {
		t.Fatal("expected decodedNull.Topic.IsNull() == true")
	}

	// Unmarshal type mismatches must return errors.
	var badOpt model.Optional[int]
	if err := json.Unmarshal([]byte(`"not-an-int"`), &badOpt); err == nil {
		t.Fatal("expected error unmarshaling string into Optional[int]")
	}
	var badNull model.Nullable[int]
	if err := json.Unmarshal([]byte(`"not-an-int"`), &badNull); err == nil {
		t.Fatal("expected error unmarshaling string into Nullable[int]")
	}
}

func TestAPIError(t *testing.T) {
	body := []byte(`{"code":"INVALID_FORM_BODY","message":"Invalid Form Body","errors":[{"path":"content","code":"TOO_LONG","message":"Must be <= 2000 chars"}]}`)
	apiErr := model.DecodeAPIError(400, body)
	if apiErr.StatusCode != 400 || apiErr.Code != "INVALID_FORM_BODY" || len(apiErr.Errors) != 1 {
		t.Fatalf("unexpected decoded APIError: %+v", apiErr)
	}
	if got := apiErr.Error(); got != "fluxer api error 400 (INVALID_FORM_BODY): Invalid Form Body (1 field errors)" {
		t.Fatalf("Error() = %q", got)
	}

	// errors.Is matching by Code, StatusCode, both, and mismatches.
	if !errors.Is(apiErr, &model.APIError{Code: "INVALID_FORM_BODY"}) {
		t.Fatal("expected errors.Is match by Code")
	}
	if !errors.Is(apiErr, &model.APIError{StatusCode: 400}) {
		t.Fatal("expected errors.Is match by StatusCode")
	}
	if errors.Is(apiErr, &model.APIError{Code: "OTHER"}) {
		t.Fatal("unexpected errors.Is match for different Code")
	}
	if errors.Is(apiErr, &model.APIError{StatusCode: 404}) {
		t.Fatal("unexpected errors.Is match for different StatusCode")
	}
	if errors.Is(apiErr, &model.APIError{}) {
		t.Fatal("unexpected errors.Is match for empty APIError target")
	}
	if errors.Is(apiErr, errors.New("other")) {
		t.Fatal("unexpected errors.Is match for non-APIError")
	}

	// Non-JSON / empty error body fallback.
	fallback := model.DecodeAPIError(502, []byte("<html>Bad Gateway</html>"))
	if fallback.Code != "UNKNOWN_ERROR" {
		t.Fatalf("fallback.Code = %q, want UNKNOWN_ERROR", fallback.Code)
	}
	if got := fallback.Error(); got != "fluxer api error 502 (UNKNOWN_ERROR)" {
		t.Fatalf("fallback.Error() = %q", got)
	}

	// Message-only error and empty-code Error() fallback.
	msgOnly := &model.APIError{StatusCode: 403, Code: "MISSING_PERMISSIONS", Message: "Missing Permissions"}
	if got := msgOnly.Error(); got != "fluxer api error 403 (MISSING_PERMISSIONS): Missing Permissions" {
		t.Fatalf("msgOnly.Error() = %q", got)
	}
	emptyCode := &model.APIError{StatusCode: 500}
	if got := emptyCode.Error(); got != "fluxer api error 500 (UNKNOWN_ERROR)" {
		t.Fatalf("emptyCode.Error() = %q", got)
	}
}

func FuzzSnowflake(f *testing.F) {
	f.Add("0")
	f.Add("1234567890123456789")
	f.Add("18446744073709551615")
	f.Add("18446744073709551616")
	f.Add("")
	f.Add("-42")
	f.Add("abc")

	f.Fuzz(func(t *testing.T, input string) {
		sf, err := model.ParseSnowflake(input)
		if err != nil {
			return
		}
		b, err := json.Marshal(sf)
		if err != nil {
			t.Fatalf("MarshalJSON(%d) failed: %v", sf, err)
		}
		var roundTrip model.Snowflake
		if err := json.Unmarshal(b, &roundTrip); err != nil {
			t.Fatalf("UnmarshalJSON(%s) failed: %v", b, err)
		}
		if roundTrip != sf {
			t.Fatalf("round-trip mismatch: got %d, want %d", roundTrip, sf)
		}
	})
}
