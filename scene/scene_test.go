package scene

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/galaco/kero/framework/event"
	scene2 "github.com/galaco/kero/framework/scene"
	"github.com/galaco/kero/messages"
)

// levelEvents records the level lifecycle events a scene dispatches
type levelEvents struct {
	mu          sync.Mutex
	disconnects int
	states      []int
}

func (r *levelEvents) disconnectCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.disconnects
}

func (r *levelEvents) lastState() (int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.states) == 0 {
		return 0, false
	}
	return r.states[len(r.states)-1], true
}

// newTestScene creates a scene listening for level changes and disconnects, as Initialize registers them, without
// the input listeners that need a window
func newTestScene(t *testing.T) (*Scene, *levelEvents) {
	t.Helper()
	bus := event.NewDispatcher()
	s := NewScene(bus, nil, scene2.NewManager(), nil, nil, nil, nil, nil)
	event.RegisterTypedEvent(bus, s.onChangeLevelTyped)
	event.RegisterTypedEvent(bus, s.onDisconnectTyped)

	recorded := &levelEvents{}
	event.RegisterTypedEvent(bus, func(messages.EngineDisconnectEvent) {
		recorded.mu.Lock()
		recorded.disconnects++
		recorded.mu.Unlock()
	})
	event.RegisterTypedEvent(bus, func(e messages.LoadingLevelProgressEvent) {
		recorded.mu.Lock()
		recorded.states = append(recorded.states, e.State)
		recorded.mu.Unlock()
	})
	return s, recorded
}

// loadLevel makes the scene look as if a level has loaded
func loadLevel(s *Scene) *scene2.StaticScene {
	level := &scene2.StaticScene{}
	s.dataScene = level
	s.sceneManager.SetCurrentScene(level)
	return level
}

// finishLoading updates the scene until its load completes, as frames do
func finishLoading(t *testing.T, s *Scene) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for s.isLoading {
		if time.Now().After(deadline) {
			t.Fatal("the load did not finish")
		}
		s.Update(0)
		time.Sleep(time.Millisecond)
	}
	// Loading progress may be queued for the end of the frame
	s.eventBus.ProcessPhase(event.PhasePostUpdate)
}

func missingMap(t *testing.T) string {
	return filepath.Join(t.TempDir(), "missing.bsp")
}

// A level change unloads the previous level everywhere, so a load that fails leaves no level rather than the old
// map drawn by the renderer with no physics or player
func TestFailedLevelChangeLeavesNoLevel(t *testing.T) {
	s, recorded := newTestScene(t)
	loadLevel(s)

	event.DispatchTyped(s.eventBus, messages.ChangeLevelEvent{MapName: missingMap(t)})

	if n := recorded.disconnectCount(); n != 1 {
		t.Errorf("got %d disconnects when the load started, want 1 to unload the previous level", n)
	}
	if s.sceneManager.HasScene() || s.IsLevelLoaded() {
		t.Error("the previous level is still loaded once the next started loading")
	}

	finishLoading(t, s)

	if state, ok := recorded.lastState(); !ok || state != messages.LoadingProgressStateError {
		t.Errorf("got last loading state %v (%v), want an error", state, ok)
	}
	if s.sceneManager.HasScene() || s.IsLevelLoaded() {
		t.Error("a level is loaded after the load failed")
	}
	if n := recorded.disconnectCount(); n != 1 {
		t.Errorf("got %d disconnects, want 1", n)
	}
}

func TestFirstLevelLoadDoesNotDisconnect(t *testing.T) {
	s, recorded := newTestScene(t)

	event.DispatchTyped(s.eventBus, messages.ChangeLevelEvent{MapName: missingMap(t)})
	finishLoading(t, s)

	if n := recorded.disconnectCount(); n != 0 {
		t.Errorf("got %d disconnects with no level loaded, want none", n)
	}
	if state, ok := recorded.lastState(); !ok || state != messages.LoadingProgressStateError {
		t.Errorf("got last loading state %v (%v), want an error", state, ok)
	}
}

// A level change requested during a load is refused, and must not disturb the load in progress
func TestLevelChangeDuringLoadIsRefused(t *testing.T) {
	s, recorded := newTestScene(t)
	loadLevel(s)
	event.DispatchTyped(s.eventBus, messages.ChangeLevelEvent{MapName: missingMap(t)})

	event.DispatchTyped(s.eventBus, messages.ChangeLevelEvent{MapName: missingMap(t)})
	finishLoading(t, s)

	if n := recorded.disconnectCount(); n != 1 {
		t.Errorf("got %d disconnects, want only the first level change's", n)
	}
}

func TestDisconnectUnloadsLevel(t *testing.T) {
	s, _ := newTestScene(t)
	loadLevel(s)

	event.DispatchTyped(s.eventBus, messages.EngineDisconnectEvent{})

	if s.sceneManager.HasScene() || s.IsLevelLoaded() {
		t.Error("a level is loaded after disconnecting")
	}
}
