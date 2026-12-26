package console

import "testing"

func TestAddOutputPipe(t *testing.T) {
	sut := false
	AddOutputPipe(func(f LogLevel, a interface{}) {
		sut = true
	})

	PrintString(LevelInfo, "foo")

	if sut != true {
		t.Error("added output pipe was not executed")
	}
}

func TestDisableBufferedLogsStopsStoringEntries(t *testing.T) {
	PrintString(LevelInfo, "buffered")
	DisableBufferedLogs()
	for i := 0; i < 10; i++ {
		PrintString(LevelInfo, "not buffered")
	}

	singleton.mut.Lock()
	stored := len(singleton.entries)
	singleton.mut.Unlock()
	if stored != 0 {
		t.Errorf("%d log entries are kept after buffering was disabled, want 0", stored)
	}
}
