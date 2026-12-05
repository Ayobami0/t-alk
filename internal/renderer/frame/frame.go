package frame


type Frame struct {
	Width  int
	Height int
	Pixels [][]Pixel
}


func NewFromBytes(bytes []byte, width, height int) Frame {
	pixels := make([][]Pixel, height)
	for y := range height {
		pixels[y] = make([]Pixel, width)
		for x := range width {
			index := (y*width + x) * 3
			if index+2 < len(bytes) {
				pixels[y][x] = Pixel{
					R: bytes[index],
					G: bytes[index+1],
					B: bytes[index+2],
				}
			}
		}
	}

	return Frame{
		Width:  width,
		Height: height,
		Pixels: pixels,
	}
}
