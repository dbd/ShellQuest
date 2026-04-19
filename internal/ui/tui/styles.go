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

	FloorStyle = lipgloss.NewStyle().
			Foreground(LightGrey)

	ErrorMessageStyle = lipgloss.NewStyle().
				Bold(true).Foreground(Red)
)
