package media

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"sync"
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


type MediaStream struct {
	Audio chan []byte
	Video chan []byte
	done  chan struct{}

	err    error
	stderr bytes.Buffer

	ctx context.Context
	cmd *exec.Cmd

	wg sync.WaitGroup
}

func New(ctx context.Context) *MediaStream {
	audioChan := make(chan []byte)
	videoChan := make(chan []byte)
	doneChan := make(chan struct{})

	return &MediaStream{
		Audio: audioChan,
		Video: videoChan,
		ctx:   ctx,
		done:  doneChan,
	}
}

func (s *MediaStream) Start() (err error) {
	audioR, audioW, err := os.Pipe()
	if err != nil {
		return
	}
	defer audioW.Close()

	c := exec.CommandContext(s.ctx, "ffmpeg", []string{
		"-loglevel", "error", "-f", "avfoundation", "-framerate", "30", "-i", "0:0",
		"-map", "0:v", "-vf", fmt.Sprintf("scale=%d:%d,fps=%d", VIDEO_WIDTH, VIDEO_HEIGHT, FPS), "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1",
		"-map", "0:a", "-f", "s16le", "-ac", strconv.Itoa(CHANNELS), "-ar", strconv.Itoa(SAMPLE_RATE), "pipe:3",
	}...)
	videoR, err := c.StdoutPipe()
	if err != nil {
		return
	}

	c.ExtraFiles = []*os.File{audioW}
	c.Stderr = &s.stderr

	if err = c.Start(); err != nil {
		audioR.Close()
		videoR.Close()
		return
	}
	s.cmd = c

	s.wg.Go(func() { s.readAudio(audioR) })
	s.wg.Go(func() { s.readVideo(videoR) })

	go func() {
		s.wg.Wait()
		err := s.cmd.Wait()
		if s.ctx.Err() != nil && err != nil {
			s.err = s.ctx.Err()
		} else if err != nil {
			s.err = fmt.Errorf("%s: %s", err.Error(), s.stderr.String())
		} else {
			s.err = nil
		}
		close(s.done)
	}()

	return
}

func (s *MediaStream) Wait() error {
	<-s.done
	return s.err
}

func (s *MediaStream) readAudio(audioR io.ReadCloser) {
	defer close(s.Audio)
	defer audioR.Close()

	for {
		chunk := make([]byte, AUDIO_CHUNK_SIZE)
		_, err := io.ReadFull(audioR, chunk)
		if err != nil {
			return
		}
		select {
		case s.Audio <- chunk:
		case <-s.ctx.Done():
			return
		default:
		}
	}
}

func (s *MediaStream) readVideo(videoR io.ReadCloser) {
	defer close(s.Video)

	for {
		frame := make([]byte, BYTES_PER_PIXEL)
		_, err := io.ReadFull(videoR, frame)
		if err != nil {
			return
		}
		select {
		case s.Video <- frame:
		case <-s.ctx.Done():
			return
		default:
			// noop
		}
	}
}
