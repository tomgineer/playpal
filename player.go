package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/flac"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
)

// Player controls audio playback and progress.
type Player struct {
	mu            sync.Mutex
	streamer      beep.StreamSeekCloser
	ctrl          *beep.Ctrl
	format        beep.Format
	sampleRate    beep.SampleRate
	doneCh        chan struct{}
	initialized   bool
}

// NewPlayer creates a ready-to-use audio player.
func NewPlayer() *Player {
	return &Player{
		doneCh: make(chan struct{}, 1),
	}
}

// Play loads and starts playback for a single file.
func (p *Player) Play(path string) (<-chan struct{}, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if err := p.stopLocked(); err != nil {
		return nil, err
	}

	for len(p.doneCh) > 0 {
		<-p.doneCh
	}

	streamer, format, err := decodeAudio(path)
	if err != nil {
		return nil, err
	}

	if !p.initialized || format.SampleRate != p.sampleRate {
		bufferSize := format.SampleRate.N(time.Second / 10)
		if bufferSize < 1024 {
			bufferSize = 1024
		}
		if err := speaker.Init(format.SampleRate, bufferSize); err != nil {
			streamer.Close()
			return nil, err
		}
		p.initialized = true
		p.sampleRate = format.SampleRate
	}

	ctrl := &beep.Ctrl{Streamer: streamer, Paused: false}

	p.streamer = streamer
	p.ctrl = ctrl
	p.format = format

	speaker.Clear()
	speaker.Play(beep.Seq(ctrl, beep.Callback(func() {
		p.doneCh <- struct{}{}
	})))

	return p.doneCh, nil
}

// Stop halts playback and closes the current stream.
func (p *Player) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.stopLocked()
}

// TogglePause toggles pause/resume for the active stream.
func (p *Player) TogglePause() bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.ctrl == nil {
		return false
	}

	speaker.Lock()
	p.ctrl.Paused = !p.ctrl.Paused
	paused := p.ctrl.Paused
	speaker.Unlock()
	return paused
}

// SeekRelative jumps forward or backward by the provided duration.
func (p *Player) SeekRelative(delta time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.streamer == nil {
		return
	}

	seekSamples := p.format.SampleRate.N(delta)
	current := p.streamer.Position()
	target := current + seekSamples

	if target < 0 {
		target = 0
	}
	if max := p.streamer.Len(); max > 0 && target > max {
		target = max
	}

	speaker.Lock()
	_ = p.streamer.Seek(target)
	speaker.Unlock()
}

// Progress returns the current and total playback positions.
func (p *Player) Progress() (time.Duration, time.Duration, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.streamer == nil {
		return 0, 0, false
	}

	speaker.Lock()
	totalSamples := p.streamer.Len()
	currentSamples := p.streamer.Position()
	speaker.Unlock()

	total := p.format.SampleRate.D(totalSamples)
	current := p.format.SampleRate.D(currentSamples)

	return current, total, true
}

func (p *Player) stopLocked() error {
	if p.streamer == nil {
		return nil
	}
	speaker.Clear()
	err := p.streamer.Close()
	p.streamer = nil
	p.ctrl = nil
	return err
}

func decodeAudio(path string) (beep.StreamSeekCloser, beep.Format, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, beep.Format{}, err
	}

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".mp3":
		streamer, format, err := mp3.Decode(file)
		if err != nil {
			file.Close()
		}
		return streamer, format, err
	case ".flac":
		streamer, format, err := flac.Decode(file)
		if err != nil {
			file.Close()
		}
		return streamer, format, err
	default:
		file.Close()
		return nil, beep.Format{}, errors.New("unsupported audio format")
	}
}
