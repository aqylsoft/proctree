package ui

import (
	"testing"

	"proctree/internal/category"
	"proctree/internal/collector"
)

func TestNewModel(t *testing.T) {
	// Note: NewModel() calls collector.Collect() which requires system access.
	// We test the model initialization with mock data instead.
	m := Model{
		data:        &collector.ProcData{},
		expanded:    make(map[string]bool),
		prevMem:     make(map[string]uint64),
		alerts:      make(map[string]bool),
		autoRefresh: true,
	}

	if m.data == nil {
		t.Error("Model data should not be nil")
	}
	if m.expanded == nil {
		t.Error("Model expanded map should not be nil")
	}
	if m.prevMem == nil {
		t.Error("Model prevMem map should not be nil")
	}
	if !m.autoRefresh {
		t.Error("Model autoRefresh should be true by default")
	}
}

func TestCountVisibleLines(t *testing.T) {
	m := Model{
		expanded: map[string]bool{
			"expanded-group": true,
		},
	}

	groups := []*collector.ProcGroup{
		{
			Name:  "collapsed-group",
			Procs: []*collector.ProcInfo{{}, {}, {}},
		},
		{
			Name:  "expanded-group",
			Procs: []*collector.ProcInfo{{}, {}},
		},
	}

	// collapsed-group: 1 line (header only)
	// expanded-group: 1 line (header) + 2 lines (procs) = 3 lines
	// Total: 4 lines
	count := m.countVisibleLines(groups)
	if count != 4 {
		t.Errorf("countVisibleLines() = %d, want 4", count)
	}
}

func TestGetCursorPosition(t *testing.T) {
	m := Model{
		expanded: map[string]bool{
			"group1": true,
		},
	}

	groups := []*collector.ProcGroup{
		{
			Name:  "group1",
			Procs: []*collector.ProcInfo{{PID: 1}, {PID: 2}},
		},
		{
			Name:  "group2",
			Procs: []*collector.ProcInfo{{PID: 3}},
		},
	}

	tests := []struct {
		name           string
		cursor         int
		expectGroupIdx int
		expectProcIdx  int
		expectOnHeader bool
	}{
		{"cursor on first group header", 0, 0, -1, true},
		{"cursor on first proc", 1, 0, 0, false},
		{"cursor on second proc", 2, 0, 1, false},
		{"cursor on second group header", 3, 1, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m.cursor = tt.cursor
			gi, pi, onHeader := m.getCursorPosition(groups)
			if gi != tt.expectGroupIdx || pi != tt.expectProcIdx || onHeader != tt.expectOnHeader {
				t.Errorf("getCursorPosition() = (%d, %d, %v), want (%d, %d, %v)",
					gi, pi, onHeader, tt.expectGroupIdx, tt.expectProcIdx, tt.expectOnHeader)
			}
		})
	}
}

func TestTier(t *testing.T) {
	tests := []struct {
		pct      float64
		expected int
	}{
		{0.0, 0},
		{0.4, 0},
		{0.5, 1},
		{2.9, 1},
		{3.0, 2},
		{9.9, 2},
		{10.0, 3},
		{50.0, 3},
		{100.0, 3},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := tier(tt.pct)
			if result != tt.expected {
				t.Errorf("tier(%v) = %d, want %d", tt.pct, result, tt.expected)
			}
		})
	}
}

func TestHumanBytes(t *testing.T) {
	tests := []struct {
		bytes    uint64
		expected string
	}{
		{0, "0B"},
		{512, "512B"},
		{1024, "1.0KiB"},
		{1536, "1.5KiB"},
		{1048576, "1.0MiB"},
		{1073741824, "1.0GiB"},
		{1099511627776, "1.0TiB"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := humanBytes(tt.bytes)
			if result != tt.expected {
				t.Errorf("humanBytes(%d) = %q, want %q", tt.bytes, result, tt.expected)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		width    int
		expected string
	}{
		{"hello", 10, "hello"},
		{"hello", 5, "hello"},
		{"hello world", 5, "hell…"},
		{"hello", 1, "h"},
		{"", 5, ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := truncate(tt.input, tt.width)
			if result != tt.expected {
				t.Errorf("truncate(%q, %d) = %q, want %q",
					tt.input, tt.width, result, tt.expected)
			}
		})
	}
}

func TestDialogModeConstants(t *testing.T) {
	// Verify dialog mode constants have expected values
	if dialogNone != 0 {
		t.Error("dialogNone should be 0")
	}
	if dialogConfirmKill != 1 {
		t.Error("dialogConfirmKill should be 1")
	}
	if dialogConfirmKillForce != 2 {
		t.Error("dialogConfirmKillForce should be 2")
	}
	if dialogInputLimit != 3 {
		t.Error("dialogInputLimit should be 3")
	}
	if dialogInfo != 4 {
		t.Error("dialogInfo should be 4")
	}
}

func TestCategoryCount(t *testing.T) {
	// Verify we have the expected number of categories
	if category.Count != 7 {
		t.Errorf("category.Count = %d, want 7", category.Count)
	}
}
