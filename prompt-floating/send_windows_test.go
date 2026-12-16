package main

import (
	"testing"
	"unsafe"
)

func TestInputLayout(t *testing.T) {
	p := unsafe.Sizeof(uintptr(0))
	if unsafe.Sizeof(keyInput{}) != 16+3*p || unsafe.Offsetof(keyInput{}.vk) != p {
		t.Fatal("invalid INPUT layout")
	}
}

func TestMainEnter(t *testing.T) {
	events := enterKeys()
	if len(events) != 2 {
		t.Fatal(events)
	}
	for i, flags := range []uint32{0x08, 0x0A} {
		ev := events[i]
		if ev.typ != inputKeyboard || ev.scan != 0x1C || ev.vk != 0 || ev.flags != flags {
			t.Fatal(events)
		}
	}
}

func TestPasteKeys(t *testing.T) {
	for _, c := range []struct {
		mode   string
		insert bool
	}{
		{"", true}, {"shift-insert", true}, {"ctrl-v", false}, {"unknown", true},
	} {
		method, events := pasteKeys(c.mode)
		if (method == "Shift+Insert") != c.insert {
			t.Fatal(method)
		}
		mod, key, flags := uint16(vkControl), uint16(vkV), uint32(0)
		if c.insert {
			mod, key, flags = vkShift, vkInsert, extendedFlag
		}
		if len(events) != 4 || events[0].vk != mod || events[1].vk != key || events[1].flags != flags || events[2].vk != key || events[2].flags != flags|keyupFlag || events[3].vk != mod || events[3].flags != keyupFlag {
			t.Errorf("%v: %v", c, events)
		}
	}
}
