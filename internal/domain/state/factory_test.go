package state

import "testing"

func TestNewFactory_NilRegistries(t *testing.T) {
	f, err := NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f == nil {
		t.Fatal("expected non-nil factory")
	}
	if f.FeatureRegistry == nil {
		t.Error("expected FeatureRegistry to be populated")
	}
	if f.ItemRegistry == nil {
		t.Error("expected ItemRegistry to be populated")
	}
}
