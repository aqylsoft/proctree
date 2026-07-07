package ui

import "github.com/charmbracelet/lipgloss"

var (
	styleHeader     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("62")).Padding(0, 1)
	styleSubHdr     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("250"))
	styleDim        = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleTrackBg    = lipgloss.NewStyle().Foreground(lipgloss.Color("236"))
	styleTabActive  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("62")).Padding(0, 1)
	styleTab        = lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Padding(0, 1)
	styleFooter     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	styleCursor     = lipgloss.NewStyle().Background(lipgloss.Color("237"))
	styleExpanded   = lipgloss.NewStyle().Foreground(lipgloss.Color("114")).Bold(true)
	styleCollapsed  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	styleProc       = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleBoxTitle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("240")).Padding(0, 1)
	styleStatLabel  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	styleStatValue  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("114"))
	styleStatWarn   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("220"))
	styleStatCrit   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("203"))
	styleGroupCount = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	styleDialog     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("205")).Padding(1, 2)
	styleDialogTitle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	styleStatus     = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	styleStatusErr  = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	styleAlert      = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)

	tierColors = []lipgloss.Color{"245", "114", "220", "203"}
)

func tier(pct float64) int {
	switch {
	case pct >= 10:
		return 3
	case pct >= 3:
		return 2
	case pct >= 0.5:
		return 1
	default:
		return 0
	}
}

func colorForPct(pct float64) lipgloss.Style {
	switch {
	case pct >= 80:
		return styleStatCrit
	case pct >= 50:
		return styleStatWarn
	default:
		return styleStatValue
	}
}
