package server

import "testing"

func TestDeadForwardsHoldNoSlot(t *testing.T) {
	st := &forwards{m: map[string]*forward{}}
	for i := range maxForwards {
		f := &forward{Forward: Forward{ID: string(rune('a' + i)), Local: 9000 + i}, done: make(chan struct{})}
		close(f.done) // kubectl died
		st.m[f.ID] = f
	}
	live := &forward{Forward: Forward{ID: "live", Local: 8080}, done: make(chan struct{})}
	st.m[live.ID] = live
	n, clash := st.live(9001)
	if n != 1 || clash != nil {
		t.Fatalf("live = %d, clash = %v; dead forwards must not count or clash", n, clash)
	}
	if len(st.m) != 1 {
		t.Fatalf("store kept %d forwards, want only the live one once stopped ones fill it", len(st.m))
	}
	if _, clash := st.live(8080); clash != live {
		t.Fatal("a running forward on the same port must clash")
	}
}
