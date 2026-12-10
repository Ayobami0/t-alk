package feed

import (
	"t-alk/internal/tui/helpers"
	"t-alk/internal/tui/styles"
	"t-alk/internal/types"

	"charm.land/lipgloss/v2"
)

type Feed struct {
	height int
	width  int
	name   string
}

func (f *Feed) SetSize(size types.Size) {
	f.height = size.Height
	f.width = size.Width
}

func (f Feed) Render() string {
	s := styles.WithStyle().Border(lipgloss.RoundedBorder()).Width(f.width).Height(f.height).AlignVertical(lipgloss.Bottom)
	inner := f.width - s.GetHorizontalFrameSize()
	return s.Render(helpers.Truncate(f.name, inner))
}

func New(name string) Feed {
	return Feed{
		name: name,
	}
}
