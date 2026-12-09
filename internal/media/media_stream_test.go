package media_test

import (
	"context"
	"errors"
	"t-alk/internal/media"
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

var (
	mediaStreamConfig = media.MediaStreamConfig{
		FPS:                FPS,
		VideoSize:          types.Size{Width: VIDEO_WIDTH, Height: VIDEO_HEIGHT},
		VideoBytesPerPixel: BYTES_PER_PIXEL,

		AudioSampleRate:     SAMPLE_RATE,
		AudioChannels:       CHANNELS,
		AudioChunkMs:        AUDIO_CHUNK_MS,
		AudioBytesPerSample: BYTES_PER_SAMPLE,
	}
)

func TestStreamCreatedSuccessfully(t *testing.T) {
	// cancel after 3 secs
	ctx, cancel := context.WithTimeout(t.Context(), time.Second*3)
	defer cancel()

	stream := media.New(ctx, mediaStreamConfig)

	err := stream.Start()

	if err != nil {
		t.Fatalf("expected nil. got %e", err)
	}

	if err := stream.Wait(); err != nil {
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected nil. got %v", err)
		}
	}
}

func TestStreamVideoBytes(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	stream := media.New(ctx, mediaStreamConfig)

	err := stream.Start()

	if err != nil {
		t.Fatalf("expected nil. got %e", err)
	}

	video := stream.Video
	length := 0
	i := 0

	for v := range video {
		length += len(v)

		if i == 30 {
			break
		}
		i++

	}

	if length == 0 {
		t.Logf("expected bytes to not be zero")
		t.Fail()
	}
	cancel()

	if err := stream.Wait(); err != nil {
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected nil. got %v", err)
		}
	}
}

func TestStreamAudioBytes(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	stream := media.New(ctx, mediaStreamConfig)

	err := stream.Start()

	if err != nil {
		t.Fatalf("expected nil. got %e", err)
	}

	audio := stream.Audio
	length := 0
	i := 0

	for v := range audio {
		length += len(v)

		if i == 30 {
			break
		}
		i++
	}

	if length == 0 {
		t.Logf("expected bytes to not be zero")
		t.Fail()
	}
	cancel()

	if err := stream.Wait(); err != nil {
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected nil. got %v", err)
		}
	}

}
