package layout

import (
	"fmt"
	"math"

	"t-alk/internal/tui/feed"
	"t-alk/internal/tui/helpers"
	"t-alk/internal/types"

	"charm.land/lipgloss/v2"
)

const (
	minTileW = 3
	minTileH = 3

	speakerRatio = 0.7

	cellAspect = 2.0
)

func RenderLayout(layout types.LayoutType, termSize types.Size, feeds ...feed.Feed) string {
	if len(feeds) == 0 || termSize.Width < minTileW || termSize.Height < minTileH {
		return renderTooSmall(termSize)
	}

	switch layout {
	case types.SPEAKER:
		return renderSpeaker(termSize, feeds...)
	default:
		return renderGrid(termSize, feeds...)
	}
}

func Split(total, n int) []int {
	if n <= 0 {
		return nil
	}
	parts := make([]int, n)
	base, rem := total/n, total%n
	for i := range parts {
		parts[i] = base
		if i < rem {
			parts[i]++
		}
	}
	return parts
}

func gridCols(termSize types.Size, n int) int {
	best, bestScore := 0, -1.0
	for cols := 1; cols <= n; cols++ {
		rows := int(math.Ceil(float64(n) / float64(cols)))
		w, h := termSize.Width/cols, termSize.Height/rows
		if w < minTileW || h < minTileH {
			continue
		}
		score := math.Min(float64(w)/cellAspect, float64(h))
		if score > bestScore {
			best, bestScore = cols, score
		}
	}
	return best
}

func renderGrid(termSize types.Size, feeds ...feed.Feed) string {
	count := len(feeds)
	cols := gridCols(termSize, count)
	if cols == 0 {
		return renderTooSmall(termSize)
	}
	rows := int(math.Ceil(float64(count) / float64(cols)))

	heights := Split(termSize.Height, rows)
	grid := make([]string, 0, rows)

	for row := range rows {
		start := row * cols
		end := min(start+cols, count)
		widths := Split(termSize.Width, end-start)

		rendered := make([]string, 0, end-start)
		for i, f := range feeds[start:end] {
			f.SetSize(types.Size{Width: widths[i], Height: heights[row]})
			rendered = append(rendered, f.Render())
		}

		grid = append(grid, lipgloss.JoinHorizontal(lipgloss.Top, rendered...))
	}

	return lipgloss.JoinVertical(lipgloss.Left, grid...)
}

func renderSpeaker(termSize types.Size, feeds ...feed.Feed) string {
	// TODO: once possible, the active speaker will be taken from the state
	speaker := feeds[0]
	watchers := feeds[1:]

	speakerWidth := int(float64(termSize.Width) * speakerRatio)
	watcherWidth := termSize.Width - speakerWidth

	if len(watchers) == 0 || watcherWidth < minTileW || speakerWidth < minTileW {
		speaker.SetSize(termSize)
		return speaker.Render()
	}

	speaker.SetSize(types.Size{Width: speakerWidth, Height: termSize.Height})

	slots := min(len(watchers), termSize.Height/minTileH)
	visible := watchers
	if slots < len(watchers) {
		hidden := len(watchers) - (slots - 1)
		visible = append(watchers[:slots-1:slots-1], feed.New(fmt.Sprintf("+%d more", hidden)))
	}

	heights := Split(termSize.Height, len(visible))
	column := make([]string, 0, len(visible))
	for i, f := range visible {
		f.SetSize(types.Size{Width: watcherWidth, Height: heights[i]})
		column = append(column, f.Render())
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		speaker.Render(),
		lipgloss.JoinVertical(lipgloss.Left, column...),
	)
}

func renderTooSmall(termSize types.Size) string {
	if termSize.Width <= 0 || termSize.Height <= 0 {
		return ""
	}
	msg := helpers.Truncate("terminal too small", termSize.Width)
	return lipgloss.Place(termSize.Width, termSize.Height, lipgloss.Center, lipgloss.Center, msg)
}
