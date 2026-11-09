//go:build windows

package single

import (
	"fmt"
	"testing"
	"time"
)

// TestActivateReachesFirstCopy: the second launch says "show yourself", and the
// first copy's callback runs.
func TestActivateReachesFirstCopy(t *testing.T) {
	id := fmt.Sprintf("mygoclip-activate-%d", time.Now().UnixNano())
	if !Acquire(id) {
		t.Fatal("first Acquire refused")
	}

	shown := make(chan struct{}, 1)
	OnActivate(func() { shown <- struct{}{} })

	if Acquire(id) {
		t.Fatal("second Acquire said it is the only copy")
	}
	select {
	case <-shown:
	case <-time.After(3 * time.Second):
		t.Fatal("the second launch did not ask the first copy to show itself")
	}
}
