package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/jedib0t/go-pretty/v6/progress"
)

// Keep the first complete frame emitted by the real renderer, without editing it.
type firstFrameWriter struct {
	frame string
	ready chan struct{}
	once  sync.Once
}

func (w *firstFrameWriter) Write(data []byte) (int, error) {
	w.once.Do(func() {
		w.frame = string(data)
		close(w.ready)
	})
	return len(data), nil
}

func main() {
	fmt.Println("go-pretty PR #522: one tracker at 150 / 100")
	fmt.Println("AutoStopDisabled=true; overall bar has 54 inner cells available")
	fmt.Println()
	w := &firstFrameWriter{ready: make(chan struct{})}
	p := progress.NewWriter()
	p.SetOutputWriter(w)
	p.SetAutoStop(false)
	p.SetTrackerLength(32)
	p.SetMessageLength(12)
	p.SetTrackerPosition(progress.PositionRight)
	p.SetUpdateFrequency(time.Millisecond)
	p.SetStyle(progress.StyleDefault)
	p.Style().Visibility.Time = false
	p.Style().Visibility.ETA = false
	p.Style().Visibility.ETAOverall = false
	p.Style().Visibility.Value = false
	p.Style().Visibility.TrackerOverall = true
	tracker := &progress.Tracker{Message: "Overshoot", Total: 100, AutoStopDisabled: true}
	p.AppendTracker(tracker)
	tracker.SetValue(150)
	go func() {
		<-w.ready
		p.Stop()
	}()
	p.Render()
	fmt.Print(w.frame)
}
