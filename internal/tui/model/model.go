package model

import (
	"t-alk/internal/tui/view"
	"t-alk/internal/types"

	tea "charm.land/bubbletea/v2"
)

type TUIModel struct {
	size   types.Size
	layout types.LayoutType
	audio  bool
	video  bool

	// TODO: dummy, to be removed
	participantCount int
}

func New() TUIModel {
	// setup values to be loaded from config

	return TUIModel{
		layout:           types.GRID,
		participantCount: 2,
	}
}

func (t TUIModel) Init() tea.Cmd {
	return tea.RequestWindowSize
}

func (t TUIModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			fallthrough
		case "q":
			return t, tea.Quit
		case "l":
			t.layout = t.layout.NextLayout()
		case "m":
			t.audio = !t.audio
		case "v":
			t.video = !t.video
		}
	case tea.WindowSizeMsg:
		t.size = types.Size{Width: msg.Width, Height: msg.Height}
	}
	return t, nil
}

func (t TUIModel) View() tea.View {
	return view.NewWindow(t.buildWindowProps())
}

func (t TUIModel) buildWindowProps() view.WindowProps {
	return view.WindowProps{
		Video:  t.video,
		Audio:  t.audio,
		Layout: t.layout,
		Size:   t.size,
	}
}
