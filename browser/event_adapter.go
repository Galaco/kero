package browser

import (
	"github.com/galaco/kero/framework/event"
)

// EventBusAdapter adapts Kero's event.Dispatcher to browser.EventDispatcher interface
// This allows the browser to dispatch events without depending on the concrete event system
type EventBusAdapter struct {
	dispatcher *event.Dispatcher
}

// NewEventBusAdapter creates a new adapter for Kero's event system
func NewEventBusAdapter(dispatcher *event.Dispatcher) *EventBusAdapter {
	return &EventBusAdapter{
		dispatcher: dispatcher,
	}
}

// DispatchTyped queues an event, for Kero's event system to dispatch on the main thread before the next update.
// Queries finish on their own goroutine, and listeners such as the GUI may only be used on the main thread.
func (a *EventBusAdapter) DispatchTyped(evt interface{}) {
	// The queue records the event's runtime type, so listeners for the concrete event type receive it
	event.DispatchDeferred(a.dispatcher.DeferredDispatcher, event.PhasePreUpdate, evt)
}
