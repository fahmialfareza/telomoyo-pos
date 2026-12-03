package security

import (
	"errors"
	"testing"
	"time"

	"github.com/fahmialfareza/sewa-motor-app/apps/backend/internal/port"
)

func TestHashReturnsBusyWhenNoSlotFreesInTime(t *testing.T) {
	originalSlots, originalWait := argon2Slots, argon2SlotWait
	t.Cleanup(func() { argon2Slots, argon2SlotWait = originalSlots, originalWait })

	argon2Slots = make(chan struct{}, 1)
	argon2Slots <- struct{}{} // every slot is taken
	argon2SlotWait = 20 * time.Millisecond

	start := time.Now()
	if _, err := DefaultArgon2id().Hash("long-enough-password"); !errors.Is(err, port.ErrPasswordHasherBusy) {
		t.Fatalf("Hash error = %v, want ErrPasswordHasherBusy", err)
	}
	if _, err := DefaultArgon2id().Verify("x", "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaGhhc2g"); !errors.Is(err, port.ErrPasswordHasherBusy) {
		t.Fatalf("Verify error = %v, want ErrPasswordHasherBusy", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("waited %s, want a bounded wait", elapsed)
	}
}
