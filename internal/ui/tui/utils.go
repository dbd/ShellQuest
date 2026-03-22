package tui

import "github.com/charmbracelet/lipgloss"

// OverlayModal renders a modal on top of the base view
func OverlayModal(base, modal string, width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal, lipgloss.WithWhitespaceChars(" "), lipgloss.WithWhitespaceForeground(lipgloss.Color("238")))
}
