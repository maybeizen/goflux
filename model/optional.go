package model

import (
	"bytes"
	"encoding/json"
)

// Optional represents a JSON field that distinguishes between omitted (unset)
// and present (including zero values such as false, 0, or "").
//
// Use the `json:"field,omitzero"` struct tag so unset Optional fields are
// omitted when marshaling PATCH payloads.
type Optional[T any] struct {
	set   bool
	value T
}

// Some returns a set Optional containing v.
func Some[T any](v T) Optional[T] {
	return Optional[T]{set: true, value: v}
}

// Unset returns an unset Optional.
func Unset[T any]() Optional[T] {
	return Optional[T]{}
}

// IsSet reports whether the Optional has a value set.
func (o Optional[T]) IsSet() bool {
	return o.set
}

// IsZero reports whether the Optional is unset. This satisfies encoding/json's
// `omitzero` struct tag so unset fields are omitted while set zero values are
// preserved.
func (o Optional[T]) IsZero() bool {
	return !o.set
}

// Value returns the stored value and true if set, or the zero value of T and
// false if unset.
func (o Optional[T]) Value() (T, bool) {
	return o.value, o.set
}

// MarshalJSON encodes the inner value when set, or JSON null when unset.
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.set {
		return []byte("null"), nil
	}
	return json.Marshal(o.value)
}

// UnmarshalJSON decodes data into the inner value and marks the Optional set.
func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	o.value = v
	o.set = true
	return nil
}

// Nullable represents a tri-state JSON field that distinguishes between
// omitted (unset), explicitly null, and present with value T.
//
// Use the `json:"field,omitzero"` struct tag so unset Nullable fields are
// omitted while explicitly null fields marshal as `null`.
type Nullable[T any] struct {
	set   bool
	null  bool
	value T
}

// NullableValue returns a set, non-null Nullable containing v.
func NullableValue[T any](v T) Nullable[T] {
	return Nullable[T]{set: true, value: v}
}

// Null returns a set Nullable whose wire representation is JSON null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{set: true, null: true}
}

// UnsetNullable returns an unset Nullable.
func UnsetNullable[T any]() Nullable[T] {
	return Nullable[T]{}
}

// IsSet reports whether the field was explicitly set (to either null or a
// non-null value).
func (n Nullable[T]) IsSet() bool {
	return n.set
}

// IsNull reports whether the field was explicitly set to null.
func (n Nullable[T]) IsNull() bool {
	return n.set && n.null
}

// IsZero reports whether the field is unset. When used with `json:",omitzero"`,
// unset fields are omitted while explicit Null() values marshal as `null`.
func (n Nullable[T]) IsZero() bool {
	return !n.set
}

// Value returns the stored value and true only when the field is set and
// non-null.
func (n Nullable[T]) Value() (T, bool) {
	if !n.set || n.null {
		var zero T
		return zero, false
	}
	return n.value, true
}

// MarshalJSON encodes JSON null when unset or explicitly null, or the inner
// value otherwise.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if !n.set || n.null {
		return []byte("null"), nil
	}
	return json.Marshal(n.value)
}

// UnmarshalJSON decodes JSON null as Null() or decodes a non-null JSON value
// into T, marking the Nullable set.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		var zero T
		n.value = zero
		n.null = true
		n.set = true
		return nil
	}
	var v T
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	n.value = v
	n.null = false
	n.set = true
	return nil
}
