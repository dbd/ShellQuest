package trace

import (
	"errors"
	"testing"
)

func TestLevel_String(t *testing.T) {
	cases := []struct {
		lvl  Level
		want string
	}{
		{Debug, "Debug"},
		{Info, "Info"},
		{Warn, "Warn"},
		{Error, "Error"},
		{Level(255), "Unknown"},
	}
	for _, c := range cases {
		if got := c.lvl.String(); got != c.want {
			t.Errorf("Level(%d).String(): want %q, got %q", c.lvl, c.want, got)
		}
	}
}

func TestErrorEvent(t *testing.T) {
	err := errors.New("boom")
	e := ErrorEvent("test", err)
	if e.Level() != Error {
		t.Errorf("level: want Error, got %v", e.Level())
	}
	if e.Kind() != "test" {
		t.Errorf("kind: want %q, got %q", "test", e.Kind())
	}
	if e.Fields["err"] != "boom" {
		t.Errorf("fields[err]: want %q, got %v", "boom", e.Fields["err"])
	}
}

func TestErrorEvent_NilError(t *testing.T) {
	e := ErrorEvent("niltest", nil)
	if e.Fields["err"] == nil {
		t.Error("fields[err]: want non-nil for nil error")
	}
}

func TestDebugEvent(t *testing.T) {
	e := DebugEvent("dbg", map[string]any{"k": "v"})
	if e.Level() != Debug {
		t.Errorf("level: want Debug, got %v", e.Level())
	}
	if e.Kind() != "dbg" {
		t.Errorf("kind: want %q, got %q", "dbg", e.Kind())
	}
	if e.Fields["k"] != "v" {
		t.Errorf("fields[k]: want %q, got %v", "v", e.Fields["k"])
	}
}

func TestEventRaw_Accessors(t *testing.T) {
	e := &EventRaw{
		Lvl:          Info,
		Scp:          "scope",
		Name:         "name",
		SpanId:       42,
		ParentSpanId: 7,
		EventType:    EventSpanStart,
	}
	if e.Scope() != "scope" {
		t.Errorf("Scope: want %q, got %q", "scope", e.Scope())
	}
	if e.Level() != Info {
		t.Errorf("Level: want Info, got %v", e.Level())
	}
	if e.Kind() != "name" {
		t.Errorf("Kind: want %q, got %q", "name", e.Kind())
	}
	if e.SpanID() != 42 {
		t.Errorf("SpanID: want 42, got %d", e.SpanID())
	}
	if e.ParentSpanID() != 7 {
		t.Errorf("ParentSpanID: want 7, got %d", e.ParentSpanID())
	}
	if e.Type() != EventSpanStart {
		t.Errorf("Type: want EventSpanStart, got %v", e.Type())
	}
	if e.SendToBridge() {
		t.Error("SendToBridge: want false")
	}

	e.SetSpanID(99)
	if e.SpanID() != 99 {
		t.Errorf("SetSpanID: want 99, got %d", e.SpanID())
	}
	e.SetParentSpanID(11)
	if e.ParentSpanID() != 11 {
		t.Errorf("SetParentSpanID: want 11, got %d", e.ParentSpanID())
	}
	e.SetType(EventInstant)
	if e.Type() != EventInstant {
		t.Errorf("SetType: want EventInstant, got %v", e.Type())
	}
}

func TestEventRaw_String(t *testing.T) {
	e := &EventRaw{Name: "myevent"}
	if e.String() != "myevent" {
		t.Errorf("String (no fields): want %q, got %q", "myevent", e.String())
	}
	e.Fields = map[string]any{"x": 1}
	if e.String() == "" {
		t.Error("String (with fields): want non-empty")
	}
}

func TestNopSink(t *testing.T) {
	s := NopSink{}
	s.Emit(&EventRaw{Name: "ignored"})
	if err := s.Close(); err != nil {
		t.Errorf("Close: want nil, got %v", err)
	}
	span, end := s.BeginSpan(&EventRaw{Name: "span"})
	if span == nil {
		t.Error("BeginSpan: want non-nil span sink")
	}
	if end == nil {
		t.Error("BeginSpan: want non-nil end func")
	}
	end(nil)
}

