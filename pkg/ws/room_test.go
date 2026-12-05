package ws

import "testing"

func TestRoomJoinLeaveAndDuplicateMembership(t *testing.T) {
	room := InitRoom("support")
	first := &Connection{connId: 1}
	second := &Connection{connId: 2}
	if err := room.Join(first); err != nil {
		t.Fatal(err)
	}
	if err := room.Join(first); err != ErrJoinRoomTwice {
		t.Fatalf("duplicate join error=%v", err)
	}
	if err := room.Join(second); err != nil {
		t.Fatal(err)
	}
	if got := room.Count(); got != 2 {
		t.Fatalf("room count=%d, want 2", got)
	}
	if err := room.Leave(first); err != nil {
		t.Fatal(err)
	}
	if err := room.Leave(first); err != ErrNotInRoom {
		t.Fatalf("duplicate leave error=%v", err)
	}
	if got := room.Count(); got != 1 {
		t.Fatalf("room count after leave=%d, want 1", got)
	}
}
