package utils

import (
	"errors"
	"testing"
)

func TestWrapError(t *testing.T) {
	base := errors.New("base")
	extra := errors.New("extra")

	result := WrapError(nil, base)
	if result != base {
		t.Errorf("WrapError(nil, base): want base, got %v", result)
	}

	result = WrapError(base, extra)
	if result == nil {
		t.Fatal("WrapError(base, extra): want non-nil")
	}
	if !errors.Is(result, base) {
		t.Error("WrapError: want base in chain")
	}
	if !errors.Is(result, extra) {
		t.Error("WrapError: want extra in chain")
	}
}

func TestSign(t *testing.T) {
	cases := []struct {
		n    int
		want int
	}{
		{5, 1},
		{-3, -1},
		{0, 0},
	}
	for _, c := range cases {
		if got := Sign(c.n); got != c.want {
			t.Errorf("Sign(%d): want %d, got %d", c.n, c.want, got)
		}
	}
}

func TestInt(t *testing.T) {
	t.Run("missing key returns default", func(t *testing.T) {
		v, err := Int(map[string]any{}, "k", 7)
		if err != nil || v != 7 {
			t.Errorf("want 7, nil; got %d, %v", v, err)
		}
	})
	t.Run("nil value returns default", func(t *testing.T) {
		v, err := Int(map[string]any{"k": nil}, "k", 3)
		if err != nil || v != 3 {
			t.Errorf("want 3, nil; got %d, %v", v, err)
		}
	})
	t.Run("int value", func(t *testing.T) {
		v, err := Int(map[string]any{"k": 42}, "k", 0)
		if err != nil || v != 42 {
			t.Errorf("want 42, nil; got %d, %v", v, err)
		}
	})
	t.Run("float64 value", func(t *testing.T) {
		v, err := Int(map[string]any{"k": float64(9)}, "k", 0)
		if err != nil || v != 9 {
			t.Errorf("want 9, nil; got %d, %v", v, err)
		}
	})
	t.Run("wrong type returns error", func(t *testing.T) {
		_, err := Int(map[string]any{"k": "bad"}, "k", 0)
		if err == nil {
			t.Error("want error for wrong type")
		}
	})
}

func TestUInt64(t *testing.T) {
	t.Run("missing key returns default", func(t *testing.T) {
		v, err := UInt64(map[string]any{}, "k", 5)
		if err != nil || v != 5 {
			t.Errorf("want 5, nil; got %d, %v", v, err)
		}
	})
	t.Run("nil value returns default", func(t *testing.T) {
		v, err := UInt64(map[string]any{"k": nil}, "k", 2)
		if err != nil || v != 2 {
			t.Errorf("want 2, nil; got %d, %v", v, err)
		}
	})
	t.Run("int value", func(t *testing.T) {
		v, err := UInt64(map[string]any{"k": int(10)}, "k", 0)
		if err != nil || v != 10 {
			t.Errorf("want 10, nil; got %d, %v", v, err)
		}
	})
	t.Run("uint64 value", func(t *testing.T) {
		v, err := UInt64(map[string]any{"k": uint64(99)}, "k", 0)
		if err != nil || v != 99 {
			t.Errorf("want 99, nil; got %d, %v", v, err)
		}
	})
	t.Run("float64 value", func(t *testing.T) {
		v, err := UInt64(map[string]any{"k": float64(7)}, "k", 0)
		if err != nil || v != 7 {
			t.Errorf("want 7, nil; got %d, %v", v, err)
		}
	})
	t.Run("wrong type returns error", func(t *testing.T) {
		_, err := UInt64(map[string]any{"k": "bad"}, "k", 0)
		if err == nil {
			t.Error("want error for wrong type")
		}
	})
}

