package species

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestRegisterAll(t *testing.T) {
	r := feature.NewRegistry()
	if err := RegisterAll(r); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify Lucky factory is registered and can create a feature.
	f, err := r.NewWithParams(types.FeatureLucky, nil, feature.Ctx{})
	if err != nil {
		t.Fatalf("expected Lucky factory to be registered: %v", err)
	}
	if f == nil {
		t.Fatal("expected non-nil feature from Lucky factory")
	}
}
