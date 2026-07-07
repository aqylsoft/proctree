// Package ui provides the terminal user interface for proctree.
package ui

import (
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"proctree/internal/category"
	"proctree/internal/collector"
)

type tickMsg time.Time

type dialogMode int

const (
	dialogNone dialogMode = iota
	dialogConfirmKill
	dialogConfirmKillForce
	dialogInputLimit
	dialogInfo
)

// Model represents the application state.
type Model struct {
	data      *collector.ProcData
	width     int
	height    int
	activeTab category.Category
	cursor    int
	scroll    int
	expanded  map[string]bool
	interval  time.Duration

	dialog     dialogMode
	limitInput string
	statusMsg  string
	statusTime time.Time

	prevMem map[string]uint64
	alerts  map[string]bool

	autoRefresh bool

	infoText string
}

// NewModel creates a new Model with default values.
func NewModel() Model {
	return Model{
		data:        collector.Collect(),
		expanded:    make(map[string]bool),
		interval:    5 * time.Second,
		dialog:      dialogNone,
		limitInput:  "",
		prevMem:     make(map[string]uint64),
		alerts:      make(map[string]bool),
		autoRefresh: true,
	}
}

// Init initializes the model.
func (m Model) Init() tea.Cmd {
	return tickCmd(m.interval)
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// refreshWithAlerts collects new data and updates alerts for memory growth.
func refreshWithAlerts(prevMem map[string]uint64, alerts map[string]bool) *collector.ProcData {
	newData := collector.Collect()

	for k := range alerts {
		delete(alerts, k)
	}

	for _, g := range newData.Groups {
		if prev, ok := prevMem[g.Name]; ok && prev > 0 {
			growth := float64(g.TotalMem-prev) / float64(prev) * 100
			if growth > 20 {
				alerts[g.Name] = true
			}
		}
		prevMem[g.Name] = g.TotalMem
	}

	return newData
}

// countVisibleLines calculates how many lines are needed for the current view.
func (m Model) countVisibleLines(groups []*collector.ProcGroup) int {
	count := 0
	for _, g := range groups {
		count++
		if m.expanded[g.Name] {
			count += len(g.Procs)
		}
	}
	return count
}

// getCursorPosition returns group index and whether cursor is on group header or process.
func (m Model) getCursorPosition(groups []*collector.ProcGroup) (groupIdx int, procIdx int, onHeader bool) {
	line := 0
	for gi, g := range groups {
		if line == m.cursor {
			return gi, -1, true
		}
		line++
		if m.expanded[g.Name] {
			for pi := range g.Procs {
				if line == m.cursor {
					return gi, pi, false
				}
				line++
			}
		}
	}
	return 0, -1, true
}

// Run starts the TUI application.
func Run() error {
	p := tea.NewProgram(NewModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// CheckRoot verifies that the program is running with root privileges.
func CheckRoot() {
	if os.Geteuid() != 0 {
		fmt.Fprintln(os.Stderr, "Error: proctree requires root privileges")
		fmt.Fprintln(os.Stderr, "Run with: sudo proctree")
		os.Exit(1)
	}
}
