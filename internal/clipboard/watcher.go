package clipboard

import (
	"os/exec"
	"strings"
	"time"
)

// Watcher polls the macOS clipboard every 500ms and sends new content to Ch.
type Watcher struct {
	Ch       chan string
	stopCh   chan struct{}
	last     string
	interval time.Duration
}

func NewWatcher() *Watcher {
	return &Watcher{
		Ch:       make(chan string, 64),
		stopCh:   make(chan struct{}),
		interval: 500 * time.Millisecond,
	}
}

func (w *Watcher) Start() {
	go func() {
		for {
			select {
			case <-w.stopCh:
				return
			case <-time.After(w.interval):
				cur := w.read()
				if cur != "" && cur != w.last {
					w.last = cur
					w.Ch <- cur
				}
			}
		}
	}()
}

func (w *Watcher) Stop() {
	close(w.stopCh)
}

func (w *Watcher) read() string {
	out, err := exec.Command("pbpaste").Output()
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(out), "\n")
}

// WriteToClipboard copies text to the macOS clipboard using pbcopy.
func WriteToClipboard(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
