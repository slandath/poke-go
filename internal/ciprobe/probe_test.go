package ciprobe

import "testing"

func TestProbeFailsOnPurpose(t *testing.T) {
	if got := Probe(); got != 2 {
		t.Fatalf("Probe() = %d, want 2 (deliberate failure for spec 06's CI check)", got)
	}
}
