package jobs

import (
	"sync"

	"github.com/google/uuid"
)

type subscriber struct {
	id  uuid.UUID
	ch  chan Event
	job uuid.UUID
}

type Broker struct {
	mu          sync.RWMutex
	subscribers map[uuid.UUID]map[uuid.UUID]*subscriber
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[uuid.UUID]map[uuid.UUID]*subscriber),
	}
}

func (b *Broker) Subscribe(jobID uuid.UUID, buffer int) (uuid.UUID, <-chan Event) {
	b.mu.Lock()
	defer b.mu.Unlock()

	id := uuid.New()
	ch := make(chan Event, buffer)
	if _, ok := b.subscribers[jobID]; !ok {
		b.subscribers[jobID] = make(map[uuid.UUID]*subscriber)
	}
	b.subscribers[jobID][id] = &subscriber{id: id, ch: ch, job: jobID}
	return id, ch
}

func (b *Broker) Unsubscribe(jobID, subID uuid.UUID) {
	b.mu.Lock()
	defer b.mu.Unlock()

	jobSubs, ok := b.subscribers[jobID]
	if !ok {
		return
	}
	sub, ok := jobSubs[subID]
	if !ok {
		return
	}
	delete(jobSubs, subID)
	close(sub.ch)
	if len(jobSubs) == 0 {
		delete(b.subscribers, jobID)
	}
}

func (b *Broker) Publish(jobID uuid.UUID, event Event) {
	b.mu.RLock()
	jobSubs := b.subscribers[jobID]
	b.mu.RUnlock()
	if len(jobSubs) == 0 {
		return
	}
	for _, sub := range jobSubs {
		select {
		case sub.ch <- event:
		default:
		}
	}
}
