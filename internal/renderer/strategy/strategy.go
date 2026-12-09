package strategy

import "t-alk/internal/renderer/frame"

type RendererStrategy interface {
	RenderFrame(frame.Frame) string
}
