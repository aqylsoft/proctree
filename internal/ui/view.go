package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"proctree/internal/category"
)

// View renders the current state.
func (m Model) View() string {
	if m.width == 0 {
		return "starting up...\n"
	}

	header := styleHeader.Render(fmt.Sprintf(
		" proctree  │  %d procs  │  %d apps  │  RAM %s / %s ",
		len(m.data.AllProcs), len(m.data.Groups),
		humanBytes(m.data.Total), humanBytes(m.data.SysMem),
	))

	tabs := m.renderTabs()

	if m.dialog != dialogNone {
		dialog := m.renderDialog()
		return header + "\n" + tabs + "\n\n" + dialog
	}

	if m.activeTab == category.Overview {
		dashboard := m.renderDashboard()
		footer := styleFooter.Render("  Tab/h/l:category  1-7:jump  q:quit")
		return header + "\n" + tabs + "\n\n" + dashboard + "\n\n" + footer
	}

	colHdr := styleSubHdr.Render(
		fmt.Sprintf("   %-32s %7s %11s  %s", "APP", "PROCS", "MEMORY", "USAGE"),
	)

	body := m.renderGroupList()

	var statusLine string
	if m.statusMsg != "" {
		if strings.Contains(m.statusMsg, "Failed") {
			statusLine = styleStatusErr.Render(m.statusMsg) + "\n"
		} else {
			statusLine = styleStatus.Render(m.statusMsg) + "\n"
		}
	}

	autoStatus := "ON"
	if !m.autoRefresh {
		autoStatus = "OFF"
	}

	footer := styleFooter.Render(fmt.Sprintf("  ↑↓:nav  Enter:expand  i:info  r:refresh  a:auto(%s)  d:kill  L:limit  q:quit", autoStatus))

	return header + "\n" + tabs + "\n" + colHdr + "\n" + body + "\n" + statusLine + footer
}

