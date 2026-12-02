package server

import (
	"sync"

	"github.com/Autumn-27/artex/agent"
)

// DeltaBroadcaster carries only ephemeral presentation snapshots. Durable
// activities and their replay cursor remain unchanged.
type DeltaBroadcaster struct {
	mu   sync.Mutex
	subs map[string]map[chan agent.CaptureDelta]struct{}
}

func NewDeltaBroadcaster() *DeltaBroadcaster {
	return &DeltaBroadcaster{subs: map[string]map[chan agent.CaptureDelta]struct{}{}}
}

func (b *DeltaBroadcaster) Subscribe(task string) (<-chan agent.CaptureDelta, func()) {
	ch := make(chan agent.CaptureDelta, 32)
	b.mu.Lock()
	if b.subs[task] == nil {
		b.subs[task] = map[chan agent.CaptureDelta]struct{}{}
	}
	b.subs[task][ch] = struct{}{}
	b.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			b.mu.Lock()
			delete(b.subs[task], ch)
			if len(b.subs[task]) == 0 {
				delete(b.subs, task)
			}
			close(ch)
			b.mu.Unlock()
		})
	}
}

func (b *DeltaBroadcaster) Publish(delta agent.CaptureDelta) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs[delta.TaskID] {
		// A slow client receives the latest complete snapshot next time; it need
		// not consume every fragment to reconstruct the current block.
		select {
		case ch <- delta:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- delta:
			default:
			}
		}
	}
}
