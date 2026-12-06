package renderer_test

import (
	"fmt"
	"image/jpeg"
	"os"
	"sync"
	"t-alk/internal/renderer"
	"t-alk/internal/types"
	"testing"
	"time"
)

func TestRenderer(t *testing.T) {
	// Create a channel to simulate video frames
	wg := sync.WaitGroup{}
	frames := make(chan []byte)

	// Start a goroutine to send video frames to the channel
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("could not get cwd. got: %v", err)
	}
	t.Log(cwd)

	renderer := renderer.New(frames, types.Size{Width: 120, Height: 68}) // test image is 120x60 pixels

	wg.Go(func() {
		for i := range 4 {
			bytes, err := getImageBytes(fmt.Sprintf("%s/test_frames/frame_%d.jpg", cwd, i+1))
			if err != nil {
				t.Errorf("Failed to get image bytes: %v", err)
				return
			}
			frames <- bytes
			time.Sleep(time.Millisecond * 250)
		}

		close(frames)
	})

	renderer.Render()
	wg.Wait()
}

// getImageBytes reads an image file and returns its bytes.
func getImageBytes(image_path string) ([]byte, error) {
	f, err := os.Open(image_path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, err := jpeg.Decode(f)
	if err != nil {
		return nil, err
	}

	imageBytes := make([]byte, 0)

	rect := img.Bounds()

	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			imageBytes = append(imageBytes, byte(r>>8), byte(g>>8), byte(b>>8))
		}
	}

	return imageBytes, nil
}
