package ciprobe

import "fmt"

// Probe exists only to prove CI fails on a vet error (spec 06 check).
func Probe() string { return fmt.Sprintf("%d", "not a number") }
