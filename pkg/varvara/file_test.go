package varvara

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestFileDevice(t *testing.T) {
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret"), []byte("no"), 0o644)
	m := New(nil, io.Discard, io.Discard)
	m.Root = t.TempDir()
	if err := os.Symlink(outside, filepath.Join(m.Root, "link")); err != nil {
		t.Fatal(err)
	}
	out2 := func(p uint8, v int) {
		m.CPU.Out(p, uint8(v>>8))
		m.CPU.Out(p+1, uint8(v))
	}
	name := func(s string) {
		copy(m.CPU.Ram[0x200:], s+"\x00")
		out2(0xa8, 0x200)
	}
	copy(m.CPU.Ram[0x300:], "hello")
	out2(0xaa, 5)
	name("a.txt")
	out2(0xae, 0x300) // write
	out2(0xae, 0x300) // a second chunk follows the first
	name("a.txt")
	out2(0xaa, 0x40)
	out2(0xac, 0x400) // read
	if got := string(m.CPU.Ram[0x400 : 0x400+m.peek(0xa2)]); got != "hellohello" {
		t.Errorf("read %q", got)
	}
	name(".")
	out2(0xac, 0x500)
	want := "000a\ta.txt\n"
	if got := string(m.CPU.Ram[0x500 : 0x500+m.peek(0xa2)]); got != want {
		t.Errorf("listing %q", got)
	}
	for _, bad := range []string{"../secret", "link/secret", filepath.Join(outside, "secret")} {
		name(bad)
		out2(0xac, 0x600)
		if n := m.peek(0xa2); n != 0 {
			t.Errorf("%s: read %d bytes", bad, n)
		}
	}
	name("a.txt")
	m.CPU.Out(0xa6, 1)
	if _, err := os.Stat(filepath.Join(m.Root, "a.txt")); err == nil || m.peek(0xa2) != 1 {
		t.Error("not deleted")
	}
}

func TestExpansion(t *testing.T) {
	m := New(nil, io.Discard, io.Discard)
	run := func(record ...byte) {
		copy(m.CPU.Ram[0x200:], record)
		m.CPU.Out(0x02, 0x02)
		m.CPU.Out(0x03, 0x00)
	}
	run(0x00, 0, 4, 0, 1, 0, 0x10, 7)          // fill bank 1
	run(0x01, 0, 4, 0, 1, 0, 0x10, 0, 0, 3, 0) // copy it to bank 0
	if got := string(m.CPU.Ram[0x300:0x305]); got != "\x07\x07\x07\x07\x00" {
		t.Errorf("got %q", got)
	}
}
