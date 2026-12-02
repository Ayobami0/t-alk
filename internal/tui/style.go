package tui

import "charm.land/lipgloss/v2"

var baseStyle = lipgloss.NewStyle()

func withStyle() lipgloss.Style {
	cp := baseStyle
	return cp
}
