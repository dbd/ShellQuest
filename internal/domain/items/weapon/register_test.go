package weapon

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/items"
)

func TestRegisterWeapons(t *testing.T) {
	r := items.NewRegistry()
	if err := RegisterWeapons(r); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
