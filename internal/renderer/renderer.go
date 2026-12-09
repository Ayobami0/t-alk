package renderer

import (
	"t-alk/internal/renderer/frame"
	"t-alk/internal/renderer/strategy"
	"t-alk/internal/types"
)

type Renderer struct {
	// in is a in that receives byte slices representing frames to be rendered.
	// The in is to be closed when there are no more frames to be rendered.
	in <-chan []byte

	strategy strategy.RendererStrategy

	size types.Size

	err error
}

func New(frames <-chan []byte, size types.Size) *Renderer {
	strategy := strategy.HalfBlockRenderer{} // TODO: this will be generated at runtime later

	return &Renderer{
		in:       frames,
		strategy: strategy,
		size:     size,
	}
}

func (r *Renderer) Err() error {
	return r.err
}

func (r *Renderer) Render() (<-chan string) {
	out := make(chan string)
	go func() {
		defer close(out)
		for bytes := range r.in {
			f, err := frame.NewFromBytes(bytes, r.size.Width, r.size.Height)
			if err != nil {
				r.err = err
				close(out)
				return
			}
			s := r.strategy.RenderFrame(f)
			out <- s
		}
	}()

	return out
}
