package media_test

import (
	"context"
	"errors"
	"t-alk/internal/media"
	"testing"
	"time"
)

func TestStreamCreatedSuccessfully(t *testing.T) {
	// cancel after 3 secs
	ctx, cancel := context.WithTimeout(t.Context(), time.Second*3)
	defer cancel()

	stream := media.New(ctx)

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

	stream := media.New(ctx)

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

	stream := media.New(ctx)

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
