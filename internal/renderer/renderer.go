package renderer

import (
	"t-alk/internal/renderer/frame"
	"t-alk/internal/renderer/strategy"
	"t-alk/internal/types"
)

type Renderer struct {
	// channel is a channel that receives byte slices representing frames to be rendered.
	// The channel is to be closed when there are no more frames to be rendered.
	channel <-chan []byte

	strategy strategy.RendererStrategy

	size types.Size
}

func New(frames <-chan []byte, size types.Size) *Renderer {
	strategy := strategy.HalfBlockRenderer{} // TODO: this will be generated at runtime later
	return &Renderer{
		channel:  frames,
		strategy: strategy,
		size:     size,
	}
}

func (r Renderer) Render() (error) {
	for bytes := range r.channel {
		f, err := frame.NewFromBytes(bytes, r.size.Width, r.size.Height)
		if (err != nil) {
			return  err
		}
		r.strategy.RenderFrame(f)
	}
	return nil
}
