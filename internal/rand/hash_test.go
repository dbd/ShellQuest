package rand

import "testing"

func TestHash_SamePartDifferentOrder(t *testing.T) {
	if Hash(123, 1, 2) == Hash(123, 2, 1) {
		t.Error("Hash should be unique for same vars and different order")
	}
}

func TestHash_Consistent(t *testing.T) {
	gold := uint64(6746496470019218689)
	for range 1000 {
		o := Hash(123, 1, 2)
		if o != gold {
			t.Errorf("Hash should return same value everytime given seed and input: got %d, expected %d", o, gold)
		}
	}
}

func TestHash_Zero(t *testing.T) {
	if Hash(123) == Hash(123, 0) {
		t.Error("Hash(seed) should not equal Hash(seed, 0)")
	}
}
