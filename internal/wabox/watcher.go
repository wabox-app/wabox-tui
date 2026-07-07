package wabox

import (
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watcher coalesces filesystem activity on the paths state --json reports into
// a single "something changed, refresh" signal.
//
// Contract rule (binding): we only *watch* these directories to trigger a
// refresh. We never *read* the files here — data still comes exclusively from
// CLI stdout. Watching paths reported by state --json is the one filesystem
// interaction the SPEC permits.
type Watcher struct {
	fsw    *fsnotify.Watcher
	events chan struct{}
	done   chan struct{}
}

// debounceWindow collapses bursts (a message arriving writes several files)
// into one refresh.
const debounceWindow = 250 * time.Millisecond

// NewWatcher watches each existing path in dirs and emits a debounced signal on
// C. Non-existent or unwatchable paths are skipped silently — a daemon that
// isn't running yet simply produces no events. Returns nil, nil if nothing
// could be watched, so callers can treat "no watcher" as a soft state.
func NewWatcher(dirs ...string) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	watched := 0
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if err := fsw.Add(d); err == nil {
			watched++
		}
	}
	if watched == 0 {
		fsw.Close()
		return nil, nil
	}

	w := &Watcher{
		fsw:    fsw,
		events: make(chan struct{}, 1),
		done:   make(chan struct{}),
	}
	go w.loop()
	return w, nil
}

func (w *Watcher) loop() {
	var timer *time.Timer
	var timerC <-chan time.Time
	for {
		select {
		case <-w.done:
			if timer != nil {
				timer.Stop()
			}
			return
		case _, ok := <-w.fsw.Events:
			if !ok {
				return
			}
			// (Re)arm the debounce timer on each raw event.
			if timer == nil {
				timer = time.NewTimer(debounceWindow)
				timerC = timer.C
			} else {
				timer.Reset(debounceWindow)
			}
		case <-w.fsw.Errors:
			// Ignore watch errors; the periodic/manual refresh still works.
		case <-timerC:
			timer, timerC = nil, nil
			w.emit()
		}
	}
}

// emit does a non-blocking send so a consumer that hasn't drained yet just sees
// one pending signal (the buffered channel coalesces).
func (w *Watcher) emit() {
	select {
	case w.events <- struct{}{}:
	default:
	}
}

// C is the coalesced change signal.
func (w *Watcher) C() <-chan struct{} {
	if w == nil {
		return nil
	}
	return w.events
}

// Close stops the watcher. Safe to call on a nil *Watcher.
func (w *Watcher) Close() error {
	if w == nil {
		return nil
	}
	close(w.done)
	return w.fsw.Close()
}
