package strategy

import (
	"fmt"
	"t-alk/internal/renderer/frame"
)

const (
	HALF_BLOCK = "▀"
	RESET      = "\033[0m"
	REDRAW     = "\033[H"
)

type HalfBlockRenderer struct{}

// RenderFrame renders a frame using half-block characters.
func (hr HalfBlockRenderer) RenderFrame(frame frame.Frame) {
	fmt.Print(REDRAW)
	for y := 0; y < frame.Height-1; y += 2 {
		for x := range frame.Width {
			tp := frame.Pixels[y][x]
			bp := frame.Pixels[y+1][x]
			fmt.Print(tp.Fg(), bp.Bg(), HALF_BLOCK)
		}
		fmt.Println(RESET)
	}
}
