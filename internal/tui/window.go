package tui

import (
	"fmt"
	"strings"
	"t-alk/internal/types"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// / Main compositor for the all ui
// / All other occestration is done from here
func newWindow(m tuiModel) tea.View {
	var s strings.Builder

	mainView := withStyle().BorderStyle(lipgloss.NormalBorder())

	feeds := []feed{
		newFeed("Ayobami"),
		newFeed("Emmanuel"),
		newFeed("Ifeoluwa"),
		newFeed("Ilerioluwa"),
		newFeed("Dorcas"),
		newFeed("Eiojo"),
	}

	audioText := "mute"
	videoText := "enable video"

	if m.audio {
		audioText = "unmute"
	}
	if m.video {
		videoText = "disable video"
	}

	if m.size.Width <= 0 || m.size.Height <= 0 {
		v := tea.NewView("")
		v.AltScreen = true
		return v
	}

	help := fmt.Sprintf("l: cycle layout • m: %s • v: %s • s: show participants", audioText, videoText)
	help = truncate(help, m.size.Width)

	frameW, frameH := mainView.GetFrameSize()
	size := types.Size{
		Width:  m.size.Width - frameW,
		Height: m.size.Height - frameH - lipgloss.Height(help),
	}

	s.WriteString(lipgloss.JoinVertical(lipgloss.Top, mainView.Render(renderLayout(m.layout, size, feeds...)), help))

	v := tea.NewView(s.String())
	v.AltScreen = true

	return v
}
