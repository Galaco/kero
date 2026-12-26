package menu

import (
	"fmt"
	"sync"
	"testing"

	"github.com/galaco/kero/framework/console"
)

// Messages are logged from other goroutines, such as the one loading a map, while the console is drawn. Run with
// -race.
func TestConsoleAddMessageConcurrently(t *testing.T) {
	view := &Console{activeTab: console.LevelWarning}

	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < maxConsoleMessages; i++ {
				view.AddMessage(console.LogLevel(i%5+1), fmt.Sprintf("goroutine %d message %d", g, i))
			}
		}(g)
	}
	for i := 0; i < 100; i++ {
		for _, message := range view.getVisibleMessages() {
			if message.Level != console.LevelWarning {
				t.Fatalf("the warning tab shows a message of level %d", message.Level)
			}
		}
	}
	wg.Wait()

	if all := len(view.messages); all > maxConsoleMessages || all < maxConsoleMessages*9/10 {
		t.Errorf("kept %d messages, want the latest %d at most", all, maxConsoleMessages)
	}
	warnings := 0
	for _, message := range view.messages {
		if message.Level == console.LevelWarning {
			warnings++
		}
	}
	if shown := len(view.getVisibleMessages()); shown != warnings {
		t.Errorf("the warning tab shows %d messages, want the %d warnings kept", shown, warnings)
	}
}
