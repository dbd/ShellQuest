package types

import "testing"

func TestNewAreaID_NonZero(t *testing.T) {
	id := NewAreaID()
	if id == 0 {
		t.Error("NewAreaID: expected non-zero")
	}
}

func TestCurrentIDCounters_AndRestore(t *testing.T) {
	// Save current counters.
	a, fi, ci, sp, ii, ar := CurrentIDCounters()

	// Generate some new IDs to advance counters.
	NewActorID()
	NewFeatureInstanceID()
	NewAreaID()

	a2, fi2, _, _, _, ar2 := CurrentIDCounters()
	if a2 <= a {
		t.Errorf("actor counter did not advance: before=%d after=%d", a, a2)
	}
	if fi2 <= fi {
		t.Errorf("featureInstance counter did not advance: before=%d after=%d", fi, fi2)
	}
	if ar2 <= ar {
		t.Errorf("area counter did not advance: before=%d after=%d", ar, ar2)
	}

	// Restore.
	RestoreIDCounters(a, fi, ci, sp, ii, ar)
	ra, rfi, rci, rsp, rii, rar := CurrentIDCounters()
	if ra != a || rfi != fi || rci != ci || rsp != sp || rii != ii || rar != ar {
		t.Errorf("RestoreIDCounters did not restore: got (%d,%d,%d,%d,%d,%d), want (%d,%d,%d,%d,%d,%d)",
			ra, rfi, rci, rsp, rii, rar, a, fi, ci, sp, ii, ar)
	}
}
