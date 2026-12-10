package styles

import "charm.land/lipgloss/v2"

var baseStyle = lipgloss.NewStyle()

func WithStyle() lipgloss.Style {
	cp := baseStyle
	return cp
}
