package tui

import "github.com/charmbracelet/lipgloss"

var (
	LightGrey   = lipgloss.Color("245")
	DarkGrey    = lipgloss.Color("232")
	BrightGreen = lipgloss.Color("46")
	Red         = lipgloss.Color("196")
	NeutralGray = lipgloss.Color("240")
	MutedBlue   = lipgloss.Color("63")
	Pink        = lipgloss.Color("205")
	Green       = lipgloss.Color("28")
	DarkGray    = lipgloss.Color("241")
	DarkRed     = lipgloss.Color("196")
	BrightRed   = lipgloss.Color("196")
	DarkYellow  = lipgloss.Color("226")
	DarkBlue    = lipgloss.Color("235")
	Cyan        = lipgloss.Color("6")

	NormalBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1)

	SidebarBorderStyle = NormalBorder.
				BorderForeground(MutedBlue)

	MapBorderStyle = NormalBorder.
			BorderForeground(MutedBlue)

	LogsBorderStyle = NormalBorder.
			BorderForeground(MutedBlue)

	PopupBorderStyle = NormalBorder.
				BorderForeground(Green)

	PlayerStyle = lipgloss.NewStyle().
			Bold(true).Foreground(Green)

	ActorStyle = lipgloss.NewStyle().
			Bold(true).Foreground(DarkYellow)

	CursorStyle = lipgloss.NewStyle().
			Bold(true).Foreground(Cyan)

	AOEHighlightStyle = lipgloss.NewStyle().
				Bold(true).Foreground(lipgloss.Color("202"))

	FloorStyle = lipgloss.NewStyle().
			Foreground(LightGrey)

	ErrorMessageStyle = lipgloss.NewStyle().
				Bold(true).Foreground(Red)

	TurnStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("87")).Bold(true)
	TurnHeaderStyle = lipgloss.NewStyle().Bold(true)
	SuccessStyle    = lipgloss.NewStyle().Foreground(BrightGreen)
	DamageNumStyle  = lipgloss.NewStyle().Foreground(Red).Bold(true)
	MutedStyle      = lipgloss.NewStyle().Foreground(LightGrey)
)

func hpStyle(hp, maxHP int) lipgloss.Style {
	if maxHP == 0 {
		return lipgloss.NewStyle()
	}
	pct := float64(hp) / float64(maxHP)
	switch {
	case pct > 0.5:
		return lipgloss.NewStyle().Foreground(BrightGreen)
	case pct > 0.25:
		return lipgloss.NewStyle().Foreground(DarkYellow)
	default:
		return lipgloss.NewStyle().Foreground(Red)
	}
}
