package models

import "testing"

func TestParsePort(t *testing.T) {
	for _, s := range []string{"N1-LL", "N1·LL", "n1 ll", "N1LL"} {
		p, err := ParsePort(s)
		if err != nil || p != (Port{SideNorth, 1, SlotLowerLeft}) {
			t.Errorf("ParsePort(%q) = %v, %v", s, p, err)
		}
	}
	p, _ := ParsePort("W36-HR")
	if p.String() != "W36·HR" || p.Key() != "W36-HR" || p.Long() != "West · position 36 · higher right" {
		t.Errorf("formats: %s %s %s", p, p.Key(), p.Long())
	}
	for _, s := range []string{"", "X1-LL", "N0-LL", "N1-XX", "N-LL"} {
		if _, err := ParsePort(s); err == nil {
			t.Errorf("ParsePort(%q) should fail", s)
		}
	}
}

func TestFactoryPorts(t *testing.T) {
	f := Factory{PositionsNorth: 2, PositionsEast: 1}
	if f.PortCount() != 12 || len(f.AllPorts()) != 12 {
		t.Errorf("port count = %d", f.PortCount())
	}
	if !f.HasPort(Port{SideEast, 1, SlotHigherLeft}) || f.HasPort(Port{SideEast, 2, SlotHigherLeft}) || f.HasPort(Port{SideSouth, 1, SlotLowerLeft}) {
		t.Error("HasPort")
	}
}

func TestNumbering(t *testing.T) {
	f := Factory{}
	if f.Numbering(SideSouth) != Clockwise {
		t.Error("default numbering should be clockwise")
	}
	cases := []struct {
		side     Side
		n        Numbering
		start    Side
		reversed bool
	}{
		{SideNorth, Clockwise, SideWest, false},
		{SideNorth, CounterClockwise, SideEast, true},
		{SideEast, Clockwise, SideNorth, false},
		{SideEast, CounterClockwise, SideSouth, true},
		{SideSouth, Clockwise, SideEast, true},
		{SideSouth, CounterClockwise, SideWest, false},
		{SideWest, Clockwise, SideSouth, true},
		{SideWest, CounterClockwise, SideNorth, false},
	}
	for _, c := range cases {
		if got := StartCorner(c.side, c.n); got != c.start {
			t.Errorf("%s %s: start %s, want %s", c.side, c.n, got, c.start)
		}
		if got := ScreenReversed(c.side, c.n); got != c.reversed {
			t.Errorf("%s %s: reversed %v, want %v", c.side, c.n, got, c.reversed)
		}
	}
	f.SetNumbering(SideWest, CounterClockwise)
	if f.Numbering(SideWest) != CounterClockwise || f.NumberingWest != CounterClockwise {
		t.Error("SetNumbering")
	}
}

func TestOutsideView(t *testing.T) {
	cases := []struct {
		side        Side
		left, right Side
		cwReversed  bool
	}{
		{SideNorth, SideEast, SideWest, true},  // cw: 1 at west, on the right
		{SideEast, SideSouth, SideNorth, true}, // cw: 1 at north, on the right
		{SideSouth, SideWest, SideEast, true},  // cw: 1 at east, on the right
		{SideWest, SideNorth, SideSouth, true}, // cw: 1 at south, on the right
	}
	for _, c := range cases {
		if OutsideLeft(c.side) != c.left || OutsideRight(c.side) != c.right {
			t.Errorf("%s: left %s right %s", c.side, OutsideLeft(c.side), OutsideRight(c.side))
		}
		if OutsideReversed(c.side, Clockwise) != c.cwReversed || OutsideReversed(c.side, CounterClockwise) == c.cwReversed {
			t.Errorf("%s: OutsideReversed", c.side)
		}
	}
}

func TestWallSlot(t *testing.T) {
	want := map[Slot]Slot{SlotHigherLeft: SlotHigherRight, SlotHigherRight: SlotHigherLeft, SlotLowerLeft: SlotLowerRight, SlotLowerRight: SlotLowerLeft}
	for in, out := range want {
		if WallSlot(in) != out || WallSlot(WallSlot(in)) != in {
			t.Errorf("WallSlot(%s) = %s, want %s", in, WallSlot(in), out)
		}
	}
	// seen from outside, the top-left opening is HR: the mirror of HL HR / LL LR
	for i, s := range OutsideSlots {
		if WallSlot(s) != Slots[i] {
			t.Errorf("outside slot %d is %s", i, s)
		}
	}
}
