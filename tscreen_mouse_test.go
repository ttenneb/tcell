package tcell

import (
	"bytes"
	"testing"
)

func TestBuildMouseEventHorizontalWheel(t *testing.T) {
	ts := &tScreen{}
	ts.cells.Resize(80, 24)

	if ev := ts.buildMouseEvent(10, 5, 0x42); ev.Buttons() != WheelLeft {
		t.Fatalf("button code 66: got %v, want WheelLeft", ev.Buttons())
	}
	if ev := ts.buildMouseEvent(10, 5, 0x43); ev.Buttons() != WheelRight {
		t.Fatalf("button code 67: got %v, want WheelRight", ev.Buttons())
	}
}

func TestParseSgrMouseHorizontalWheel(t *testing.T) {
	for _, tc := range []struct {
		seq  string
		want ButtonMask
	}{
		{"\x1b[<66;11;6M", WheelLeft},
		{"\x1b[<67;11;6M", WheelRight},
	} {
		ts := &tScreen{}
		ts.cells.Resize(80, 24)
		buf := bytes.NewBufferString(tc.seq)
		var evs []Event

		partial, complete := ts.parseSgrMouse(buf, &evs)
		if !partial || !complete || len(evs) != 1 {
			t.Fatalf("parseSgrMouse(%q): partial=%v complete=%v len=%d", tc.seq, partial, complete, len(evs))
		}
		ev, ok := evs[0].(*EventMouse)
		if !ok {
			t.Fatalf("parseSgrMouse(%q): got %T, want *EventMouse", tc.seq, evs[0])
		}
		if ev.Buttons() != tc.want {
			t.Fatalf("parseSgrMouse(%q): got %v, want %v", tc.seq, ev.Buttons(), tc.want)
		}
	}
}
