package single

import (
	"fmt"
	"testing"
	"time"
)

// TestAcquireIsExclusive is the whole point: the first call wins, the second
// one — a second launch — is told to leave.
func TestAcquireIsExclusive(t *testing.T) {
	id := fmt.Sprintf("mygoclip-test-%d", time.Now().UnixNano())
	if !Acquire(id) {
		t.Fatal("first Acquire said another copy is running")
	}
	if Acquire(id) {
		t.Fatal("second Acquire said it is the only copy")
	}
}
