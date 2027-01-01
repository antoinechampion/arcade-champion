package input

import (
	"encoding/binary"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

const (
	evKey     = 1
	btnSelect = 314 // gamepad "Select" button (BTN_SELECT)
	btnStart  = 315 // gamepad "Start" button (BTN_START)
	eventSize = 24  // struct input_event on 64-bit Linux
)

// WatchStartSelectHold calls onHold whenever a gamepad holds Start + Select for `hold`.
// It reads /dev/input directly because the front-end gets no gamepad events while a game has focus.
func WatchStartSelectHold(hold time.Duration, onHold func()) {
	paths, _ := filepath.Glob("/dev/input/event*")
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			log.Printf("[input] skipping %s: %v", path, err)
			continue
		}
		go watch(f, hold, onHold)
	}
}

func watch(r io.Reader, hold time.Duration, onHold func()) {
	var (
		startDown  bool
		selectDown bool
		timer      *time.Timer
	)
	buf := make([]byte, eventSize)
	for {
		if _, err := io.ReadFull(r, buf); err != nil {
			if timer != nil {
				timer.Stop()
			}
			return
		}
		typ := binary.LittleEndian.Uint16(buf[16:])
		code := binary.LittleEndian.Uint16(buf[18:])
		value := int32(binary.LittleEndian.Uint32(buf[20:]))
		if typ != evKey || value == 2 {
			continue
		}
		switch code {
		case btnStart:
			startDown = value == 1
		case btnSelect:
			selectDown = value == 1
		default:
			continue
		}
		if startDown && selectDown {
			if timer == nil {
				timer = time.AfterFunc(hold, onHold)
			}
		} else if timer != nil {
			timer.Stop()
			timer = nil
		}
	}
}
