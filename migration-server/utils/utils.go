package utils

import (
	"time"

	"github.com/google/uuid"
)

func BoolToInt8(b bool) int8 {
	if b {
		return 1
	}
	return 0
}

func BoolPtrToInt8Ptr(b *bool) *int8 {
	if b == nil {
		return nil
	}
	v := BoolToInt8(*b)
	return &v
}

func Int8PtrToBoolPtr(v *int8) *bool {
	if v == nil {
		return nil
	}
	b := *v != 0
	return &b
}

func CoalesceTime(t, fallback time.Time) time.Time {
	if t.IsZero() {
		return fallback
	}
	return t
}

func NonNilSlice[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func Truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func NewID(prefix string) string {
	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}
	if prefix == "" {
		return id.String()
	}
	return prefix + "-" + id.String()
}
