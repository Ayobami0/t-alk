package tui

import (
	"fmt"
	"os"
	"t-alk/internal/tui/model"

	tea "charm.land/bubbletea/v2"
)

func Run() {
	model := model.New()
	tp := tea.NewProgram(model)

	if _, err := tp.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Oof: %v\n", err)
	}
}
