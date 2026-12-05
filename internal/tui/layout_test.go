package tui

import (
	"fmt"
	"strings"
	"testing"

	"t-alk/internal/types"

	"charm.land/lipgloss/v2"
)

var testSizes = []types.Size{
	{Width: 3, Height: 3},
	{Width: 20, Height: 6},
	{Width: 80, Height: 24},
	{Width: 81, Height: 25},
	{Width: 200, Height: 60},
	{Width: 40, Height: 100},
}

var testLayouts = []types.LayoutType{types.GRID, types.SPEAKER}

func makeFeeds(n int) []feed {
	feeds := make([]feed, n)
	for i := range feeds {
		feeds[i] = newFeed(fmt.Sprintf("Participant with a long name %d", i))
	}
	return feeds
}

func TestSplit(t *testing.T) {
	for total := 0; total <= 50; total++ {
		for n := 1; n <= 12; n++ {
			parts := split(total, n)
			if len(parts) != n {
				t.Fatalf("split(%d,%d): got %d parts", total, n, len(parts))
			}
			sum, lo, hi := 0, parts[0], parts[0]
			for _, p := range parts {
				sum += p
				lo, hi = min(lo, p), max(hi, p)
			}
			if sum != total || hi-lo > 1 {
				t.Fatalf("split(%d,%d) = %v: sum %d, spread %d", total, n, parts, sum, hi-lo)
			}
		}
	}
	if split(10, 0) != nil {
		t.Fatal("split with n=0 should return nil")
	}
}

func TestLayoutFillsBudget(t *testing.T) {
	for _, layout := range testLayouts {
		for _, size := range testSizes {
			for n := 1; n <= 9; n++ {
				name := fmt.Sprintf("%s/%dx%d/%d", layout, size.Width, size.Height, n)
				t.Run(name, func(t *testing.T) {
					out := renderLayout(layout, size, makeFeeds(n)...)
					if w, h := lipgloss.Width(out), lipgloss.Height(out); w != size.Width || h != size.Height {
						t.Fatalf("got %dx%d, want %dx%d\n%s", w, h, size.Width, size.Height, out)
					}
				})
			}
		}
	}
}

func TestTooSmall(t *testing.T) {
	for _, size := range []types.Size{{Width: 0, Height: 0}, {Width: -3, Height: -2}, {Width: 2, Height: 10}, {Width: 10, Height: 2}} {
		out := renderLayout(types.GRID, size, makeFeeds(4)...)
		if size.Width > 0 && size.Height > 0 {
			if lipgloss.Width(out) != size.Width || lipgloss.Height(out) != size.Height {
				t.Fatalf("%v: notice does not fill budget", size)
			}
		} else if out != "" {
			t.Fatalf("%v: expected empty output", size)
		}
	}
}

func TestSpeakerOverflowSummarisesWatchers(t *testing.T) {
	out := renderLayout(types.SPEAKER, types.Size{Width: 100, Height: 9}, makeFeeds(9)...)
	if !strings.Contains(out, "+6 more") {
		t.Fatalf("expected '+6 more' tile:\n%s", out)
	}
}

func TestWindowMatchesTerminal(t *testing.T) {
	for _, layout := range testLayouts {
		for _, size := range []types.Size{{Width: 80, Height: 24}, {Width: 81, Height: 25}, {Width: 120, Height: 40}, {Width: 30, Height: 10}} {
			m := tuiModel{size: size, layout: layout}
			content := newWindow(m).Content
			if w, h := lipgloss.Width(content), lipgloss.Height(content); w != size.Width || h != size.Height {
				t.Errorf("%s %v: window is %dx%d", layout, size, w, h)
			}
		}
	}
}
