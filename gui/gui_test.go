package gui

import (
	"testing"

	"github.com/galaco/kero/gui/layer"
	"github.com/galaco/kero/gui/views"
	"github.com/galaco/kero/messages"
)

func newTestGui() *Gui {
	s := &Gui{layers: map[layer.Layer]*layer.Config{}, loadingView: views.NewLoading(nil)}
	for _, l := range []layer.Layer{layer.LayerHUD, layer.LayerMenu, layer.LayerModal} {
		s.layers[l] = layer.NewConfig(l)
	}
	return s
}

// A failed or cancelled load leaves no level, so the menu is shown however the load was started
func TestFailedLoadShowsMenu(t *testing.T) {
	s := newTestGui()

	s.onLoadingLevelProgressTyped(messages.LoadingLevelProgressEvent{State: messages.LoadingProgressStateStarted})
	if !s.layers[layer.LayerModal].Visible {
		t.Fatal("the loading screen is hidden while loading")
	}
	s.onLoadingLevelProgressTyped(messages.LoadingLevelProgressEvent{State: messages.LoadingProgressStateError})

	if s.layers[layer.LayerModal].Visible {
		t.Error("the loading screen is shown after the load failed")
	}
	if !s.layers[layer.LayerMenu].Visible {
		t.Error("the menu is hidden after the load failed")
	}
}

func TestFinishedLoadLeavesMenuAsItWas(t *testing.T) {
	s := newTestGui()

	s.onLoadingLevelProgressTyped(messages.LoadingLevelProgressEvent{State: messages.LoadingProgressStateStarted})
	s.onLoadingLevelProgressTyped(messages.LoadingLevelProgressEvent{State: messages.LoadingProgressStateFinished})

	if s.layers[layer.LayerModal].Visible || s.layers[layer.LayerMenu].Visible {
		t.Error("got the loading screen or menu shown after loading finished, want both as they were")
	}
}
