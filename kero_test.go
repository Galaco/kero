package kero

import (
	"runtime"
	"testing"

	"github.com/galaco/kero/framework/metrics"
)

func TestCollectMemoryStatsOnlyWhileMetricsAreEnabled(t *testing.T) {
	reads := 0
	readMemStats = func(stats *runtime.MemStats) {
		reads++
		stats.Alloc = 3 << 20
		stats.Sys = 8 << 20
	}
	t.Cleanup(func() { readMemStats = runtime.ReadMemStats })
	collector := metrics.NewCollector(10)

	collector.SetEnabled(false)
	collectMemoryStats(collector)
	if reads != 0 {
		t.Errorf("read memory statistics %d times with metrics disabled, want none: it stops the world", reads)
	}

	collector.SetEnabled(true)
	collectMemoryStats(collector)
	if reads != 1 {
		t.Errorf("read memory statistics %d times with metrics enabled, want 1", reads)
	}
	if heap := collector.GetMetrics("memory_heap"); heap == nil || heap.CurrentValue != 3 {
		t.Errorf("got heap metrics %+v, want 3 MB", heap)
	}
	if sys := collector.GetMetrics("memory_sys"); sys == nil || sys.CurrentValue != 8 {
		t.Errorf("got system metrics %+v, want 8 MB", sys)
	}
}
