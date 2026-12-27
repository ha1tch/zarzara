// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

// Command zarzara runs a Varvara ROM.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ha1tch/zarzara/pkg/varvara"
)

var (
	scale  = flag.Int("scale", 2, "window zoom (GUI build)")
	frames = flag.Int("frames", 60, "frames to run (headless build)")
	out    = flag.String("o", "screen.png", "screenshot path (headless build)")
	root   = flag.String("root", "", "directory the ROM may read and write (default: the ROM's own)")
	wav    = flag.String("wav", "", "record audio to this file (headless build)")
)

func main() {
	flag.Parse()
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: zarzara [flags] file.rom [args...]")
		os.Exit(2)
	}
	rom, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "zarzara:", err)
		os.Exit(1)
	}
	m := varvara.New(rom, os.Stdout, os.Stderr)
	if m.Root = *root; m.Root == "" {
		m.Root = filepath.Dir(flag.Arg(0))
	}
	args := flag.Args()[1:]
	m.SetArgs(args)
	m.Reset()
	m.SendArgs(args)
	if err := run(m, readStdin()); err != nil {
		fmt.Fprintln(os.Stderr, "zarzara:", err)
		os.Exit(1)
	}
	_, code := m.Halted()
	os.Exit(code)
}

// readStdin reads standard input in the background, unless it is a terminal
// or other character device.
func readStdin() <-chan byte {
	if fi, err := os.Stdin.Stat(); err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	ch := make(chan byte, 4096)
	go func() {
		defer close(ch)
		r := bufio.NewReader(os.Stdin)
		for {
			c, err := r.ReadByte()
			if err != nil {
				return
			}
			ch <- c
		}
	}()
	return ch
}
