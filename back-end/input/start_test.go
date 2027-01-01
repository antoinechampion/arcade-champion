package input

import (
	"encoding/binary"
	"io"
	"testing"
	"time"
)

func event(typ, code uint16, value int32) []byte {
	b := make([]byte, eventSize)
	binary.LittleEndian.PutUint16(b[16:], typ)
	binary.LittleEndian.PutUint16(b[18:], code)
	binary.LittleEndian.PutUint32(b[20:], uint32(value))
	return b
}

// run feeds events to watch, then waits past the hold duration and reports whether onHold fired.
func run(t *testing.T, events ...[]byte) bool {
	t.Helper()
	pr, pw := io.Pipe()
	fired := make(chan struct{}, 1)
	go watch(pr, 50*time.Millisecond, func() { fired <- struct{}{} })
	for _, e := range events {
		pw.Write(e)
	}
	time.Sleep(150 * time.Millisecond)
	pw.Close()
	select {
	case <-fired:
		return true
	default:
		return false
	}
}

func TestStartAndSelectHeldTriggers(t *testing.T) {
	if !run(t, event(evKey, btnStart, 1), event(evKey, btnSelect, 1)) {
		t.Fatal("expected onHold after holding Start + Select")
	}
}

func TestSingleButtonDoesNotTrigger(t *testing.T) {
	if run(t, event(evKey, btnStart, 1)) {
		t.Fatal("Start alone must not trigger")
	}
	if run(t, event(evKey, btnSelect, 1)) {
		t.Fatal("Select alone must not trigger")
	}
}

func TestReleaseBeforeHoldDoesNotTrigger(t *testing.T) {
	if run(t,
		event(evKey, btnStart, 1),
		event(evKey, btnSelect, 1),
		event(evKey, btnSelect, 0),
	) {
		t.Fatal("releasing either button before hold duration must not trigger")
	}
}

func TestOtherButtonsIgnored(t *testing.T) {
	if run(t, event(evKey, 316, 1), event(evKey, 304, 1)) {
		t.Fatal("other buttons (including former Home button) must not trigger")
	}
}
