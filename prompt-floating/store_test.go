package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnterDelay(t *testing.T) {
	s := Store{file: filepath.Join(t.TempDir(), "config.json")}
	if s.LoadSettings().EnterDelayMs != 650 {
		t.Fatal("missing default")
	}
	if err := os.WriteFile(s.file, []byte(`{"settings":{"mode":"send","paste":"ctrl-v"},"prompts":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	st := s.LoadSettings()
	if st.EnterDelayMs != 650 || st.Mode != "send" || st.Paste != "ctrl-v" {
		t.Fatal(st)
	}
	for _, ms := range []int{0, 300, 5000, -1, 5001} {
		st.EnterDelayMs = ms
		if err := s.SaveSettings(st); err != nil {
			t.Fatal(err)
		}
		want := ms
		if ms < 0 || ms > 5000 {
			want = 650
		}
		if got := s.LoadSettings().EnterDelayMs; got != want {
			t.Fatalf("saved %d, got %d, want %d", ms, got, want)
		}
	}
}
