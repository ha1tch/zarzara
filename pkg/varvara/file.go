// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package varvara

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// fileDevice is one of the two File devices, at ports 0xa0 and 0xb0.
type fileDevice struct {
	m       *Machine
	base    int
	f       *os.File // open file, if any
	writing bool     // f is open for writing
	listing []string // directory lines not yet read
	inDir   bool
}

// resolve maps a ROM's file name to a path inside the root directory.
// Absolute names, ".." and symlinks that lead outside the root are refused.
func (d *fileDevice) resolve() (string, bool) {
	var name []byte
	for a := d.m.peek(d.base + 0x8); a < 0x10000 && d.m.CPU.Ram[a] != 0; a++ {
		name = append(name, d.m.CPU.Ram[a])
	}
	if d.m.Root == "" || len(name) == 0 {
		return "", false
	}
	root, err := filepath.EvalSymlinks(d.m.Root)
	if err != nil {
		return "", false
	}
	rel := filepath.Clean(filepath.FromSlash(string(name)))
	if filepath.IsAbs(rel) || !inside(root, filepath.Join(root, rel)) {
		return "", false
	}
	// Check each existing component, so that no link can lead outside.
	path := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		path = filepath.Join(path, part)
		if fi, err := os.Lstat(path); err == nil && fi.Mode()&fs.ModeSymlink != 0 {
			target, err := filepath.EvalSymlinks(path)
			if err != nil {
				return "", false
			}
			if !inside(root, target) {
				return "", false
			}
			path = target
		}
	}
	return path, true
}

// inside reports whether path is root or lies beneath it.
func inside(root, path string) bool {
	r, err := filepath.Rel(root, path)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func (d *fileDevice) close() {
	if d.f != nil {
		d.f.Close()
	}
	d.f, d.listing, d.writing, d.inDir = nil, nil, false, false
}

// region is the memory named by the address port, limited by File/length.
func (d *fileDevice) region(port int) []byte {
	addr := d.m.peek(d.base + port)
	end := min(addr+d.m.peek(d.base+0xa), 0x10000)
	return d.m.CPU.Ram[addr:end]
}

// details fills n characters describing a file, as used by stat and listings.
func details(path string, n int) string {
	fi, err := os.Stat(path)
	switch {
	case err != nil:
		return strings.Repeat("!", n)
	case fi.IsDir():
		return strings.Repeat("-", n)
	case fi.Size() > 0xffff:
		return strings.Repeat("?", n)
	}
	s := fmt.Sprintf("%0*x", n, fi.Size())
	return s[len(s)-n:]
}

func (d *fileDevice) read() int {
	dst := d.region(0xc)
	if d.writing {
		d.close()
	}
	if d.f == nil && !d.inDir {
		path, ok := d.resolve()
		if !ok {
			return 0
		}
		fi, err := os.Stat(path)
		if err != nil {
			return 0
		}
		if fi.IsDir() {
			entries, err := os.ReadDir(path)
			if err != nil {
				return 0
			}
			for _, e := range entries {
				name := e.Name()
				// Leave out links that lead outside the root.
				if e.Type()&fs.ModeSymlink != 0 {
					root, _ := filepath.EvalSymlinks(d.m.Root)
					target, err := filepath.EvalSymlinks(filepath.Join(path, name))
					if err != nil || !inside(root, target) {
						continue
					}
				}
				info := details(filepath.Join(path, name), 4)
				if e.IsDir() {
					name += "/"
				}
				d.listing = append(d.listing, info+"\t"+name+"\n")
			}
			d.inDir = true
		} else if fi.Mode().IsRegular() {
			if d.f, err = os.Open(path); err != nil {
				return 0
			}
		} else {
			return 0
		}
	}
	if d.inDir {
		n := 0
		for len(d.listing) > 0 && n+len(d.listing[0]) <= len(dst) {
			n += copy(dst[n:], d.listing[0])
			d.listing = d.listing[1:]
		}
		return n
	}
	n, _ := io.ReadFull(d.f, dst)
	return n
}

func (d *fileDevice) write() int {
	src := d.region(0xe)
	if !d.writing {
		d.close()
		path, ok := d.resolve()
		if !ok {
			return 0
		}
		flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
		if d.m.CPU.Dev[d.base+0x7]&1 != 0 {
			flags = os.O_WRONLY | os.O_CREATE | os.O_APPEND
		}
		if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
			return 0
		}
		f, err := os.OpenFile(path, flags, 0o644)
		if err != nil {
			return 0
		}
		d.f, d.writing = f, true
	}
	n, _ := d.f.Write(src)
	return n
}

// deo acts on a write to a port of this device, given by its low nibble.
func (d *fileDevice) deo(port int) {
	success := 0
	switch port {
	case 0x5: // stat
		dst := d.region(0x4)
		if path, ok := d.resolve(); ok {
			success = copy(dst, details(path, len(dst)))
		}
	case 0x6: // delete
		path, ok := d.resolve()
		d.close()
		if ok && os.Remove(path) == nil {
			success = 1
		}
	case 0x9: // name
		d.close()
	case 0xd:
		success = d.read()
	case 0xf:
		success = d.write()
	default:
		return
	}
	d.m.poke(d.base+0x2, success)
}