func (m Model) renderTabs() string {
	counts := m.data.CountByCategory()
	var tabs []string

	for c := range category.Count {
		var label string
		if c == category.Overview {
			label = fmt.Sprintf("%d:Dashboard", int(c)+1)
		} else {
			label = fmt.Sprintf("%d:%s(%d)", int(c)+1, c.String(), counts[c])
		}
		if c == m.activeTab {
			tabs = append(tabs, styleTabActive.Render(label))
		} else {
			tabs = append(tabs, styleTab.Render(label))
		}
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func (m Model) renderDashboard() string {
	var sections []string

	memPct := 0.0
	if m.data.SysMem > 0 {
		memPct = float64(m.data.Total) / float64(m.data.SysMem) * 100
	}

	sysStats := []string{
		styleBoxTitle.Render(" SYSTEM "),
		"",
		styleStatLabel.Render("RAM Used:    ") + colorForPct(memPct).Render(fmt.Sprintf("%s / %s (%.1f%%)", humanBytes(m.data.Total), humanBytes(m.data.SysMem), memPct)),
		styleStatLabel.Render("RAM Bar:     ") + bar(memPct, 30, tierColors[tier(memPct)]),
		"",
		styleStatLabel.Render("CPU Usage:   ") + colorForPct(m.data.CPUPct).Render(fmt.Sprintf("%.1f%%", m.data.CPUPct)),
		styleStatLabel.Render("CPU Bar:     ") + bar(m.data.CPUPct, 30, tierColors[tier(m.data.CPUPct/10)]),
		"",
		styleStatLabel.Render("Processes:   ") + styleStatValue.Render(fmt.Sprintf("%d", len(m.data.AllProcs))),
		styleStatLabel.Render("Groups:      ") + styleStatValue.Render(fmt.Sprintf("%d", len(m.data.Groups))),
	}
	sections = append(sections, strings.Join(sysStats, "\n"))

	counts := m.data.CountByCategory()
	memByCat := m.data.MemByCategory()

	catStats := []string{
		styleBoxTitle.Render(" BY CATEGORY "),
		"",
		fmt.Sprintf("  %-12s %6s %10s %s", "Category", "Procs", "Memory", ""),
		styleDim.Render(strings.Repeat("─", 50)),
	}

	categories := []category.Category{category.System, category.Docker, category.Browsers, category.Dev, category.Other}
	for _, cat := range categories {
		cnt := counts[cat]
		catMem := memByCat[cat]
		pct := 0.0
		if m.data.SysMem > 0 {
			pct = float64(catMem) / float64(m.data.SysMem) * 100
		}
		c := tierColors[tier(pct)]
		catStats = append(catStats, fmt.Sprintf("  %-12s %6d %10s %s",
			cat.String(),
			cnt,
			humanBytes(catMem),
			bar(pct, 15, c),
		))
	}
	sections = append(sections, strings.Join(catStats, "\n"))

	topMem := m.data.TopByMemory(5)
	memLines := []string{
		styleBoxTitle.Render(" TOP 5 BY MEMORY "),
		"",
		fmt.Sprintf("  %-20s %5s %10s %s", "App", "Procs", "Memory", ""),
		styleDim.Render(strings.Repeat("─", 50)),
	}
	for _, g := range topMem {
		pct := 0.0
		if m.data.SysMem > 0 {
			pct = float64(g.TotalMem) / float64(m.data.SysMem) * 100
		}
		c := tierColors[tier(pct)]
		name := truncate(g.Name, 20)
		memLines = append(memLines, fmt.Sprintf("  %-20s %5d %10s %s",
			lipgloss.NewStyle().Foreground(c).Render(name),
			len(g.Procs),
			humanBytes(g.TotalMem),
			bar(pct, 15, c),
		))
	}
	sections = append(sections, strings.Join(memLines, "\n"))

	leftCol := lipgloss.JoinVertical(lipgloss.Left, sections[0], "", sections[2])
	rightCol := sections[1]

	return lipgloss.JoinHorizontal(lipgloss.Top, leftCol, "    ", rightCol)
}

func (m Model) renderGroupList() string {
	groups := m.data.FilterByCategory(m.activeTab)
	if len(groups) == 0 {
		return styleDim.Render("  No processes in this category")
	}

	listHeight := max(5, m.height-5)

	var allLines []string
	lineIdx := 0

	for _, g := range groups {
		isSelected := lineIdx == m.cursor

		icon := styleCollapsed.Render("▶")
		if m.expanded[g.Name] {
			icon = styleExpanded.Render("▼")
		}

		pct := 0.0
		if m.data.SysMem > 0 {
			pct = float64(g.TotalMem) / float64(m.data.SysMem) * 100
		}
		c := tierColors[tier(pct)]

		alertIcon := " "
		if m.alerts[g.Name] {
			alertIcon = styleAlert.Render("⬆")
		}

		name := truncate(g.Name, 28)
		countStr := styleGroupCount.Render(fmt.Sprintf("(%d)", len(g.Procs)))
		memStr := lipgloss.NewStyle().Foreground(c).Render(fmt.Sprintf("%9s", humanBytes(g.TotalMem)))
		barStr := bar(pct, 18, c)

		line := fmt.Sprintf(" %s%s %-28s %s  %s  %s",
			icon, alertIcon, name, countStr, memStr, barStr)

		if isSelected {
			line = styleCursor.Render(line)
		}

		allLines = append(allLines, line)
		lineIdx++

		if m.expanded[g.Name] {
			for pi, p := range g.Procs {
				isChildSelected := lineIdx == m.cursor

				procPct := 0.0
				if m.data.SysMem > 0 {
					procPct = float64(p.RSS) / float64(m.data.SysMem) * 100
				}
				pc := tierColors[tier(procPct)]

				prefix := "├─"
				if pi == len(g.Procs)-1 {
					prefix = "└─"
				}

				var procDesc string
				if p.Cmdline != "" {
					desc := truncate(p.Cmdline, 40)
					procDesc = fmt.Sprintf("%-7d %s", p.PID, styleDim.Render(desc))
				} else {
					procDesc = fmt.Sprintf("%-7d", p.PID)
				}

				childLine := fmt.Sprintf("     %s %s  %9s",
					styleProc.Render(prefix),
					procDesc,
					lipgloss.NewStyle().Foreground(pc).Render(humanBytes(p.RSS)),
				)

				if isChildSelected {
					childLine = styleCursor.Render(childLine)
				}

				allLines = append(allLines, childLine)
				lineIdx++
			}
		}
	}

	totalLines := len(allLines)
	if totalLines <= listHeight {
		return strings.Join(allLines, "\n")
	}

	scroll := min(m.cursor, m.scroll)
	if m.cursor >= scroll+listHeight {
		scroll = m.cursor - listHeight + 1
	}

	end := min(scroll+listHeight, totalLines)
	return strings.Join(allLines[scroll:end], "\n")
}

func (m Model) renderDialog() string {
	groups := m.data.FilterByCategory(m.activeTab)
	gi, pi, onHeader := m.getCursorPosition(groups)

	var target string
	if gi < len(groups) {
		g := groups[gi]
		if onHeader {
			target = fmt.Sprintf("%s (%d processes)", g.Name, len(g.Procs))
		} else if pi >= 0 && pi < len(g.Procs) {
			target = fmt.Sprintf("PID %d (%s)", g.Procs[pi].PID, g.Name)
		}
	}

	var content string
	switch m.dialog {
	case dialogConfirmKill:
		content = styleDialogTitle.Render("Kill Process (SIGTERM)") + "\n\n" +
			fmt.Sprintf("Target: %s\n\n", target) +
			"Press [y] to confirm, [n] to cancel"

	case dialogConfirmKillForce:
		content = styleDialogTitle.Render("Force Kill (SIGKILL)") + "\n\n" +
			fmt.Sprintf("Target: %s\n\n", target) +
			styleStatCrit.Render("WARNING: Force kill cannot be caught!") + "\n\n" +
			"Press [y] to confirm, [n] to cancel"

	case dialogInputLimit:
		content = styleDialogTitle.Render("Set Memory Limit") + "\n\n" +
			fmt.Sprintf("Target: %s\n\n", target) +
			fmt.Sprintf("Limit (MB): %s_\n\n", m.limitInput) +
			"Enter value and press [Enter], or [Esc] to cancel"

	case dialogInfo:
		content = styleDialogTitle.Render("Process Info") + "\n\n" +
			m.infoText + "\n\n" +
			styleDim.Render("Press any key to close")
	}

	return styleDialog.Render(content)
}

func humanBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%dB", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

func truncate(s string, w int) string {
	r := []rune(s)
	if len(r) <= w {
		return s
	}
	if w <= 1 {
		return string(r[:w])
	}
	return string(r[:w-1]) + "…"
}

func bar(pct float64, width int, color lipgloss.Color) string {
	if width < 1 {
		width = 1
	}
	filled := int(pct / 100 * float64(width))
	filled = min(max(0, filled), width)
	filledStr := lipgloss.NewStyle().Foreground(color).Render(strings.Repeat("▰", filled))
	emptyStr := styleTrackBg.Render(strings.Repeat("▱", width-filled))
	return filledStr + emptyStr
}
