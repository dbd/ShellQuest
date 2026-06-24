package trace

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"time"
)

func BeginSpan(parent Sink, start Event) (span Sink, end func(fields map[string]any)) {
	spanID := start.SpanID()
	if spanID == 0 {
		spanID = NewSpanId()
	}
	parentID := start.ParentSpanID()

	// Force this to be a proper span-start boundary.
	start.SetSpanID(spanID)
	start.SetParentSpanID(parentID)
	start.SetType(EventSpanStart)

	// Emit the header/boundary.
	parent.Emit(start)

	// Return a wrapper sink that stamps SpanID onto child events.
	ss := &spanSink{
		parent: parent,
		spanID: spanID,
		// Note: parentSpanID here is only for the boundary events (start/end).
		// Child events will get SpanID=spanID; they typically don't need ParentSpanID.
		parentSpanID: parentID,
	}

	end = func(fields map[string]any) {
		// Emit a span-end boundary. Use EventRaw so we don't need to clone `start`.
		parent.Emit(&EventRaw{
			Lvl:          start.Level(),
			Scp:          start.Scope(),
			Name:         start.Kind(),
			Fields:       fields,
			SpanId:       spanID,
			ParentSpanId: parentID,
			EventType:    EventSpanEnd,
		})
	}

	return ss, end
}

// NopSink is a no-op sink that discards all events
// Use for production or when tracing is disabled
type NopSink struct{}

func (NopSink) Emit(Event) {}

func (NopSink) Close() error { return nil }

func (NopSink) BeginSpan(e Event) (Sink, func(fields map[string]any)) {
	// Nested spans: parent is this span sink, so children will naturally attach.
	// ParentSpanID should be THIS span's ID.
	n := NopSink{}
	if e.ParentSpanID() == 0 {
		e.SetParentSpanID(0)
	}
	return BeginSpan(n, e)
}

type spanSink struct {
	parent       Sink
	spanID       uint64
	parentSpanID uint64
}

func (s *spanSink) Emit(e Event) {
	// Don’t override if caller already set a span (e.g., nested spans).
	if e.SpanID() == 0 {
		e.SetSpanID(s.spanID)
	}
	// For ordinary events inside a span, keep Type=Instant unless caller set otherwise.
	// (Nested BeginSpan will set EventSpanStart/End appropriately.)
	if e.Type() == 0 {
		e.SetType(EventInstant)
	}
	s.parent.Emit(e)
}

func (s *spanSink) BeginSpan(e Event) (Sink, func(fields map[string]any)) {
	// Nested spans: parent is this span sink, so children will naturally attach.
	// ParentSpanID should be THIS span's ID.
	if e.ParentSpanID() == 0 {
		e.SetParentSpanID(s.spanID)
	}
	return BeginSpan(s, e)
}

func (s *spanSink) Close() error { return s.parent.Close() }

// CaptureSink captures events in memory for testing
type CaptureSink struct {
	mu     sync.Mutex
	Events []Event
}

func NewCaptureSink() *CaptureSink {
	return &CaptureSink{
		Events: make([]Event, 0, 128),
	}
}

func callerOutsideTrace() (runtime.Frame, bool) {
	var pcs [16]uintptr
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		if !strings.Contains(f.Function, "/trace.") {
			return f, true
		}
		if !more {
			break
		}
	}
	return runtime.Frame{}, false
}

func (c *CaptureSink) Emit(e Event) {
	// Auto-populate timestamp for EventRaw
	if raw, ok := e.(*EventRaw); ok {
		if raw.Timestamp.IsZero() {
			raw.Timestamp = time.Now()
		}
		if raw.Scope() == "" {
			if f, ok := callerOutsideTrace(); ok {
				lastSlash := strings.LastIndex(f.File, "/")
				lastDot := strings.LastIndex(f.Function, ".")
				if lastSlash >= 0 && lastDot >= 0 {
					raw.Scp = fmt.Sprintf("%s:%s:%d", f.File[lastSlash+1:], f.Function[lastDot+1:], f.Line)
				}
			}
		}
		e = raw
	}

	c.mu.Lock()
	c.Events = append(c.Events, e)
	c.mu.Unlock()
}

func (c *CaptureSink) BeginSpan(e Event) (Sink, func(fields map[string]any)) {
	return BeginSpan(c, e)
}

func (c *CaptureSink) Close() error {
	return nil
}

// Reset clears all captured events
func (c *CaptureSink) Reset() {
	c.mu.Lock()
	c.Events = c.Events[:0]
	c.mu.Unlock()
}

// Count returns the number of captured events
func (c *CaptureSink) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.Events)
}

// FileSink writes events to a file in JSON Lines format
// Thread-safe with buffered writes
type FileSink struct {
	file    *os.File
	writer  *bufio.Writer
	encoder *json.Encoder
	mu      sync.Mutex
}

// NewFileSink creates a new file sink
// File is opened in append mode, created if it doesn't exist
func NewFileSink(path string) (*FileSink, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open trace file: %w", err)
	}

	writer := bufio.NewWriter(file)
	encoder := json.NewEncoder(writer)

	return &FileSink{
		file:    file,
		writer:  writer,
		encoder: encoder,
	}, nil
}

