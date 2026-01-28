package bus

import (
	"sync"
)

var (
	globalBus  *LocalBus
	globalOnce sync.Once
)

// Global returns the global event bus instance
func Global() *LocalBus {
	globalOnce.Do(func() {
		globalBus = NewLocalBus()
	})
	return globalBus
}

// Emit is a convenience function to publish to the global bus
func Emit(eventType EventType, source string, data map[string]interface{}) {
	Global().Publish(NewEvent(eventType, source, data))
}

// EmitSync is a convenience function to publish synchronously to the global bus
func EmitSync(eventType EventType, source string, data map[string]interface{}) {
	Global().PublishSync(NewEvent(eventType, source, data))
}

// On is a convenience function to subscribe to the global bus
func On(eventType EventType, handler Handler) string {
	return Global().Subscribe(eventType, handler)
}

// OnAll is a convenience function to subscribe to all events on the global bus
func OnAll(handler Handler) string {
	return Global().SubscribeAll(handler)
}

// Off is a convenience function to unsubscribe from the global bus
func Off(subID string) {
	Global().Unsubscribe(subID)
}