func TestBool(t *testing.T) {
	t.Run("missing key returns default", func(t *testing.T) {
		v, err := Bool(map[string]any{}, "k", true)
		if err != nil || !v {
			t.Errorf("want true, nil; got %v, %v", v, err)
		}
	})
	t.Run("bool value", func(t *testing.T) {
		v, err := Bool(map[string]any{"k": false}, "k", true)
		if err != nil || v {
			t.Errorf("want false, nil; got %v, %v", v, err)
		}
	})
	t.Run("wrong type returns error", func(t *testing.T) {
		_, err := Bool(map[string]any{"k": "bad"}, "k", false)
		if err == nil {
			t.Error("want error for wrong type")
		}
	})
}

func TestString(t *testing.T) {
	t.Run("missing key returns default", func(t *testing.T) {
		v, err := String(map[string]any{}, "k", "def")
		if err != nil || v != "def" {
			t.Errorf("want def, nil; got %q, %v", v, err)
		}
	})
	t.Run("string value", func(t *testing.T) {
		v, err := String(map[string]any{"k": "hello"}, "k", "")
		if err != nil || v != "hello" {
			t.Errorf("want hello, nil; got %q, %v", v, err)
		}
	})
	t.Run("wrong type returns error", func(t *testing.T) {
		_, err := String(map[string]any{"k": 42}, "k", "")
		if err == nil {
			t.Error("want error for wrong type")
		}
	})
}

func TestStringSlice(t *testing.T) {
	t.Run("missing key returns default", func(t *testing.T) {
		def := []string{"x"}
		v, err := StringSlice(map[string]any{}, "k", def)
		if err != nil || len(v) != 1 || v[0] != "x" {
			t.Errorf("want default, nil; got %v, %v", v, err)
		}
	})
	t.Run("slice value", func(t *testing.T) {
		v, err := StringSlice(map[string]any{"k": []string{"a", "b"}}, "k", nil)
		if err != nil || len(v) != 2 {
			t.Errorf("want [a b], nil; got %v, %v", v, err)
		}
	})
	t.Run("wrong type returns error", func(t *testing.T) {
		_, err := StringSlice(map[string]any{"k": 42}, "k", nil)
		if err == nil {
			t.Error("want error for wrong type")
		}
	})
}

func TestUint64Slice(t *testing.T) {
	t.Run("missing key returns default", func(t *testing.T) {
		def := []uint64{1, 2}
		v, err := Uint64Slice(map[string]any{}, "k", def)
		if err != nil || len(v) != 2 {
			t.Errorf("want default, nil; got %v, %v", v, err)
		}
	})
	t.Run("[]uint64 value", func(t *testing.T) {
		v, err := Uint64Slice(map[string]any{"k": []uint64{3, 4}}, "k", nil)
		if err != nil || len(v) != 2 || v[0] != 3 {
			t.Errorf("want [3 4], nil; got %v, %v", v, err)
		}
	})
	t.Run("[]any with float64 elements", func(t *testing.T) {
		v, err := Uint64Slice(map[string]any{"k": []any{float64(5), float64(6)}}, "k", nil)
		if err != nil || len(v) != 2 || v[0] != 5 {
			t.Errorf("want [5 6], nil; got %v, %v", v, err)
		}
	})
	t.Run("[]any with int elements", func(t *testing.T) {
		v, err := Uint64Slice(map[string]any{"k": []any{int(7)}}, "k", nil)
		if err != nil || len(v) != 1 || v[0] != 7 {
			t.Errorf("want [7], nil; got %v, %v", v, err)
		}
	})
	t.Run("[]any with wrong element type", func(t *testing.T) {
		_, err := Uint64Slice(map[string]any{"k": []any{"bad"}}, "k", nil)
		if err == nil {
			t.Error("want error for wrong element type")
		}
	})
	t.Run("wrong type returns error", func(t *testing.T) {
		_, err := Uint64Slice(map[string]any{"k": "bad"}, "k", nil)
		if err == nil {
			t.Error("want error for wrong type")
		}
	})
}
