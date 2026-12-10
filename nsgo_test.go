package nsgo

import "testing"

func TestPerformanceMonitorOption(t *testing.T) {
	var o options
	PerformanceMonitor()(&o)
	if !o.platform.Monitor {
		t.Fatal("PerformanceMonitor() did not set platform.Monitor = true")
	}
}
