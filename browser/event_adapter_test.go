package browser_test

import (
	"testing"

	"github.com/galaco/kero/browser"
	"github.com/galaco/kero/framework/event"
	"github.com/galaco/kero/messages"
)

// Queries complete on another goroutine, so their events wait to be dispatched on the main thread
func TestEventBusAdapterQueuesEventsForMainThread(t *testing.T) {
	bus := event.NewDispatcher()
	var received []string
	event.RegisterTypedEvent(bus, func(e messages.BrowserQueryCompletedEvent) {
		received = append(received, e.Address)
	})
	adapter := browser.NewEventBusAdapter(bus)

	done := make(chan struct{})
	go func() {
		adapter.DispatchTyped(messages.BrowserQueryCompletedEvent{Address: "127.0.0.1:27015"})
		close(done)
	}()
	<-done

	if len(received) != 0 {
		t.Fatal("the event was dispatched on the query's goroutine")
	}
	bus.ProcessPhase(event.PhasePreUpdate)
	if len(received) != 1 || received[0] != "127.0.0.1:27015" {
		t.Errorf("got %v, want the completed query's address", received)
	}
}
