package server

import (
	"strconv"
	"strings"
	"testing"
)

func newBareJob() *Job { return &Job{notify: make(chan struct{})} }

func TestJobStreamContinuesAfterTrim(t *testing.T) {
	j := newBareJob()
	for i := range maxJobLines {
		j.Line(strconv.Itoa(i))
	}
	_, from, _, _, _ := j.Since(0)
	for i := maxJobLines; i < maxJobLines+3; i++ {
		j.Line(strconv.Itoa(i))
	}
	lines, next, _, _, _ := j.Since(from)
	if len(lines) != 3 || lines[0] != strconv.Itoa(maxJobLines) || next != maxJobLines+3 {
		t.Fatalf("after trim: %q next=%d", lines, next)
	}
	all, _, _, _, _ := j.Since(0)
	if all[0] != trimmedNote || all[len(all)-1] != strconv.Itoa(maxJobLines+2) || len(all) > maxJobLines+1 {
		t.Fatalf("from 0: first %q last %q len %d", all[0], all[len(all)-1], len(all))
	}
}

func TestJobCapsLongOutput(t *testing.T) {
	j := newBareJob()
	_, _ = j.Write([]byte(strings.Repeat("x", maxJobPartial+1))) // no newline
	if len(j.partial) != 0 {
		t.Fatalf("partial holds %d bytes", len(j.partial))
	}
	lines, _, _, _, _ := j.Since(0)
	if len(lines) != 1 || len(lines[0]) != maxJobLine+len("…") || !strings.HasSuffix(lines[0], "…") {
		t.Fatalf("got %d lines, first %d bytes", len(lines), len(lines[0]))
	}
	j.Line(strings.Repeat("é", maxJobLine)) // two bytes each: the cut must not split one
	lines, _, _, _, _ = j.Since(1)
	if !strings.HasSuffix(lines[0], "é…") {
		t.Fatalf("cut split a rune: %q", lines[0][len(lines[0])-8:])
	}
}
