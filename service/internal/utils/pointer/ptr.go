// Package ptr provides pointer helpers for optional values.
package pointer

func To[T any](value T) *T { return &value }

// Value returns the pointed-to value, or its zero value for a nil pointer.
func Value[T any](value *T) T {
	if value != nil {
		return *value
	}
	var zero T
	return zero
}
