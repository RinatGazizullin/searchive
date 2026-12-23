package indexing

import (
	"sync"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
)

type Notifier struct {
	mu          sync.Mutex
	subscribers map[chan struct{}]struct{}
}

var _ application.JobNotifier = (*Notifier)(nil)

func NewNotifier() *Notifier {
	return &Notifier{
		subscribers: make(map[chan struct{}]struct{}),
	}
}

func (n *Notifier) Notify() {
	n.mu.Lock()
	defer n.mu.Unlock()
	for ch := range n.subscribers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (n *Notifier) Subscribe() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	n.mu.Lock()
	n.subscribers[ch] = struct{}{}
	n.mu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			n.mu.Lock()
			delete(n.subscribers, ch)
			n.mu.Unlock()
		})
	}
	return ch, unsubscribe
}