func TestCaptureSink(t *testing.T) {
	c := NewCaptureSink()
	if c.Count() != 0 {
		t.Errorf("initial Count: want 0, got %d", c.Count())
	}

	c.Emit(&EventRaw{Name: "a"})
	c.Emit(&EventRaw{Name: "b"})
	if c.Count() != 2 {
		t.Errorf("Count after 2 emits: want 2, got %d", c.Count())
	}

	c.Reset()
	if c.Count() != 0 {
		t.Errorf("Count after Reset: want 0, got %d", c.Count())
	}

	if err := c.Close(); err != nil {
		t.Errorf("Close: want nil, got %v", err)
	}
}

func TestCaptureSink_BeginSpan(t *testing.T) {
	c := NewCaptureSink()
	span, end := c.BeginSpan(&EventRaw{Name: "span-start"})
	if span == nil {
		t.Fatal("BeginSpan: want non-nil span")
	}
	span.Emit(&EventRaw{Name: "child"})
	end(map[string]any{"result": "ok"})

	if c.Count() < 2 {
		t.Errorf("want at least 2 events (start + end), got %d", c.Count())
	}
	if c.Events[0].Type() != EventSpanStart {
		t.Errorf("first event: want EventSpanStart, got %v", c.Events[0].Type())
	}
}

func TestRingBufferSink(t *testing.T) {
	r := NewRingBufferSink(4)

	if r.NextSeq() != 0 {
		t.Errorf("initial NextSeq: want 0, got %d", r.NextSeq())
	}

	for i := range 6 {
		r.Emit(&EventRaw{Name: string(rune('a' + i))})
	}

	if r.NextSeq() != 6 {
		t.Errorf("NextSeq after 6 emits: want 6, got %d", r.NextSeq())
	}

	all := r.All()
	if len(all) != 4 {
		t.Errorf("All: want 4 (capacity), got %d", len(all))
	}

	recent := r.Recent(2)
	if len(recent) != 2 {
		t.Errorf("Recent(2): want 2, got %d", len(recent))
	}
}

func TestRingBufferSink_Filter(t *testing.T) {
	r := NewRingBufferSink(10)
	r.Emit(&EventRaw{Name: "a", Lvl: Debug, Scp: "x"})
	r.Emit(&EventRaw{Name: "b", Lvl: Info, Scp: "y"})
	r.Emit(&EventRaw{Name: "c", Lvl: Warn, Scp: "x"})

	filtered := r.Filter("x", Debug)
	if len(filtered) != 2 {
		t.Errorf("Filter(x, Debug): want 2, got %d", len(filtered))
	}

	filtered = r.Filter("", Warn)
	if len(filtered) != 1 {
		t.Errorf("Filter('', Warn): want 1, got %d", len(filtered))
	}
}

func TestMultiSink(t *testing.T) {
	a := NewCaptureSink()
	b := NewCaptureSink()
	m := NewMultiSink(a, b)

	m.Emit(&EventRaw{Name: "ev"})
	if a.Count() != 1 {
		t.Errorf("sink a: want 1 event, got %d", a.Count())
	}
	if b.Count() != 1 {
		t.Errorf("sink b: want 1 event, got %d", b.Count())
	}

	if err := m.Close(); err != nil {
		t.Errorf("Close: want nil, got %v", err)
	}
}

func TestMultiSink_BeginSpan(t *testing.T) {
	c := NewCaptureSink()
	m := NewMultiSink(c)
	span, end := m.BeginSpan(&EventRaw{Name: "s"})
	if span == nil {
		t.Fatal("BeginSpan: want non-nil")
	}
	end(nil)
}

func TestBeginSpan(t *testing.T) {
	c := NewCaptureSink()
	start := &EventRaw{Name: "myspan", Lvl: Info}

	span, end := BeginSpan(c, start)
	if span == nil {
		t.Fatal("BeginSpan: want non-nil span")
	}

	spanID := start.SpanID()
	if spanID == 0 {
		t.Error("start event: want non-zero SpanID after BeginSpan")
	}
	if c.Events[0].Type() != EventSpanStart {
		t.Errorf("first event type: want EventSpanStart, got %v", c.Events[0].Type())
	}

	span.Emit(&EventRaw{Name: "child"})
	childSpanID := c.Events[len(c.Events)-1].SpanID()
	if childSpanID != spanID {
		t.Errorf("child span ID: want %d (parent), got %d", spanID, childSpanID)
	}

	end(nil)
	last := c.Events[len(c.Events)-1]
	if last.Type() != EventSpanEnd {
		t.Errorf("last event type: want EventSpanEnd, got %v", last.Type())
	}
}
