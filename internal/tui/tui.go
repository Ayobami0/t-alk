package tui

import (
	"fmt"
	"os"
	"t-alk/internal/types"

	tea "charm.land/bubbletea/v2"
)

type tuiModel struct {
	size   types.Size
	layout types.LayoutType
	audio  bool
	video  bool

	// TODO: dummy, to be removed
	participantCount int
}

func initial() tuiModel {
	// setup values to be loaded from config
	//


	return tuiModel{
		layout:           types.GRID,
		participantCount: 2,
	}
}

func Run() {
	tp := tea.NewProgram(initial())

	if _, err := tp.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Oof: %v\n", err)
	}
}

func (t tuiModel) Init() tea.Cmd {
	return tea.RequestWindowSize
}

func (t tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			fallthrough
		case "q":
			return t, tea.Quit
		case "l":
			t.layout = cycleLayout(t.layout)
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

func (t tuiModel) View() tea.View {
	return newWindow(t)
}
