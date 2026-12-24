package context

import (
	"bytes"
	"testing"
)

func TestLogHistoryRetainsBoundedTail(t *testing.T) {
	var h logHistory
	data := append(bytes.Repeat([]byte("a"), maxLogHistoryBytes), []byte("tail")...)
	if n, err := h.Write(data); n != len(data) || err != nil {
		t.Fatal(n, err)
	}
	if _, err := h.Write([]byte("end")); err != nil {
		t.Fatal(err)
	}
	got := h.String()
	if len(got) != maxLogHistoryBytes || got[len(got)-7:] != "tailend" {
		t.Fatal("history not bounded")
	}
}
