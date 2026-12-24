package ciprobe

import "testing"

func TestProbeFailsOnPurpose(t *testing.T) {
	if got := Probe(); got != 1 {
		t.Fatalf("Probe() = %d, want 1", got)
	}
}
