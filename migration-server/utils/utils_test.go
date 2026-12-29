package utils_test

import (
	"strings"
	"testing"

	"github.com/HBulgat/migration-server/utils"
	"github.com/google/uuid"
)

func TestNewID_UsesUUIDv7WithPrefix(t *testing.T) {
	id1 := utils.NewID("gr")
	id2 := utils.NewID("gr")

	if !strings.HasPrefix(id1, "gr-") {
		t.Fatalf("expected prefix 'gr-', got %q", id1)
	}
	parsed, err := uuid.Parse(strings.TrimPrefix(id1, "gr-"))
	if err != nil {
		t.Fatalf("expected valid uuid after prefix, got %q: %v", id1, err)
	}
	if parsed.Version() != 7 {
		t.Fatalf("expected UUID version 7, got %d", parsed.Version())
	}
	if id1 == id2 {
		t.Fatalf("expected unique IDs, got duplicate %q", id1)
	}
}
