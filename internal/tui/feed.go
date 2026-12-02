package tui

import "charm.land/lipgloss/v2"

type feed struct {
	height int
	width  int
	name   string
}

func (f *feed) SetSize(size Size) {
	f.height = size.height
	f.width = size.width
}

func (f feed) Render() string {
	s := withStyle().Border(lipgloss.RoundedBorder()).Width(f.width).Height(f.height).AlignVertical(lipgloss.Bottom)
	inner := f.width - s.GetHorizontalFrameSize()
	return s.Render(truncate(f.name, inner))
}

func newFeed(name string) feed {
	return feed{
		name: name,
	}
}
