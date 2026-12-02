package agent

import (
	"context"
	"fmt"
	"sync"
)

// CaptureDelta is transient presentation output, not a durable activity. The
// persisted activity stream remains the recovery and replay authority.
type CaptureDelta struct {
	TaskID  string `json:"task_id"`
	MainSeg int    `json:"main_seg"`
	Attempt int    `json:"attempt"`
	Kind    string `json:"kind"`
	Text    string `json:"text"`
}

type captureDeltaKey struct{}
type captureDeltaFunc func(CaptureDelta)

type captureDeltaBuffer struct {
	mu      sync.Mutex
	kind    string
	text    string
	attempt int
}

func (b *captureDeltaBuffer) snapshot() (string, string, int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.kind, b.text, b.attempt
}

// WithCaptureDelta returns a callback whose text is the complete buffered block,
// never an unprefixed fragment. A subscriber may replace its preview atomically.
func WithCaptureDelta(ctx context.Context, publish captureDeltaFunc) (context.Context, func()) {
	if publish == nil {
		return ctx, func() {}
	}
	buffer := &captureDeltaBuffer{}
	return context.WithValue(ctx, captureDeltaKey{}, publish), func() {
		kind, text, attempt := buffer.snapshot()
		if kind != "" || text != "" {
			publish(CaptureDelta{Kind: kind, Text: text, Attempt: attempt})
		}
	}
}

func emitCaptureDelta(ctx context.Context, buffer *captureDeltaBuffer, kind, text string) {
	publish, _ := ctx.Value(captureDeltaKey{}).(captureDeltaFunc)
	if publish == nil {
		return
	}
	buffer.mu.Lock()
	if buffer.kind != kind {
		buffer.kind = kind
		buffer.text = ""
		buffer.attempt++
	}
	buffer.text += text
	snapshot := CaptureDelta{Kind: buffer.kind, Text: buffer.text, Attempt: buffer.attempt}
	buffer.mu.Unlock()
	publish(snapshot)
}

func captureDeltaFrom(ctx context.Context) (CaptureDelta, bool) {
	info := RunInfoFrom(ctx)
	return CaptureDelta{TaskID: fmt.Sprintf("%d", info.TaskID)}, info.TaskID > 0
}
