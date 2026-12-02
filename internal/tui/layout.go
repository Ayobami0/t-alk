package tui

import (
	"fmt"
	"math"

	"t-alk/internal/types"

	"charm.land/lipgloss/v2"
)

const (
	minTileW = 3
	minTileH = 3

	speakerRatio = 0.7

	cellAspect = 2.0
)

func renderLayout(layout types.LayoutType, termSize Size, feeds ...feed) string {
	if len(feeds) == 0 || termSize.width < minTileW || termSize.height < minTileH {
		return renderTooSmall(termSize)
	}

	switch layout {
	case types.SPEAKER:
		return renderSpeaker(termSize, feeds...)
	default:
		return renderGrid(termSize, feeds...)
	}
}

func split(total, n int) []int {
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

func gridCols(termSize Size, n int) int {
	best, bestScore := 0, -1.0
	for cols := 1; cols <= n; cols++ {
		rows := int(math.Ceil(float64(n) / float64(cols)))
		w, h := termSize.width/cols, termSize.height/rows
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

func renderGrid(termSize Size, feeds ...feed) string {
	count := len(feeds)
	cols := gridCols(termSize, count)
	if cols == 0 {
		return renderTooSmall(termSize)
	}
	rows := int(math.Ceil(float64(count) / float64(cols)))

	heights := split(termSize.height, rows)
	grid := make([]string, 0, rows)

	for row := range rows {
		start := row * cols
		end := min(start+cols, count)
		widths := split(termSize.width, end-start)

		rendered := make([]string, 0, end-start)
		for i, f := range feeds[start:end] {
			f.SetSize(Size{width: widths[i], height: heights[row]})
			rendered = append(rendered, f.Render())
		}

		grid = append(grid, lipgloss.JoinHorizontal(lipgloss.Top, rendered...))
	}

	return lipgloss.JoinVertical(lipgloss.Left, grid...)
}

func renderSpeaker(termSize Size, feeds ...feed) string {
	// TODO: once possible, the active speaker will be taken from the state
	speaker := feeds[0]
	watchers := feeds[1:]

	speakerWidth := int(float64(termSize.width) * speakerRatio)
	watcherWidth := termSize.width - speakerWidth

	if len(watchers) == 0 || watcherWidth < minTileW || speakerWidth < minTileW {
		speaker.SetSize(termSize)
		return speaker.Render()
	}

	speaker.SetSize(Size{width: speakerWidth, height: termSize.height})

	slots := min(len(watchers), termSize.height/minTileH)
	visible := watchers
	if slots < len(watchers) {
		hidden := len(watchers) - (slots - 1)
		visible = append(watchers[:slots-1:slots-1], newFeed(fmt.Sprintf("+%d more", hidden)))
	}

	heights := split(termSize.height, len(visible))
	column := make([]string, 0, len(visible))
	for i, f := range visible {
		f.SetSize(Size{width: watcherWidth, height: heights[i]})
		column = append(column, f.Render())
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		speaker.Render(),
		lipgloss.JoinVertical(lipgloss.Left, column...),
	)
}

func renderTooSmall(termSize Size) string {
	if termSize.width <= 0 || termSize.height <= 0 {
		return ""
	}
	msg := truncate("terminal too small", termSize.width)
	return lipgloss.Place(termSize.width, termSize.height, lipgloss.Center, lipgloss.Center, msg)
}
