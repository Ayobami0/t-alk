package frame

import "fmt"

type Frame struct {
	Width  int
	Height int
	Pixels [][]Pixel
}

func NewFromBytes(bytes []byte, width, height int) (Frame, error) {
	if len(bytes) != width*height*3 {
		return Frame{}, fmt.Errorf("invalid byte length for frame: expected %d, got %d", width*height*3, len(bytes))
	}
	pixels := make([][]Pixel, height)
	for y := range height {
		pixels[y] = make([]Pixel, width)
		for x := range width {
			index := (y*width + x) * 3
			pixels[y][x] = Pixel{
				R: bytes[index],
				G: bytes[index+1],
				B: bytes[index+2],
			}
		}
	}

	return Frame{
		Width:  width,
		Height: height,
		Pixels: pixels,
	}, nil
}
