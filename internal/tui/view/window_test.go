package view_test

import (
	"t-alk/internal/tui/view"
	"t-alk/internal/types"
	"testing"

	"charm.land/lipgloss/v2"
)

var testSizes = []types.Size{
	{Width: 3, Height: 3},
	{Width: 20, Height: 6},
	{Width: 80, Height: 24},
	{Width: 81, Height: 25},
	{Width: 200, Height: 60},
	{Width: 40, Height: 100},
}

var testLayouts = []types.LayoutType{types.GRID, types.SPEAKER}

func TestWindowMatchesTerminal(t *testing.T) {
	for _, layout := range testLayouts {
		for _, size := range []types.Size{{Width: 80, Height: 24}, {Width: 81, Height: 25}, {Width: 120, Height: 40}, {Width: 30, Height: 10}} {
			p := view.WindowProps{
				Size:   size,
				Layout: layout,
			}
			content := view.NewWindow(p).Content
			if w, h := lipgloss.Width(content), lipgloss.Height(content); w != size.Width || h != size.Height {
				t.Errorf("%s %v: window is %dx%d", layout, size, w, h)
			}
		}
	}
}
