package ui

import (
	"fmt"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"proctree/internal/category"
	"proctree/internal/process"
)

// Update handles all input and timer events.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.dialog != dialogNone {
			return m.handleDialogInput(msg)
		}

		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "esc":
			m.dialog = dialogNone
			m.limitInput = ""
			return m, nil

		case "tab", "l":
			m.activeTab = (m.activeTab + 1) % category.Count
			m.cursor = 0
			m.scroll = 0
		case "shift+tab", "h":
			m.activeTab = (m.activeTab - 1 + category.Count) % category.Count
			m.cursor = 0
			m.scroll = 0

		case "1":
			m.activeTab = category.Overview
			m.cursor, m.scroll = 0, 0
		case "2":
			m.activeTab = category.All
			m.cursor, m.scroll = 0, 0
		case "3":
			m.activeTab = category.System
			m.cursor, m.scroll = 0, 0
		case "4":
			m.activeTab = category.Docker
			m.cursor, m.scroll = 0, 0
		case "5":
			m.activeTab = category.Browsers
			m.cursor, m.scroll = 0, 0
		case "6":
			m.activeTab = category.Dev
			m.cursor, m.scroll = 0, 0
		case "7":
			m.activeTab = category.Other
			m.cursor, m.scroll = 0, 0

		case "up", "k":
			if m.activeTab != category.Overview && m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.activeTab != category.Overview {
				groups := m.data.FilterByCategory(m.activeTab)
				maxLine := m.countVisibleLines(groups) - 1
				if m.cursor < maxLine {
					m.cursor++
				}
			}

		case "enter", " ":
			if m.activeTab != category.Overview {
				groups := m.data.FilterByCategory(m.activeTab)
				gi, _, onHeader := m.getCursorPosition(groups)
				if onHeader && gi < len(groups) {
					name := groups[gi].Name
					m.expanded[name] = !m.expanded[name]
				}
			}

		case "e":
			if m.activeTab != category.Overview {
				groups := m.data.FilterByCategory(m.activeTab)
				for _, g := range groups {
					m.expanded[g.Name] = true
				}
			}

		case "c":
			if m.activeTab != category.Overview {
				groups := m.data.FilterByCategory(m.activeTab)
				for _, g := range groups {
					m.expanded[g.Name] = false
				}
			}

		case "d":
			if m.activeTab != category.Overview {
				m.dialog = dialogConfirmKill
			}

		case "D":
			if m.activeTab != category.Overview {
				m.dialog = dialogConfirmKillForce
			}

		case "L":
			if m.activeTab != category.Overview {
				m.dialog = dialogInputLimit
				m.limitInput = ""
			}

		case "i":
			if m.activeTab != category.Overview {
				groups := m.data.FilterByCategory(m.activeTab)
				gi, pi, onHeader := m.getCursorPosition(groups)
				if gi < len(groups) {
					g := groups[gi]
					var pid int32
					if onHeader && len(g.Procs) > 0 {
						pid = g.Procs[0].PID
					} else if pi >= 0 && pi < len(g.Procs) {
						pid = g.Procs[pi].PID
					}
					if pid > 0 {
						m.infoText = process.GetInfo(pid)
						m.dialog = dialogInfo
					}
				}
			}

		case "r":
			m.data = refreshWithAlerts(m.prevMem, m.alerts)
			m.statusMsg = "Refreshed"
			m.statusTime = time.Now()

		case "a":
			m.autoRefresh = !m.autoRefresh
			if m.autoRefresh {
				m.statusMsg = "Auto-refresh ON"
			} else {
				m.statusMsg = "Auto-refresh OFF"
			}
			m.statusTime = time.Now()
		}
		return m, nil

	case tickMsg:
		if m.statusMsg != "" && time.Since(m.statusTime) > 3*time.Second {
			m.statusMsg = ""
		}
		if m.autoRefresh {
			oldExpanded := m.expanded
			m.data = refreshWithAlerts(m.prevMem, m.alerts)
			m.expanded = oldExpanded
		}
		return m, tickCmd(m.interval)
	}
	return m, nil
}

func (m Model) handleDialogInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch m.dialog {
	case dialogConfirmKill, dialogConfirmKillForce:
		switch key {
		case "y", "Y":
			force := m.dialog == dialogConfirmKillForce
			groups := m.data.FilterByCategory(m.activeTab)
			gi, pi, onHeader := m.getCursorPosition(groups)

			if gi < len(groups) {
				g := groups[gi]
				if onHeader {
					killed, failed := process.KillGroup(g, force)
					m.statusMsg = fmt.Sprintf("Killed %d, failed %d processes in %s", killed, failed, g.Name)
				} else if pi >= 0 && pi < len(g.Procs) {
					p := g.Procs[pi]
					if err := process.Kill(p.PID, force); err != nil {
						m.statusMsg = fmt.Sprintf("Failed to kill PID %d: %v", p.PID, err)
					} else {
						m.statusMsg = fmt.Sprintf("Killed PID %d (%s)", p.PID, g.Name)
					}
				}
				m.statusTime = time.Now()
			}
			m.dialog = dialogNone
		case "n", "N", "esc":
			m.dialog = dialogNone
		}

	case dialogInputLimit:
		switch key {
		case "enter":
			if m.limitInput != "" {
				limitMB, err := strconv.ParseInt(m.limitInput, 10, 64)
				if err != nil || limitMB <= 0 {
					m.statusMsg = "Invalid limit value"
				} else {
					groups := m.data.FilterByCategory(m.activeTab)
					gi, pi, onHeader := m.getCursorPosition(groups)

					if gi < len(groups) {
						g := groups[gi]
						if onHeader {
							success, failed := process.SetGroupMemoryLimit(g, limitMB)
							m.statusMsg = fmt.Sprintf("Set limit on %d, failed %d processes", success, failed)
						} else if pi >= 0 && pi < len(g.Procs) {
							p := g.Procs[pi]
							if err := process.SetMemoryLimit(p.PID, limitMB); err != nil {
								m.statusMsg = fmt.Sprintf("Failed to set limit on PID %d: %v", p.PID, err)
							} else {
								m.statusMsg = fmt.Sprintf("Set %dMB limit on PID %d", limitMB, p.PID)
							}
						}
					}
				}
				m.statusTime = time.Now()
			}
			m.dialog = dialogNone
			m.limitInput = ""
		case "esc":
			m.dialog = dialogNone
			m.limitInput = ""
		case "backspace":
			if len(m.limitInput) > 0 {
				m.limitInput = m.limitInput[:len(m.limitInput)-1]
			}
		default:
			if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
				m.limitInput += key
			}
		}

	case dialogInfo:
		m.dialog = dialogNone
		m.infoText = ""
	}

	return m, nil
}

