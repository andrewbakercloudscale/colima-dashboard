package history

import (
	"context"
	"testing"
	"time"
)

func TestSumFootprintSkipsBareLabel(t *testing.T) {
	out := []byte("phys_footprint: 100 B\nphys_footprint:\n  phys_footprint:   \nother\nphys_footprint: 23\n")
	if got := sumFootprint(out); got != 123 {
		t.Fatalf("sumFootprint = %d, want 123", got)
	}
}

func TestPollBuildsSkipsWhileInFlight(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &Recorder{Store: st, ColimaHome: t.TempDir()}
	r.buildsAt, r.seenRefs, r.buildErr = map[string]time.Time{}, map[string]map[string]bool{}, map[string]string{}
	r.polling = map[string]bool{"default": true}
	r.PollBuilds(context.Background(), "default")
	if !r.buildsAt["default"].IsZero() {
		t.Fatal("a second PollBuilds ran while one was in flight")
	}
	delete(r.polling, "default")
	r.PollBuilds(context.Background(), "default")
	if r.buildsAt["default"].IsZero() || r.polling["default"] {
		t.Fatalf("PollBuilds did not run or left its in-flight mark: at=%v polling=%v", r.buildsAt["default"], r.polling)
	}
}
