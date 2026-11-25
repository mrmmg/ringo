package gosip

import "testing"

func TestDecideIncoming(t *testing.T) {
	cases := []struct {
		name     string
		dnd      bool
		code     int
		cw       bool
		active   int
		wantAct  incomingAction
		wantCode int
	}{
		{"idle rings", false, 486, true, 0, actRing, 0},
		{"dnd busy", true, 486, true, 0, actReject, 486},
		{"dnd decline", true, 603, true, 0, actReject, 603},
		{"dnd bad code falls back to 486", true, 999, true, 0, actReject, 486},
		{"call waiting on, second call rings", false, 486, true, 1, actRing, 0},
		{"call waiting off, second call is busy", false, 486, false, 1, actReject, 486},
		{"call waiting off but idle rings", false, 486, false, 0, actRing, 0},
		{"dnd wins over everything", true, 603, false, 3, actReject, 603},
	}
	for _, c := range cases {
		act, code := decideIncoming(c.dnd, c.code, c.cw, c.active)
		if act != c.wantAct || code != c.wantCode {
			t.Errorf("%s: got (%v,%d) want (%v,%d)", c.name, act, code, c.wantAct, c.wantCode)
		}
	}
}
