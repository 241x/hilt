package server

import (
	"sync"
)

type Backend struct {
	events *eventBus
}

type eventBus struct {
	mu      sync.Mutex
	nextID  int
	subs    map[int]chan []byte
}

func newEventBus() *eventBus {
	return &eventBus{
		subs: make(map[int]chan []byte),
	}
}

func (b *eventBus) subscribe() (<-chan []byte, int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	id := b.nextID
	b.nextID++

	ch := make(chan []byte, 64)
	b.subs[id] = ch
	return ch, id
}

func (b *eventBus) unsubscribe(id int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if ch, ok := b.subs[id]; ok {
		close(ch)
		delete(b.subs, id)
	}
}

func (b *eventBus) publish(data []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, ch := range b.subs {
		select {
		case ch <- data:
		default:
		}
	}
}

func (b *Backend) Publish(data []byte) {
	b.events.publish(data)
}
