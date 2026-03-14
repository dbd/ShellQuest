package registry_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/registry"
	specsclass "github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// --- ClassRegistry ---

func TestClassRegistry_RegisterAndGet(t *testing.T) {
	reg := registry.NewClassRegistry()
	spec := specsclass.Barbarian()
	if err := reg.Register(spec); err != nil {
		t.Fatalf("register: %v", err)
	}
	got, ok := reg.Get(types.ClassBarbarian)
	if !ok {
		t.Fatal("expected spec, got not-found")
	}
	if got.Key != types.ClassBarbarian {
		t.Errorf("key: expected ClassBarbarian, got %v", got.Key)
	}
}

func TestClassRegistry_Register_EmptyKey(t *testing.T) {
	reg := registry.NewClassRegistry()
	spec := specsclass.ClassSpec{}
	if err := reg.Register(spec); err == nil {
		t.Error("expected error for empty key")
	}
}

func TestClassRegistry_Register_Duplicate(t *testing.T) {
	reg := registry.NewClassRegistry()
	spec := specsclass.Barbarian()
	_ = reg.Register(spec)
	if err := reg.Register(spec); err == nil {
		t.Error("expected error for duplicate registration")
	}
}

func TestClassRegistry_MustRegister_Panics(t *testing.T) {
	reg := registry.NewClassRegistry()
	spec := specsclass.Barbarian()
	reg.MustRegister(spec)
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on duplicate MustRegister")
		}
	}()
	reg.MustRegister(spec)
}

func TestClassRegistry_Get_Missing(t *testing.T) {
	reg := registry.NewClassRegistry()
	_, ok := reg.Get(types.ClassBarbarian)
	if ok {
		t.Error("expected not-found for missing key")
	}
}

func TestClassRegistry_RegisterAll(t *testing.T) {
	reg := registry.NewClassRegistry()
	reg.RegisterAll()
	_, ok := reg.Get(types.ClassBarbarian)
	if !ok {
		t.Error("expected Barbarian after RegisterAll")
	}
}

// --- Registry.New ---

func TestRegistry_New(t *testing.T) {
	reg := registry.New()
	if reg == nil {
		t.Fatal("expected non-nil Registry")
	}
	_, ok := reg.Classes.Get(types.ClassBarbarian)
	if !ok {
		t.Error("expected Barbarian registered in new Registry")
	}
}