func (f *FileSink) Emit(e Event) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var scp string
	if e.Scope() == "" {
		if f, ok := callerOutsideTrace(); ok {
			lastSlash := strings.LastIndex(f.File, "/")
			lastDot := strings.LastIndex(f.Function, ".")
			if lastSlash >= 0 && lastDot >= 0 {
				scp = fmt.Sprintf("%s:%s:%d", f.File[lastSlash+1:], f.Function[lastDot+1:], f.Line)
			}
		}
	}

	// Convert to JSON-friendly format
	record := map[string]any{
		"ts":           time.Now().Format(time.RFC3339Nano),
		"level":        e.Level().String(),
		"scope":        scp,
		"kind":         e.Kind(),
		"spanID":       e.SpanID(),
		"parentSpanID": e.ParentSpanID(),
		"type":         e.Type(),
	}

	// If it's an EventRaw, include fields map (omit un-encodable values)
	if raw, ok := e.(*EventRaw); ok {
		record["fields"] = sanitizeFields(raw.Fields)
	} else {
		// For typed events, use reflection to extract struct fields
		record["data"] = extractEventData(e)
	}

	// Write JSON line (encoder handles newline)
	if err := f.encoder.Encode(record); err != nil {
		// Can't log error here without recursion
		// Silently drop event on encode error
		return
	}

	// Flush after each event to ensure we don't lose data on crash
	_ = f.writer.Flush()
}

// sanitizeFields returns a copy of fields with un-JSON-encodable values omitted.
func sanitizeFields(fields map[string]any) map[string]any {
	if fields == nil {
		return nil
	}
	out := make(map[string]any, len(fields))
	for k, v := range fields {
		if _, err := json.Marshal(v); err == nil {
			out[k] = v
		}
	}
	return out
}

// extractEventData uses reflection to convert a typed event to a map
func extractEventData(e Event) map[string]any {
	result := make(map[string]any)

	v := reflect.ValueOf(e)
	// Handle pointer types
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	// Only process structs
	if v.Kind() != reflect.Struct {
		return result
	}

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		fieldValue := v.Field(i)
		// Convert to interface{} for JSON encoding
		result[field.Name] = fieldValue.Interface()
	}

	return result
}

func (f *FileSink) BeginSpan(e Event) (Sink, func(fields map[string]any)) {
	return BeginSpan(f, e)
}

func (f *FileSink) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if err := f.writer.Flush(); err != nil {
		_ = f.file.Close() // Try to close file anyway
		return err
	}
	return f.file.Close()
}

// RingBufferSink maintains a fixed-size circular buffer of recent events
// Thread-safe for concurrent reads and writes
type RingBufferSink struct {
	mu      sync.RWMutex
	events  []Event
	head    int    // Next write position
	size    int    // Current number of events (0 to cap)
	cap     int    // Maximum capacity
	nextSeq uint64 // Monotonic sequence number for all emitted events
}

// NewRingBufferSink creates a ring buffer with the given capacity
func NewRingBufferSink(capacity int) *RingBufferSink {
	return &RingBufferSink{
		events: make([]Event, capacity),
		cap:    capacity,
	}
}

func (r *RingBufferSink) Emit(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.events[r.head] = e
	r.head = (r.head + 1) % r.cap
	r.nextSeq++

	if r.size < r.cap {
		r.size++
	}
}

func (r *RingBufferSink) Close() error {
	return nil
}

func (r *RingBufferSink) BeginSpan(e Event) (Sink, func(fields map[string]any)) {
	return BeginSpan(r, e)
}

// Recent returns the last N events (up to capacity)
// Events are returned in chronological order (oldest first)
func (r *RingBufferSink) Recent(n int) []Event {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if n > r.size {
		n = r.size
	}

	result := make([]Event, n)

	// Calculate starting position
	start := (r.head - n + r.cap) % r.cap
	for i := 0; i < n; i++ {
		idx := (start + i) % r.cap
		result[i] = r.events[idx]
	}

	return result
}

// All returns all events in the buffer in chronological order
func (r *RingBufferSink) All() []Event {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.recent(r.size)
}

// NextSeq returns the next sequence number (total events emitted)
func (r *RingBufferSink) NextSeq() uint64 {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.nextSeq
}

// Filter returns events matching the given scope and minimum level
// Returns in chronological order
func (r *RingBufferSink) Filter(scope string, minLevel Level) []Event {
	r.mu.RLock()
	defer r.mu.RUnlock()

	all := r.recent(r.size)
	filtered := make([]Event, 0, len(all))

	for _, e := range all {
		if (scope == "" || e.Scope() == scope) && e.Level() >= minLevel {
			filtered = append(filtered, e)
		}
	}

	return filtered
}

// recent is the internal implementation of Recent (must hold lock)
func (r *RingBufferSink) recent(n int) []Event {
	if n > r.size {
		n = r.size
	}

	result := make([]Event, n)

	start := (r.head - n + r.cap) % r.cap
	for i := 0; i < n; i++ {
		idx := (start + i) % r.cap
		result[i] = r.events[idx]
	}

	return result
}

// MultiSink broadcasts events to multiple sinks
type MultiSink struct {
	sinks []Sink
}

// NewMultiSink creates a sink that emits to all provided sinks
func NewMultiSink(sinks ...Sink) *MultiSink {
	return &MultiSink{sinks: sinks}
}

func (m *MultiSink) Emit(e Event) {
	for _, s := range m.sinks {
		s.Emit(e)
	}
}

func (m *MultiSink) Close() error {
	var errs []error
	for _, s := range m.sinks {
		if err := s.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("multi-sink close errors: %v", errs)
	}
	return nil
}

func (m *MultiSink) BeginSpan(e Event) (Sink, func(fields map[string]any)) {
	return BeginSpan(m, e)
}
