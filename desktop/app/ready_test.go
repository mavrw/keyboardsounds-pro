package app

import (
	"testing"
	"time"
)

// TestReadinessGate verifies the fix for issue #3 (infinite "Loading..." on
// first boots): binding methods must block until Init completes instead of
// racing it and panicking on a nil kbsApp. A panic inside a bound method
// makes Wails deliver an empty callback payload that the frontend cannot
// parse, leaving the call's promise permanently pending.
func TestReadinessGate(t *testing.T) {
	// A binding call made before Init completes must block.
	done := make(chan struct{})
	go func() {
		WaitReady()
		close(done)
	}()

	select {
	case <-done:
		t.Fatal("WaitReady returned before Init completed")
	case <-time.After(100 * time.Millisecond):
		// Still blocked, as expected.
	}

	// Simulate Init completing.
	close(initDone)

	select {
	case <-done:
		// Unblocked once initialization finished.
	case <-time.After(time.Second):
		t.Fatal("WaitReady did not return after initDone was closed")
	}

	// Even after the gate opens, methods guarded against a nil kbsApp must
	// return an error rather than panic, so the frontend promise rejects and
	// the UI's catch/finally still clears its loading state.
	sp := NewStatusPanel()
	if err := sp.Enable(); err != errBackendNotInitialized {
		t.Fatalf("Enable with nil kbsApp: got %v, want errBackendNotInitialized", err)
	}
	if err := sp.Disable(); err != errBackendNotInitialized {
		t.Fatalf("Disable with nil kbsApp: got %v, want errBackendNotInitialized", err)
	}
}
