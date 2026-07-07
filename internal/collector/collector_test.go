package collector

import (
	"testing"

	"proctree/internal/category"
)

func TestProcDataFilterByCategory(t *testing.T) {
	// Create test data
	data := &ProcData{
		Groups: []*ProcGroup{
			{Name: "systemd", Category: category.System, TotalMem: 100},
			{Name: "chrome", Category: category.Browsers, TotalMem: 500},
			{Name: "docker", Category: category.Docker, TotalMem: 200},
			{Name: "node", Category: category.Dev, TotalMem: 150},
			{Name: "myapp", Category: category.Other, TotalMem: 50},
		},
	}

	tests := []struct {
		name     string
		cat      category.Category
		expected int
	}{
		{"all returns all groups", category.All, 5},
		{"system filter", category.System, 1},
		{"browsers filter", category.Browsers, 1},
		{"docker filter", category.Docker, 1},
		{"dev filter", category.Dev, 1},
		{"other filter", category.Other, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := data.FilterByCategory(tt.cat)
			if len(filtered) != tt.expected {
				t.Errorf("FilterByCategory(%v) returned %d groups, want %d",
					tt.cat, len(filtered), tt.expected)
			}
		})
	}
}

func TestProcDataCountByCategory(t *testing.T) {
	data := &ProcData{
		AllProcs: []*ProcInfo{
			{Name: "systemd", Category: category.System},
			{Name: "journald", Category: category.System},
			{Name: "chrome", Category: category.Browsers},
			{Name: "firefox", Category: category.Browsers},
			{Name: "firefox", Category: category.Browsers},
			{Name: "node", Category: category.Dev},
			{Name: "myapp", Category: category.Other},
		},
	}

	counts := data.CountByCategory()

	if counts[category.System] != 2 {
		t.Errorf("System count = %d, want 2", counts[category.System])
	}
	if counts[category.Browsers] != 3 {
		t.Errorf("Browsers count = %d, want 3", counts[category.Browsers])
	}
	if counts[category.Dev] != 1 {
		t.Errorf("Dev count = %d, want 1", counts[category.Dev])
	}
	if counts[category.Other] != 1 {
		t.Errorf("Other count = %d, want 1", counts[category.Other])
	}
	if counts[category.All] != 7 {
		t.Errorf("All count = %d, want 7", counts[category.All])
	}
}

func TestProcDataMemByCategory(t *testing.T) {
	data := &ProcData{
		AllProcs: []*ProcInfo{
			{Name: "systemd", Category: category.System, RSS: 1024},
			{Name: "chrome", Category: category.Browsers, RSS: 2048},
			{Name: "chrome", Category: category.Browsers, RSS: 1024},
			{Name: "node", Category: category.Dev, RSS: 512},
		},
	}

	mem := data.MemByCategory()

	if mem[category.System] != 1024 {
		t.Errorf("System mem = %d, want 1024", mem[category.System])
	}
	if mem[category.Browsers] != 3072 {
		t.Errorf("Browsers mem = %d, want 3072", mem[category.Browsers])
	}
	if mem[category.Dev] != 512 {
		t.Errorf("Dev mem = %d, want 512", mem[category.Dev])
	}
}

func TestProcDataTopByMemory(t *testing.T) {
	data := &ProcData{
		Groups: []*ProcGroup{
			{Name: "chrome", TotalMem: 1000},
			{Name: "node", TotalMem: 500},
			{Name: "systemd", TotalMem: 100},
		},
	}

	tests := []struct {
		name     string
		n        int
		expected int
	}{
		{"top 1", 1, 1},
		{"top 2", 2, 2},
		{"top 5 (more than available)", 5, 3},
		{"top 0", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			top := data.TopByMemory(tt.n)
			if len(top) != tt.expected {
				t.Errorf("TopByMemory(%d) returned %d groups, want %d",
					tt.n, len(top), tt.expected)
			}
		})
	}

	// Verify order (should be sorted by memory descending)
	top := data.TopByMemory(3)
	if top[0].Name != "chrome" {
		t.Errorf("TopByMemory: first should be chrome, got %s", top[0].Name)
	}
	if top[1].Name != "node" {
		t.Errorf("TopByMemory: second should be node, got %s", top[1].Name)
	}
}
