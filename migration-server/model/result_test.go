package model_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/HBulgat/migration-server/model"
)

func TestOK_EmptySliceSerializesDataAsEmptyArray(t *testing.T) {
	raw, err := json.Marshal(model.OK([]*model.GrayRule{}))
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	s := string(raw)
	if !strings.Contains(s, `"data":[]`) {
		t.Fatalf("expected JSON to contain \"data\":[], got %s", s)
	}
}
