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
	"t-alk/internal/types"
)

type MediaStreamConfig struct {
	VideoSize          types.Size
	VideoBytesPerPixel int
	FPS                int

	AudioSampleRate     int
	AudioChannels       int
	AudioChunkMs        int
	AudioBytesPerSample int
}

type MediaStream struct {
	Audio chan []byte
	Video chan []byte
	done  chan struct{}

	config MediaStreamConfig

	err    error
	stderr bytes.Buffer

	ctx context.Context
	cmd *exec.Cmd

	wg sync.WaitGroup
}

func New(ctx context.Context, config MediaStreamConfig) *MediaStream {
	audioChan := make(chan []byte)
	videoChan := make(chan []byte)
	doneChan := make(chan struct{})

	return &MediaStream{
		Audio:  audioChan,
		Video:  videoChan,
		ctx:    ctx,
		done:   doneChan,
		config: config,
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
		"-map", "0:v", "-vf", fmt.Sprintf("scale=%d:%d,fps=%d", s.config.VideoSize.Width, s.config.VideoSize.Height, s.config.FPS), "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1",
		"-map", "0:a", "-f", "s16le", "-ac", strconv.Itoa(s.config.AudioChannels), "-ar", strconv.Itoa(s.config.AudioSampleRate), "pipe:3",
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
		chunk := make([]byte, s.audioChunkSize())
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
		frame := make([]byte, s.videoFrameSize())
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

func (s *MediaStream) audioChunkSize() int {
	return s.config.AudioSampleRate * s.config.AudioChunkMs / 1000 * s.config.AudioChannels * s.config.AudioBytesPerSample
}

func (s *MediaStream) videoFrameSize() int {
	return s.config.VideoSize.Width * s.config.VideoSize.Height * s.config.VideoBytesPerPixel
}
