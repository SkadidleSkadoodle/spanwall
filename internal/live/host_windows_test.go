package live

import "testing"

// The host enumerates monitors and windows every second. Each call used to
// allocate a new syscall callback, which crashed the process after 2000.
func TestEnumDoesNotLeakCallbacks(t *testing.T) {
	for i := 0; i < 3000; i++ {
		if _, err := enumMonitors(); err != nil {
			t.Fatal(err)
		}
		enumWindows(func(uintptr) {})
	}
}
