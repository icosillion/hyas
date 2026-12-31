package ui

import (
	"fmt"
	"io"
	"sync"
	"time"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner renders an animated terminal spinner while long-running work is in progress.
// When disabled (e.g. non-TTY or TERM=dumb), all methods are safe no-ops.
type Spinner struct {
	w       io.Writer
	enabled bool
	color   bool

	mu      sync.Mutex
	msg     string
	running bool
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

// NewSpinner creates a Spinner writing to p.Err when p.ErrTTY is true.
func NewSpinner(p *Printer) *Spinner {
	return &Spinner{
		w:       p.Err,
		enabled: p.ErrTTY,
		color:   p.ErrColor,
	}
}

// Start begins animating the spinner with the given message.
func (s *Spinner) Start(msg string) {
	s.mu.Lock()
	if !s.enabled || s.running {
		s.msg = msg
		s.mu.Unlock()
		return
	}
	s.msg = msg
	s.running = true
	s.stopCh = make(chan struct{})
	s.wg.Add(1)
	s.mu.Unlock()

	go s.loop()
}

// Update changes the message displayed next to the spinner.
func (s *Spinner) Update(msg string) {
	s.mu.Lock()
	s.msg = msg
	s.mu.Unlock()
}

// Stop halts the spinner and clears the current terminal line.
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	close(s.stopCh)
	s.mu.Unlock()

	s.wg.Wait()
	if s.enabled {
		fmt.Fprint(s.w, "\r\033[K")
	}
}

func (s *Spinner) loop() {
	defer s.wg.Done()
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()

	idx := 0
	s.render(spinnerFrames[idx])

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			idx = (idx + 1) % len(spinnerFrames)
			s.render(spinnerFrames[idx])
		}
	}
}

func (s *Spinner) render(frame string) {
	s.mu.Lock()
	msg := s.msg
	s.mu.Unlock()

	if s.color {
		fmt.Fprintf(s.w, "\r\033[K%s%s%s %s", Cyan, frame, Reset, msg)
	} else {
		fmt.Fprintf(s.w, "\r\033[K%s %s", frame, msg)
	}
}
