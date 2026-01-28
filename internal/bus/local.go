package bus

import (
	"sync"
)

// Handler is a function that handles events
type Handler func(Event)

// Subscription represents a subscription to events
type Subscription struct {
	ID        string
	EventType EventType
	Handler   Handler
}

// LocalBus is a local in-memory event bus
type LocalBus struct {
	mu            sync.RWMutex
	subscriptions map[EventType][]Subscription
	subCounter    int
}

// NewLocalBus creates a new local event bus
func NewLocalBus() *LocalBus {
	return &LocalBus{
		subscriptions: make(map[EventType][]Subscription),
	}
}

// Subscribe subscribes to an event type
func (b *LocalBus) Subscribe(eventType EventType, handler Handler) string {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.subCounter++
	subID := string(rune(b.subCounter))

	sub := Subscription{
		ID:        subID,
		EventType: eventType,
		Handler:   handler,
	}

	b.subscriptions[eventType] = append(b.subscriptions[eventType], sub)
	return subID
}

// SubscribeAll subscribes to all event types
func (b *LocalBus) SubscribeAll(handler Handler) string {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.subCounter++
	subID := string(rune(b.subCounter))

	sub := Subscription{
		ID:        subID,
		EventType: "*",
		Handler:   handler,
	}

	b.subscriptions["*"] = append(b.subscriptions["*"], sub)
	return subID
}

// Unsubscribe removes a subscription
func (b *LocalBus) Unsubscribe(subID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for eventType, subs := range b.subscriptions {
		for i, sub := range subs {
			if sub.ID == subID {
				b.subscriptions[eventType] = append(subs[:i], subs[i+1:]...)
				return
			}
		}
	}
}

// Publish publishes an event to all subscribers
func (b *LocalBus) Publish(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	// Notify specific event type subscribers
	if subs, ok := b.subscriptions[event.Type]; ok {
		for _, sub := range subs {
			go sub.Handler(event)
		}
	}

	// Notify wildcard subscribers
	if subs, ok := b.subscriptions["*"]; ok {
		for _, sub := range subs {
			go sub.Handler(event)
		}
	}
}

// PublishSync publishes an event synchronously (blocking)
func (b *LocalBus) PublishSync(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	// Notify specific event type subscribers
	if subs, ok := b.subscriptions[event.Type]; ok {
		for _, sub := range subs {
			sub.Handler(event)
		}
	}

	// Notify wildcard subscribers
	if subs, ok := b.subscriptions["*"]; ok {
		for _, sub := range subs {
			sub.Handler(event)
		}
	}
}
