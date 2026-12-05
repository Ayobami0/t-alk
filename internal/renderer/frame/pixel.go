package frame

import "fmt"

type Pixel struct {
	R uint8
	G uint8
	B uint8
}

func (p Pixel) Fg() string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", p.R, p.G, p.B)
}

func (p Pixel) Bg() string {
	return fmt.Sprintf("\033[48;2;%d;%d;%dm", p.R, p.G, p.B)
}
