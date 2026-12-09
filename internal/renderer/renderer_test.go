package renderer_test

import (
	"context"
	"fmt"
	"image/jpeg"
	"os"
	"sync"
	"t-alk/internal/media"
	"t-alk/internal/renderer"
	"t-alk/internal/types"
	"testing"
	"time"
)

const (
	FPS = 15

	VIDEO_WIDTH      = 120
	VIDEO_HEIGHT     = 68
	BYTES_PER_PIXEL  = 3
	VIDEO_FRAME_SIZE = VIDEO_WIDTH * VIDEO_HEIGHT * BYTES_PER_PIXEL

	SAMPLE_RATE      = 48000
	CHANNELS         = 1
	BYTES_PER_SAMPLE = 2
	AUDIO_CHUNK_MS   = 20
	AUDIO_CHUNK_SIZE = SAMPLE_RATE * AUDIO_CHUNK_MS / 1000 * CHANNELS * BYTES_PER_SAMPLE
)

func TestRendererWithImageFrames(t *testing.T) {
	// Create a channel to simulate video frames
	wg := sync.WaitGroup{}
	frames := make(chan []byte)

	// Start a goroutine to send video frames to the channel
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("could not get cwd. got: %v", err)
	}
	t.Log(cwd)

	renderer := renderer.New(frames, types.Size{Width: 120, Height: 68})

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

	c := renderer.Render()

	for s := range c {
		fmt.Println(s)
	}

	if renderer.Err() != nil {
		t.Fatalf("expected nil got: %v", renderer.Err())
	}

	wg.Wait()
}

func TestRendererWithCameraFrames(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second*10)
	defer cancel()
	m := media.New(ctx, media.MediaStreamConfig{
		FPS:                FPS,
		VideoSize:          types.Size{Width: VIDEO_WIDTH, Height: VIDEO_HEIGHT},
		VideoBytesPerPixel: BYTES_PER_PIXEL,

		AudioSampleRate:     SAMPLE_RATE,
		AudioChannels:       CHANNELS,
		AudioChunkMs:        AUDIO_CHUNK_MS,
		AudioBytesPerSample: BYTES_PER_SAMPLE,
	})
	r := renderer.New(m.Video, types.Size{Width: VIDEO_WIDTH, Height: VIDEO_HEIGHT})

	err := m.Start()
	if err != nil {
		t.Fatalf("Failed to start media: %v", err)
	}

	c := r.Render()

	for s := range c {
		fmt.Println(s)
	}

	if r.Err() != nil {
		t.Fatalf("expected nil got: %v", r.Err())
	}

	m.Wait()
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
