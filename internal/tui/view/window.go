package view

import (
	"fmt"
	"strings"
	"t-alk/internal/tui/feed"
	"t-alk/internal/tui/helpers"
	"t-alk/internal/tui/layout"
	"t-alk/internal/tui/styles"
	"t-alk/internal/types"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type WindowProps struct {
	Size   types.Size
	Layout types.LayoutType

	Audio bool
	Video bool
}

// / Main compositor for the all ui
// / All other occestration is done from here
func NewWindow(props WindowProps) tea.View {
	if props.Size.Width <= 0 || props.Size.Height <= 0 {
		v := tea.NewView("")
		v.AltScreen = true
		return v
	}

	var s strings.Builder

	mainView := styles.WithStyle().BorderStyle(lipgloss.NormalBorder())

	feeds := []feed.Feed{
		feed.New("Ayobami"),
		feed.New("Emmanuel"),
		feed.New("Ifeoluwa"),
		feed.New("Ilerioluwa"),
		feed.New("Dorcas"),
		feed.New("Eiojo"),
	}

	audioText := "mute"
	videoText := "enable video"

	if !props.Audio {
		audioText = "unmute"
	}
	if !props.Video {
		videoText = "disable video"
	}

	help := fmt.Sprintf("l: cycle layout • m: %s • v: %s • s: show participants", audioText, videoText)
	help = helpers.Truncate(help, props.Size.Width)

	frameW, frameH := mainView.GetFrameSize()
	size := types.Size{
		Width:  props.Size.Width - frameW,
		Height: props.Size.Height - frameH - lipgloss.Height(help),
	}

	s.WriteString(lipgloss.JoinVertical(lipgloss.Top, mainView.Render(layout.RenderLayout(props.Layout, size, feeds...)), help))

	v := tea.NewView(s.String())
	v.AltScreen = true

	return v
}
