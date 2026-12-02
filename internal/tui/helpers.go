package tui

import (
	"t-alk/internal/types"

	"github.com/charmbracelet/x/ansi"
)

func cycleLayout(cur types.LayoutType) types.LayoutType {
	return cur.NextLayout()
}

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(s, width, "…")
}
