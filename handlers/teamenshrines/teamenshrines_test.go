package teamenshrines

import "testing"

func TestCanEnshrine(t *testing.T) {
	if canEnshrine(0) == nil {
		t.Error("empty team was allowed")
	}
	if err := canEnshrine(1); err != nil {
		t.Errorf("one member: %v", err)
	}
}
